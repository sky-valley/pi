package providers

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/sky-valley/pi/ai"
)

// Mirrors pi's packages/ai/test/temperature-compat.test.ts (upstream
// 1174d0a04) for the APIs the port has: openai-completions (Azure Chat
// Completions included), openai-responses and google-generative-ai.
// compat.supportsTemperature gates temperature on each; on the OpenAI
// Completions and Responses APIs it also takes "effort-none", which sends
// temperature only when the request's reasoning effort is none. The
// azure-openai-responses, google-vertex, mistral-conversations,
// bedrock-converse-stream and openai-codex-responses cases wait on their
// adapters, and the catalog assertions on the next catalog regeneration: until
// then these tests set the compat value the regenerated catalog will carry.

// temperatureModel is a copy of a catalog model, pointed at a closed port, with
// compat.supportsTemperature merged into its compat as raw JSON.
func temperatureModel(t *testing.T, provider, id, supportsTemperature string) *ai.Model {
	t.Helper()
	base := ai.GetModel(provider, id)
	if base == nil {
		t.Fatalf("no catalog model %s/%s", provider, id)
	}
	m := *base
	m.BaseURL = "http://127.0.0.1:9"
	if supportsTemperature != "" {
		compat := map[string]json.RawMessage{}
		if len(m.Compat) > 0 {
			if err := json.Unmarshal(m.Compat, &compat); err != nil {
				t.Fatal(err)
			}
		}
		compat["supportsTemperature"] = json.RawMessage(supportsTemperature)
		blob, err := json.Marshal(compat)
		if err != nil {
			t.Fatal(err)
		}
		m.Compat = blob
	}
	return &m
}

// temperaturePayload is pi's capturePayload: streamSimple with temperature 0.5
// and the given reasoning level, captured at onPayload.
func temperaturePayload(t *testing.T, model *ai.Model, reasoning ai.ThinkingLevel) map[string]any {
	t.Helper()
	temperature := 0.5
	var captured map[string]any
	opts := &ai.SimpleStreamOptions{Reasoning: reasoning}
	opts.Temperature = &temperature
	opts.APIKey = "fake-key"
	opts.OnPayload = capturingHook(&captured)
	final := ai.CompleteSimple(t.Context(), model, baseReq(), opts)
	if captured == nil {
		t.Fatalf("payload was never built (stream ended %s: %q)", final.StopReason, final.ErrorMessage)
	}
	return captured
}

func wantTemperature(t *testing.T, body map[string]any, want bool) {
	t.Helper()
	got, ok := body["temperature"]
	switch {
	case want && got != 0.5:
		t.Fatalf("temperature = %v (present %v), want 0.5", got, ok)
	case !want && ok:
		t.Fatalf("temperature = %v, want it omitted", got)
	}
}

func TestTemperatureEffortNoneOnNativeOpenAIResponses(t *testing.T) {
	model := temperatureModel(t, "openai", "gpt-6-luna", `"effort-none"`)

	off := temperaturePayload(t, model, "")
	if !reflect.DeepEqual(off["reasoning"], map[string]any{"effort": "none"}) {
		t.Fatalf("reasoning = %v, want {effort: none}", off["reasoning"])
	}
	wantTemperature(t, off, true)

	wantTemperature(t, temperaturePayload(t, model, ai.ThinkingHigh), false)
}

func TestTemperatureEffortNoneOmittedWithoutAnEffort(t *testing.T) {
	// gpt-6.2-sol maps off to null, so the request sends no effort at all.
	body := temperaturePayload(t, temperatureModel(t, "openai", "gpt-6.2-sol", `"effort-none"`), "")
	if has(body, "reasoning") {
		t.Fatalf("reasoning = %v, want it omitted", body["reasoning"])
	}
	wantTemperature(t, body, false)
}

// A configuration_update item, when sent, sets the effort of this reply: pi
// reads `configurationUpdateEffort ?? params.reasoning?.effort`, and with
// supportsMidConvoEffort the request's own reasoning.effort is "medium"
// whatever the level. A guard on that precedence: it passed before the gate
// existed, and fails when the gate reads reasoning.effort alone.
func TestTemperatureEffortNoneReadsTheConfigurationUpdateEffort(t *testing.T) {
	model := temperatureModel(t, "openai", "gpt-6-luna", `"effort-none"`)
	none := "none"
	model.ThinkingLevelMap = map[ai.ModelThinkingLevel]*string{"off": &none, "low": &none}

	body := temperaturePayload(t, model, ai.ThinkingLow)
	if !reflect.DeepEqual(body["reasoning"], map[string]any{"effort": configurationUpdateRequestEffort, "summary": "auto"}) {
		t.Fatalf("reasoning = %v, want the configuration_update request effort", body["reasoning"])
	}
	wantTemperature(t, body, true)
}

func TestTemperatureEffortNoneOnOpenRouterCompletions(t *testing.T) {
	model := temperatureModel(t, "openrouter", "openai/gpt-6-luna", `"effort-none"`)

	off := temperaturePayload(t, model, "")
	if !reflect.DeepEqual(off["reasoning"], map[string]any{"effort": "none"}) {
		t.Fatalf("reasoning = %v, want {effort: none}", off["reasoning"])
	}
	wantTemperature(t, off, true)

	wantTemperature(t, temperaturePayload(t, model, ai.ThinkingHigh), false)
}

