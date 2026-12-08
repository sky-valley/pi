package providers

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// temperatureSupport is compat.supportsTemperature on the OpenAI Completions
// and Responses APIs (pi openai-temperature.ts, upstream 1174d0a04): true,
// false, or "effort-none". The zero value is pi's default, true.
type temperatureSupport uint8

const (
	temperatureSupported temperatureSupport = iota
	temperatureUnsupported
	// temperatureEffortNone sends temperature only when the request's
	// reasoning effort is "none", as OpenAI GPT-5.1+ and GPT-6 models require.
	temperatureEffortNone
)

// UnmarshalJSON accepts a boolean or the string "effort-none". Anything else
// is an error, so applyCompat leaves the default standing (D3). A null leaves
// the value unchanged: pi reads it as absent (`null ?? true`).
func (s *temperatureSupport) UnmarshalJSON(raw []byte) error {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err == nil {
		*s = temperatureSupported
		if !b {
			*s = temperatureUnsupported
		}
		return nil
	}
	var str string
	if err := json.Unmarshal(raw, &str); err != nil {
		return err
	}
	if str != "effort-none" {
		return fmt.Errorf("supportsTemperature: %q is neither a boolean nor \"effort-none\"", str)
	}
	*s = temperatureEffortNone
	return nil
}

// sends ports pi's sendsTemperature: whether to send temperature, given the
// reasoning effort the request ends up with ("" when it sends none). A request
// without an effort (GitHub Copilot with thinking off, or Completions formats
// without an effort field) sends none under "effort-none": the host's default
// effort is unknown, and a rejected request is worse than a dropped
// temperature.
func (s temperatureSupport) sends(effort string) bool {
	switch s {
	case temperatureUnsupported:
		return false
	case temperatureEffortNone:
		return effort == "none"
	}
	return true
}

// sentReasoningEffort is the effort a request body carries: pi's
// `reasoning_effort ?? reasoning?.effort`, the top-level field the
// Completions formats send and the object field OpenRouter and the Responses
// API send. "" when it carries neither.
func sentReasoningEffort(params map[string]any) string {
	if effort, ok := params["reasoning_effort"].(string); ok {
		return effort
	}
	if reasoning, ok := params["reasoning"].(map[string]any); ok {
		if effort, ok := reasoning["effort"].(string); ok {
			return effort
		}
	}
	return ""
}
