package providers

// Upstream 4377bdf8c "feat(ai): let Anthropic OAuth requests keep tool names"
// (packages/ai/test/anthropic-claude-code-tool-names.test.ts): the
// claudeCodeToolNames option, per request or for every request of
// anthropicMessagesStreams(settings), decides whether an OAuth request sends
// its tools under Claude Code's names. Default: renamed, as before.

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/sky-valley/pi/ai"
)

// claudeCodeNamesSSE answers with one tool call named as Claude Code names it.
const claudeCodeNamesSSE = `event: message_start
data: {"type":"message_start","message":{"id":"msg_test","model":"claude-haiku-4-5","usage":{"input_tokens":10,"output_tokens":0}}}

event: content_block_start
data: {"type":"content_block_start","index":0,"content_block":{"type":"tool_use","id":"toolu_2","name":"Read","input":{}}}

event: content_block_delta
data: {"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":"{\"path\":\"b.txt\"}"}}

event: content_block_stop
data: {"type":"content_block_stop","index":0}

event: message_delta
data: {"type":"message_delta","delta":{"stop_reason":"tool_use"},"usage":{"output_tokens":1}}

event: message_stop
data: {"type":"message_stop"}

`

// claudeCodeNamesTranscript is a transcript where the model already called
// `read` once, so the request carries the tool and a past call.
func claudeCodeNamesTranscript() ai.TranscriptContext {
	return ai.NormalizeContext(ai.Context{
		Tools: []ai.Tool{{Name: "read", Description: "Read a file", Parameters: ai.Object(ai.Prop("path", ai.String()))}},
		Messages: []ai.Message{
			ai.NewUserText("Read a.txt", 1),
			&ai.AssistantMessage{
				Content: ai.ContentList{ai.ToolCall{ID: "toolu_1", Name: "read", Arguments: map[string]any{"path": "a.txt"}}},
				Api:     ai.APIAnthropicMessages, Provider: "anthropic", Model: "claude-haiku-4-5",
				StopReason: ai.StopToolUse, Timestamp: 2,
			},
			ai.ToolResultMessage{ToolCallID: "toolu_1", ToolName: "read", Content: ai.ContentList{ai.TextContent{Text: "hello"}}, Timestamp: 3},
		},
	})
}

// claudeCodeNamesServer serves claudeCodeNamesSSE to a test model and records
// each request body.
func claudeCodeNamesServer(t *testing.T) (*ai.Model, *[]map[string]any) {
	t.Helper()
	var bodies []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("request body: %v", err)
		}
		bodies = append(bodies, body)
		w.Header().Set("content-type", "text/event-stream")
		io.WriteString(w, claudeCodeNamesSSE)
	}))
	t.Cleanup(server.Close)
	model := &ai.Model{
		ID: "claude-haiku-4-5", Name: "Test Claude", Api: ai.APIAnthropicMessages, Provider: "anthropic",
		BaseURL: server.URL, Input: []string{"text"}, ContextWindow: 200000, MaxTokens: 100,
	}
	return model, &bodies
}

const oauthTestKey = "sk-ant-oat-test"

func oauthStreamOptions() ai.StreamOptions {
	return ai.StreamOptions{ProviderRequestOptions: ai.ProviderRequestOptions{APIKey: oauthTestKey}}
}

type sentToolNames struct{ tools, calls []string }

// sentNames reads the tool names a request sent: its tool list and the tool
// calls in its history.
func sentNames(t *testing.T, bodies []map[string]any) sentToolNames {
	t.Helper()
	if len(bodies) != 1 {
		t.Fatalf("%d requests sent, want 1", len(bodies))
	}
	var names sentToolNames
	tools, _ := bodies[0]["tools"].([]any)
	for _, tool := range tools {
		names.tools = append(names.tools, tool.(map[string]any)["name"].(string))
	}
	messages, _ := bodies[0]["messages"].([]any)
	for _, message := range messages {
		content, _ := message.(map[string]any)["content"].([]any)
		for _, block := range content {
			if b := block.(map[string]any); b["type"] == "tool_use" {
				names.calls = append(names.calls, b["name"].(string))
			}
		}
	}
	return names
}

