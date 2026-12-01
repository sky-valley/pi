package providers

import (
	"github.com/sky-valley/pi/ai"
	"github.com/sky-valley/pi/internal/jstext"
)

// OpenRouter's native_finish_reason, ported from pi
// utils/openrouter-finish-reason.ts (upstream ddf5868d2, #11931): the upstream
// provider's own finish reason, which OpenRouter sends next to the
// OpenAI-style finish_reason it normalizes it into. Recorded for diagnostics,
// and used to catch upstream failures that OpenRouter reports as an empty
// stop.

// readOpenRouterNativeFinishReason is pi's readOpenRouterNativeFinishReason:
// the choice's native_finish_reason when it is a non-empty string, an
// OpenRouter extension the OpenAI SDK types do not declare.
func readOpenRouterNativeFinishReason(choice any) (string, bool) {
	native, isString := jsGet(choice, "native_finish_reason").(string)
	return native, isString && native != ""
}

// applyOpenRouterNativeFinishReason is pi's applyOpenRouterNativeFinishReason.
// It records a native reason that differs from finishReason on a message whose
// stop reason was already mapped from finishReason: RawStopReason becomes e.g.
// "stop.MALFORMED_RESPONSE" (the format of openai-responses'
// "incomplete.max_output_tokens"), and an error message gets the native reason
// appended. The stop reason itself is unchanged.
//
// finishReason is the wire value, of whatever type: pi's === never equals a
// non-string to the native reason, and its template literal writes String().
func applyOpenRouterNativeFinishReason(message *ai.AssistantMessage, finishReason any, nativeReason string) {
	if text, isString := finishReason.(string); isString && text == nativeReason {
		return
	}
	message.RawStopReason = jsStringField(finishReason) + "." + nativeReason
	if message.StopReason == ai.StopError && message.ErrorMessage != "" {
		// Appended, not replaced: retry matching relies on the finish_reason message prefix.
		message.ErrorMessage += " (native_finish_reason: " + nativeReason + ")"
	}
}

// flagOpenRouterEmptyStop is pi's flagOpenRouterEmptyStop (upstream
// 9b911b409, #12407; narrowed to MALFORMED_RESPONSE by 4bd98dd63). It turns an
// OpenRouter stop with native_finish_reason "MALFORMED_RESPONSE" and no
// visible output (text or tool calls; reasoning does not count) into a
// retryable error.
//
// OpenRouter reports Gemini's transient MALFORMED_RESPONSE as finish_reason
// "stop" when reasoning has already streamed, which would otherwise end the
// turn silently with only a thinking block. Matching malformed_response
// directly avoids maintaining OpenRouter's unpublished clean-stop mapping;
// other empty stops keep stop with RawStopReason recorded for diagnostics.
// The message matches the retry pattern for OpenRouter's own "Provider
// returned an empty response". The fold is toLowerCase and the emptiness test
// trim, with JavaScript's semantics (jstext): a lowercase comparison, not a
// case fold, so U+017F LONG S is not "s", and strings.TrimSpace would keep
// U+FEFF as visible text.
func flagOpenRouterEmptyStop(message *ai.AssistantMessage, nativeReason string) {
	if message.StopReason != ai.StopStop || jstext.ToLower(nativeReason) != "malformed_response" {
		return
	}
	for _, block := range message.Content {
		switch block := block.(type) {
		case ai.ToolCall:
			return
		case ai.TextContent:
			if jstext.Trim(block.Text) != "" {
				return
			}
		}
	}
	message.StopReason = ai.StopError
	message.ErrorMessage = "OpenRouter returned an empty response (native_finish_reason: " + nativeReason + ")"
}
