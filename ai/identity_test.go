package ai

import (
	"context"
	"encoding/json"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// toUpperCaptureFile is written by testdata/identity/capture-to-upper.mjs.
const toUpperCaptureFile = "testdata/identity/to-upper-node-v26.4.0.json"

// jsToUpper is String.prototype.toUpperCase for every BMP character Node
// changes, and identity for every other: jsUpperDiffs holds exactly the
// characters unicode.ToUpper gets wrong. A failure after a Go or Node upgrade
// names the entries to add to or drop from it.
func TestJSToUpperMatchesNode(t *testing.T) {
	data, err := os.ReadFile(toUpperCaptureFile)
	if err != nil {
		t.Fatalf("read %s: %v (regenerate it with testdata/identity/capture-to-upper.mjs)", toUpperCaptureFile, err)
	}
	var capture struct {
		Node string              `json:"node"`
		Rows [][]json.RawMessage `json:"rows"`
	}
	if err := json.Unmarshal(data, &capture); err != nil {
		t.Fatal(err)
	}
	changed := map[rune]string{}
	for _, row := range capture.Rows {
		var c int
		var upper string
		json.Unmarshal(row[0], &c)
		json.Unmarshal(row[1], &upper)
		changed[rune(c)] = upper
	}
	if len(changed) < 1000 {
		t.Fatalf("%s holds %d characters; the capture is incomplete", toUpperCaptureFile, len(changed))
	}
	for r := rune(0); r <= 0xFFFF; r++ {
		if 0xD800 <= r && r <= 0xDFFF {
			continue
		}
		want, ok := changed[r]
		if !ok {
			want = string(r)
		}
		if got := jsToUpper(r); got != want {
			t.Errorf("jsToUpper(%U) = %q, Node %s %q", r, got, capture.Node, want)
		}
	}
}

// NVIDIA's invoke origin is the name with its first UTF-16 code unit upper-cased:
// a name that opens with an astral character is kept as it is.
func TestUpperFirst(t *testing.T) {
	for in, want := range map[string]string{
		"pi": "Pi", "": "", "ßeta": "SSeta", "über": "Über", "Über": "Über", "ﬀ": "FF",
		"\U0001F600x": "\U0001F600x", "\U00010428x": "\U00010428x", "1x": "1x",
	} {
		if got := upperFirst(in); got != want {
			t.Errorf("upperFirst(%q) = %q, want %q", in, got, want)
		}
	}
}

// The detailed User-Agent names the Go runtime where pi names node's, and
// platform and arch in Node's spelling.
func TestFormatUserAgentDetailed(t *testing.T) {
	m := regexp.MustCompile(`^pi/(.+) \(([^;]+); go/([^;]+); ([^)]+)\) pi-ai$`).FindStringSubmatch(FormatUserAgent(nil))
	if m == nil {
		t.Fatalf("FormatUserAgent(nil) = %q, want pi/<version> (<platform>; go/<version>; <arch>) pi-ai", FormatUserAgent(nil))
	}
	if m[1] != PiAIVersion {
		t.Errorf("version = %q, want %q", m[1], PiAIVersion)
	}
	wantPlatform := runtime.GOOS
	if wantPlatform == "windows" {
		wantPlatform = "win32"
	}
	if m[2] != wantPlatform {
		t.Errorf("platform = %q, want Node's %q", m[2], wantPlatform)
	}
	if want := strings.TrimPrefix(runtime.Version(), "go"); m[3] != want {
		t.Errorf("runtime = go/%s, want go/%s", m[3], want)
	}
	arch := map[string]string{"amd64": "x64", "386": "ia32", "mipsle": "mipsel", "ppc64le": "ppc64"}[runtime.GOARCH]
	if arch == "" {
		arch = runtime.GOARCH
	}
	if m[4] != arch {
		t.Errorf("arch = %q, want Node's %q", m[4], arch)
	}
	if got := FormatUserAgent(&ClientIdentity{Version: "9.9.9"}); !strings.HasPrefix(got, "pi/9.9.9 (") {
		t.Errorf("FormatUserAgent(version 9.9.9) = %q", got)
	}
}

// identity.test.ts "formats user agents" (upstream ad224e730): the client
// token follows the detailed and short forms, "" appends none, and a custom
// User-Agent ignores it.
func TestFormatUserAgentClient(t *testing.T) {
	detailed := func(version string) string {
		return "pi/" + version + " (" + nodePlatform() + "; " + goRuntimeDescription() + "; " + nodeArch() + ")"
	}
	for _, tc := range []struct {
		identity *ClientIdentity
		want     string
	}{
		{nil, detailed(PiAIVersion) + " pi-ai"},
		{&ClientIdentity{Version: "9.9.9"}, detailed("9.9.9") + " pi-ai"},
		{&ClientIdentity{Version: "9.9.9", Client: new("pi-coding-agent")}, detailed("9.9.9") + " pi-coding-agent"},
		{&ClientIdentity{UserAgent: UserAgentShort, Version: "9.9.9"}, "pi pi-ai"},
		{&ClientIdentity{UserAgent: UserAgentShort, Client: new("pi-durable")}, "pi pi-durable"},
		{&ClientIdentity{Version: "9.9.9", Client: new("")}, detailed("9.9.9")},
		{&ClientIdentity{UserAgent: UserAgentShort, Client: new("")}, "pi"},
		{&ClientIdentity{UserAgent: UserAgentCustom("acme/1.0")}, "acme/1.0"},
		{&ClientIdentity{UserAgent: UserAgentCustom("acme/1.0"), Client: new("pi-coding-agent")}, "acme/1.0"},
	} {
		if got := FormatUserAgent(tc.identity); got != tc.want {
			t.Errorf("FormatUserAgent(%+v) = %q, want %q", tc.identity, got, tc.want)
		}
	}
}

// identity.test.ts "adds the client token only to first-party requests:
// pi.dev and its subdomains" (upstream aaf8155f37), and its "sends no
// attribution by default" cell: a provider's request carries the token-less
// User-Agent.
func TestIdentityHeadersClientFirstPartyOnly(t *testing.T) {
	userAgent := func(baseURL string, client *string) string {
		identity := &ClientIdentity{UserAgent: UserAgentShort, Client: client}
		return GetIdentityHeaders(ClientIdentityTarget{Provider: "custom", BaseURL: baseURL}, identity)["User-Agent"]
	}
	for _, tc := range []struct {
		baseURL string
		client  *string
		want    string
	}{
		{"https://pi.dev/api", nil, "pi pi-ai"},
		{"https://radius.pi.dev/v1", new("pi-coding-agent"), "pi pi-coding-agent"},
		{"https://radius.pi.dev/v1", new(""), "pi"},
		{"https://openrouter.ai/api/v1", new("pi-coding-agent"), "pi"},
		{"https://notpi.dev/v1", new("pi-coding-agent"), "pi"},
		{"https://pi.dev.example.com/v1", new("pi-coding-agent"), "pi"},
		{"not a url", new("pi-coding-agent"), "pi"},
	} {
		if got := userAgent(tc.baseURL, tc.client); got != tc.want {
			client := "unset"
			if tc.client != nil {
				client = strconv.Quote(*tc.client)
			}
			t.Errorf("User-Agent to %q (client %s) = %q, want %q", tc.baseURL, client, got, tc.want)
		}
	}
	openRouter := ClientIdentityTarget{Provider: "openrouter", BaseURL: "https://openrouter.ai/api/v1"}
	if got, want := GetIdentityHeaders(openRouter, nil), FormatUserAgent(&ClientIdentity{Client: new("")}); len(got) != 1 || got["User-Agent"] != want {
		t.Errorf("GetIdentityHeaders(openrouter, nil) = %v, want only User-Agent %q", got, want)
	}
}

// identity.test.ts "merges identities field by field", the client cells: a
// later client wins, "" included, and an unset one is skipped.
func TestMergeClientIdentityClient(t *testing.T) {
	merged := MergeClientIdentity(
		&ClientIdentity{Attribution: &PiAttribution, UserAgent: UserAgentShort, Client: new("pi-agent-core")},
		&ClientIdentity{Version: "1.0.0"},
	)
	if merged == nil || merged.Attribution != &PiAttribution || merged.UserAgent != UserAgentShort ||
		merged.Version != "1.0.0" || merged.Client == nil || *merged.Client != "pi-agent-core" {
		t.Errorf("merge = %+v, want pi attribution, short, version 1.0.0, client pi-agent-core", merged)
	}
	for _, tc := range []struct {
		sources []*ClientIdentity
		want    string
	}{
		{[]*ClientIdentity{{Client: new("pi-agent-core")}, {Client: new("pi-coding-agent")}}, "pi-coding-agent"},
		{[]*ClientIdentity{{Client: new("pi-agent-core")}, {Client: new("")}}, ""},
		{[]*ClientIdentity{{Client: new("")}, {}, nil}, ""},
	} {
		got := MergeClientIdentity(tc.sources...)
		if got == nil || got.Client == nil || *got.Client != tc.want {
			t.Errorf("merged client = %+v, want %q", got, tc.want)
		}
	}
}

// pi's withClientIdentity: a MutableModels stays mutable, and everything but
// the requests is delegated unchanged.
func TestWithClientIdentityKeepsMutableModelsMutable(t *testing.T) {
	models := CreateModels(nil)
	wrapped := WithClientIdentity(models, ClientIdentity{UserAgent: UserAgentShort})
	mutable, ok := wrapped.(MutableModels)
	if !ok {
		t.Fatal("WithClientIdentity over a MutableModels returned an immutable Models")
	}
	mutable.SetProvider(CreateProvider(CreateProviderOptions{ID: "p", API: &ProviderStreams{
		Stream: func(context.Context, *Model, TranscriptContext, *StreamOptions) *AssistantMessageEventStream {
			return nil
		},
	}}))
	if models.GetProvider("p") == nil {
		t.Fatal("SetProvider through the wrapper did not reach the collection")
	}
	mutable.DeleteProvider("p")
	if models.GetProvider("p") != nil {
		t.Fatal("DeleteProvider through the wrapper did not reach the collection")
	}
	if _, ok := WithClientIdentity(immutableModels{models}, ClientIdentity{}).(MutableModels); ok {
		t.Fatal("WithClientIdentity over an immutable Models returned a MutableModels")
	}
}

type immutableModels struct{ Models }

// Every request method of the WithClientIdentity wrapper merges its identity
// beneath the request's own and over the collection's (pi withClientIdentity's
// withIdentity on stream, complete, streamSimple, completeSimple,
// streamDeferred, fetchDeferred and cancelDeferred).
func TestWithClientIdentityMergesOnEveryRequestMethod(t *testing.T) {
	var received *ClientIdentity
	done := func(model *Model) *AssistantMessageEventStream {
		stream := NewAssistantMessageEventStream()
		message := &AssistantMessage{Model: model.ID, StopReason: StopStop}
		stream.Push(AssistantMessageEvent{Type: EventDone, Reason: StopStop, Message: message})
		stream.End(message)
		return stream
	}
	streams := &ProviderStreams{
		Stream: func(_ context.Context, model *Model, _ TranscriptContext, opts *StreamOptions) *AssistantMessageEventStream {
			received = opts.Identity
			return done(model)
		},
		StreamSimple: func(_ context.Context, model *Model, _ TranscriptContext, opts *SimpleStreamOptions) *AssistantMessageEventStream {
			received = opts.Identity
			return done(model)
		},
		FetchDeferred: func(_ context.Context, model *Model, _ DeferredHandle, opts *DeferredFetchOptions) *AssistantMessageEventStream {
			received = opts.Identity
			return done(model)
		},
		CancelDeferred: func(_ context.Context, _ *Model, _ DeferredHandle, opts *DeferredCancelOptions) error {
			received = opts.Identity
			return nil
		},
	}
	model := &Model{ID: "m", Name: "m", Api: "test-api", Provider: "p", Input: []string{"text"}, ContextWindow: 1000, MaxTokens: 100}
	models := CreateModels(&CreateModelsOptions{Identity: &ClientIdentity{Version: "1.0.0", UserAgent: UserAgentShort}})
	models.SetProvider(CreateProvider(CreateProviderOptions{ID: "p", Auth: noAuthConfigured(), Models: []*Model{model}, API: streams}))
	wrapper := &ClientAttribution{Name: "wrapper", URL: "https://acme.example"}
	wrapped := WithClientIdentity(models, ClientIdentity{Attribution: wrapper, Version: "2.0.0"})
	request := &ClientIdentity{Version: "3.0.0"}
	handle := DeferredHandle{Provider: "p", ModelID: "m", Api: "test-api", ID: "h"}
	ctx := context.Background()
	req := Context{Messages: []Message{NewUserText("hi", 1)}}
	for name, call := range map[string]func(){
		"Stream": func() {
			wrapped.Stream(ctx, model, req, &ModelsStreamOptions{StreamOptions: StreamOptions{ProviderRequestOptions: ProviderRequestOptions{Identity: request}}}).Result()
		},
		"Complete": func() {
			wrapped.Complete(ctx, model, req, &ModelsStreamOptions{StreamOptions: StreamOptions{ProviderRequestOptions: ProviderRequestOptions{Identity: request}}})
		},
		"StreamSimple": func() {
			wrapped.StreamSimple(ctx, model, req, &ModelsSimpleStreamOptions{SimpleStreamOptions: SimpleStreamOptions{StreamOptions: StreamOptions{ProviderRequestOptions: ProviderRequestOptions{Identity: request}}}}).Result()
		},
		"CompleteSimple": func() {
			wrapped.CompleteSimple(ctx, model, req, &ModelsSimpleStreamOptions{SimpleStreamOptions: SimpleStreamOptions{StreamOptions: StreamOptions{ProviderRequestOptions: ProviderRequestOptions{Identity: request}}}})
		},
		"StreamDeferred": func() {
			wrapped.StreamDeferred(ctx, model, handle, &ModelsDeferredFetchOptions{DeferredFetchOptions: DeferredFetchOptions{ProviderRequestOptions: ProviderRequestOptions{Identity: request}}}).Result()
		},
		"FetchDeferred": func() {
			wrapped.FetchDeferred(ctx, model, handle, &ModelsDeferredFetchOptions{DeferredFetchOptions: DeferredFetchOptions{ProviderRequestOptions: ProviderRequestOptions{Identity: request}}})
		},
		"CancelDeferred": func() {
			if err := wrapped.CancelDeferred(ctx, model, handle, &ModelsDeferredCancelOptions{DeferredCancelOptions: ProviderRequestOptions{Identity: request}}); err != nil {
				t.Fatalf("CancelDeferred: %v", err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			received = nil
			call()
			// The collection's user agent, the wrapper's attribution, the request's version.
			if received == nil || received.UserAgent != UserAgentShort || received.Attribution != wrapper || received.Version != "3.0.0" {
				t.Fatalf("identity = %+v, want short, the wrapper's attribution, version 3.0.0", received)
			}
		})
	}
}

// The wrapper's ClearProviders reaches the collection.
func TestWithClientIdentityClearsProviders(t *testing.T) {
	models := CreateModels(nil)
	models.SetProvider(CreateProvider(CreateProviderOptions{ID: "p", Auth: noAuthConfigured(), API: &ProviderStreams{
		Stream: func(context.Context, *Model, TranscriptContext, *StreamOptions) *AssistantMessageEventStream {
			return nil
		},
	}}))
	WithClientIdentity(models, ClientIdentity{}).(MutableModels).ClearProviders()
	if len(models.GetProviders()) != 0 {
		t.Fatalf("ClearProviders through the wrapper left %d providers", len(models.GetProviders()))
	}
}