// replyToolName is the name of the reply's one tool call.
func replyToolName(t *testing.T, out *ai.AssistantMessage) string {
	t.Helper()
	if out.StopReason != ai.StopToolUse {
		t.Fatalf("stop reason %q (%s), want toolUse", out.StopReason, out.ErrorMessage)
	}
	for _, block := range out.Content {
		if call, ok := block.(ai.ToolCall); ok {
			return call.Name
		}
	}
	t.Fatalf("reply has no tool call: %#v", out.Content)
	return ""
}

func TestAnthropicClaudeCodeToolNames(t *testing.T) {
	off := false
	for _, tc := range []struct {
		name      string
		stream    func(model *ai.Model) *ai.AssistantMessageEventStream
		want      sentToolNames
		wantReply string
	}{
		{
			name: "renamed by default",
			stream: func(model *ai.Model) *ai.AssistantMessageEventStream {
				return AnthropicMessagesStreams(AnthropicMessagesSettings{}).StreamSimple(
					context.Background(), model, claudeCodeNamesTranscript(), &ai.SimpleStreamOptions{StreamOptions: oauthStreamOptions()})
			},
			want:      sentToolNames{tools: []string{"Read"}, calls: []string{"Read"}},
			wantReply: "read",
		},
		{
			name: "kept by a provider set not to rename them",
			stream: func(model *ai.Model) *ai.AssistantMessageEventStream {
				return AnthropicMessagesStreams(AnthropicMessagesSettings{ClaudeCodeToolNames: &off}).StreamSimple(
					context.Background(), model, claudeCodeNamesTranscript(), &ai.SimpleStreamOptions{StreamOptions: oauthStreamOptions()})
			},
			want:      sentToolNames{tools: []string{"read"}, calls: []string{"read"}},
			wantReply: "Read",
		},
		{
			name: "kept by a provider's full stream set not to rename them",
			stream: func(model *ai.Model) *ai.AssistantMessageEventStream {
				opts := oauthStreamOptions()
				return AnthropicMessagesStreams(AnthropicMessagesSettings{ClaudeCodeToolNames: &off}).Stream(
					context.Background(), model, claudeCodeNamesTranscript(), &opts)
			},
			want:      sentToolNames{tools: []string{"read"}, calls: []string{"read"}},
			wantReply: "Read",
		},
		{
			name: "kept when one request asks for it",
			stream: func(model *ai.Model) *ai.AssistantMessageEventStream {
				return StreamAnthropic(context.Background(), model, claudeCodeNamesTranscript(),
					&AnthropicOptions{StreamOptions: oauthStreamOptions(), ClaudeCodeToolNames: &off})
			},
			want:      sentToolNames{tools: []string{"read"}, calls: []string{"read"}},
			wantReply: "Read",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model, bodies := claudeCodeNamesServer(t)
			out := tc.stream(model).Result()
			if got := sentNames(t, *bodies); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("sent tool names %+v, want %+v", got, tc.want)
			}
			// Reply tool calls are mapped back to the request's names only when
			// the request renamed them; otherwise they pass through as sent.
			if got := replyToolName(t, out); got != tc.wantReply {
				t.Errorf("reply tool call %q, want %q", got, tc.wantReply)
			}
		})
	}
}