func TestTemperatureEffortNoneOnCompletionsReasoningEffort(t *testing.T) {
	model := temperatureModel(t, "openrouter", "openai/gpt-6-luna", "")
	model.BaseURL = "http://127.0.0.1:9/v1"
	model.Compat = json.RawMessage(`{"supportsTemperature":"effort-none","thinkingFormat":"openai","supportsReasoningEffort":true}`)

	off := temperaturePayload(t, model, "")
	if off["reasoning_effort"] != "none" {
		t.Fatalf("reasoning_effort = %v, want none", off["reasoning_effort"])
	}
	wantTemperature(t, off, true)

	low := temperaturePayload(t, model, ai.ThinkingLow)
	if low["reasoning_effort"] != "low" {
		t.Fatalf("reasoning_effort = %v, want low", low["reasoning_effort"])
	}
	wantTemperature(t, low, false)
}

// Characterization: models without supportsTemperature keep sending it.
func TestTemperatureKeptForGPT4oOnOpenAIAndOpenRouter(t *testing.T) {
	wantTemperature(t, temperaturePayload(t, temperatureModel(t, "openai", "gpt-4o", ""), ""), true)
	wantTemperature(t, temperaturePayload(t, temperatureModel(t, "openrouter", "openai/gpt-4o", ""), ""), true)
}

// #10468
func TestTemperatureOmittedForCustomCompletionsModel(t *testing.T) {
	model := &ai.Model{
		ID: "custom-model", Name: "Custom Model", Api: ai.APIOpenAICompletions, Provider: "custom",
		BaseURL: "http://127.0.0.1:9", Reasoning: true, Input: []string{"text"},
		ContextWindow: 128000, MaxTokens: 4096,
		Compat: json.RawMessage(`{"supportsTemperature":false}`),
	}
	wantTemperature(t, temperaturePayload(t, model, ""), false)
}

// The Azure Chat Completions path is the completions adapter keyed on the
// azure provider, so it takes the same gate.
func TestTemperatureOmittedOnAzureChatCompletions(t *testing.T) {
	model := &ai.Model{
		ID: "gpt-6-luna", Name: "GPT-6 Luna", Api: ai.APIOpenAICompletions, Provider: azureProvider,
		BaseURL: "http://127.0.0.1:9/openai/v1", Reasoning: true, Input: []string{"text"},
		ContextWindow: 128000, MaxTokens: 4096,
		Compat: json.RawMessage(`{"supportsTemperature":"effort-none"}`),
	}
	wantTemperature(t, temperaturePayload(t, model, ai.ThinkingHigh), false)
}

func TestTemperatureOmittedForGoogleGenerativeAI(t *testing.T) {
	body := temperaturePayload(t, temperatureModel(t, "google", "gemini-3.8-flash", "false"), "")
	gen, _ := body["generationConfig"].(map[string]any)
	if has(gen, "temperature") {
		t.Fatalf("generationConfig.temperature = %v, want it omitted", gen["temperature"])
	}
}

// pi's google adapter omits temperature only for `supportsTemperature ===
// false`; any other value, "effort-none" included, keeps it.
func TestTemperatureKeptForGoogleUnlessFalse(t *testing.T) {
	for _, value := range []string{"", "true", `"effort-none"`, "null"} {
		body := temperaturePayload(t, temperatureModel(t, "google", "gemini-3.8-flash", value), "")
		gen, _ := body["generationConfig"].(map[string]any)
		if gen["temperature"] != 0.5 {
			t.Fatalf("supportsTemperature %s: generationConfig.temperature = %v, want 0.5", value, gen["temperature"])
		}
	}
}

// pi's sendsTemperature, over the values compat.supportsTemperature decodes to.
func TestSendsTemperature(t *testing.T) {
	cases := []struct {
		compat string
		effort string
		want   bool
	}{
		{`{}`, "", true},
		{`{"supportsTemperature":null}`, "high", true},
		{`{"supportsTemperature":true}`, "high", true},
		{`{"supportsTemperature":false}`, "none", false},
		{`{"supportsTemperature":"effort-none"}`, "none", true},
		{`{"supportsTemperature":"effort-none"}`, "low", false},
		{`{"supportsTemperature":"effort-none"}`, "", false},
		// A string other than "effort-none" is mistyped: the default stands (D3).
		{`{"supportsTemperature":"yes"}`, "high", true},
	}
	for _, c := range cases {
		model := openAIModel(func(m *ai.Model) { m.Compat = json.RawMessage(c.compat) })
		for name, support := range map[string]temperatureSupport{
			"completions": getOpenAICompat(model).SupportsTemperature,
			"responses":   getResponsesCompat(model).SupportsTemperature,
		} {
			if got := support.sends(c.effort); got != c.want {
				t.Errorf("%s %s effort %q: sends = %v, want %v", name, c.compat, c.effort, got, c.want)
			}
		}
	}
}

// A JSON null leaves the value as it was, as encoding/json's Unmarshaler
// contract asks: pi reads null as absent (`null ?? true`), never as false.
func TestTemperatureSupportNullIsANoOp(t *testing.T) {
	for _, start := range []temperatureSupport{temperatureSupported, temperatureEffortNone} {
		s := start
		if err := json.Unmarshal([]byte(" null "), &s); err != nil {
			t.Fatalf("unmarshal null: %v", err)
		}
		if s != start {
			t.Errorf("null changed %d to %d, want it left alone", start, s)
		}
	}
}