func TestAnthropicKeptToolNamesKeepClaudeCodeIdentity(t *testing.T) {
	off := false
	model, bodies := claudeCodeNamesServer(t)
	StreamAnthropic(context.Background(), model, claudeCodeNamesTranscript(),
		&AnthropicOptions{StreamOptions: oauthStreamOptions(), ClaudeCodeToolNames: &off}).Result()
	if len(*bodies) != 1 {
		t.Fatalf("%d requests sent, want 1", len(*bodies))
	}
	system, _ := (*bodies)[0]["system"].([]any)
	if len(system) != 1 || system[0].(map[string]any)["text"] != "You are Claude Code, Anthropic's official CLI for Claude." {
		t.Fatalf("system %v, want only the Claude Code identity", (*bodies)[0]["system"])
	}
}

// A request's own option wins over the settings, as pi's
// `{ ...settings, ...options }` lets it; an unset one takes the settings'.
func TestAnthropicMessagesSettingsYieldToRequestOptions(t *testing.T) {
	on, off := true, false
	for _, tc := range []struct {
		name              string
		settings, request *bool
		want              *bool
	}{
		{name: "request unset takes settings", settings: &off, want: &off},
		{name: "request true beats settings false", settings: &off, request: &on, want: &on},
		{name: "request false beats settings true", settings: &on, request: &off, want: &off},
		{name: "both unset", want: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := &AnthropicOptions{ClaudeCodeToolNames: tc.request}
			AnthropicMessagesSettings{ClaudeCodeToolNames: tc.settings}.applyTo(opts)
			if !reflect.DeepEqual(opts.ClaudeCodeToolNames, tc.want) {
				t.Fatalf("ClaudeCodeToolNames %v, want %v", opts.ClaudeCodeToolNames, tc.want)
			}
		})
	}
}

// Renaming needs an OAuth token: the option never renames an api-key request.
func TestAnthropicClaudeCodeToolNamesNeedOAuth(t *testing.T) {
	on := true
	for _, tc := range []struct {
		name  string
		opts  *AnthropicOptions
		oauth bool
		want  bool
	}{
		{"nil options, oauth", nil, true, true},
		{"unset, oauth", &AnthropicOptions{}, true, true},
		{"true, api key", &AnthropicOptions{ClaudeCodeToolNames: &on}, false, false},
		{"unset, api key", &AnthropicOptions{}, false, false},
	} {
		if got := tc.opts.claudeCodeToolNames(tc.oauth); got != tc.want {
			t.Errorf("%s: claudeCodeToolNames = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// anthropicToolNamesIn reads every tool name a body sends, in order: tool
// definitions (the request's list and tool_addition blocks) and tool_removal
// references. The request's list also carries the deferred-tool placeholder.
func anthropicToolNamesIn(node any) []string {
	var names []string
	switch v := node.(type) {
	case map[string]any:
		if _, isDefinition := v["input_schema"]; isDefinition || v["type"] == "tool_reference" {
			names = append(names, v["name"].(string))
		}
		for _, key := range []string{"tools", "messages", "content", "tool", "definition"} {
			names = append(names, anthropicToolNamesIn(v[key])...)
		}
	case []any:
		for _, item := range v {
			names = append(names, anthropicToolNamesIn(item)...)
		}
	}
	return names
}

// Native tool changes: the tool_removal reference and the tool_addition
// definition are renamed under OAuth by default and keep their names with the
// option off.
func TestAnthropicClaudeCodeToolNamesInNativeToolChanges(t *testing.T) {
	off := false
	for _, tc := range []struct {
		name   string
		option *bool
		want   []string
	}{
		{"renamed by default", nil, []string{"Read", "__pi_deferred_placeholder__", "Read", "Bash"}},
		{"kept with the option off", &off, []string{"read", "__pi_deferred_placeholder__", "read", "bash"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := apiKeyOptions(oauthTestKey)
			opts.ClaudeCodeToolNames = tc.option
			_, _, body := anthropicCaptureRequest(t, anthropicNativeModel(), anthropicAPIKeyClaudeCodeNamesContext(), opts, anthropicSSE)
			if got := anthropicToolNamesIn(body); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("tool names %v, want %v", got, tc.want)
			}
		})
	}
}
