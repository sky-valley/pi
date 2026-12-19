package providers

import (
	"math"
	"regexp"
	"strings"
)

// Google model ID checks (pi google-model-id.ts, upstream ab4f5645a,
// f85707971). They miss Gemini IDs without a version, such as gemini-helium,
// so the built-in catalog combines them with models.dev's thinking levels to
// set the compat flags (thinkingConfig, requiresToolCallId,
// supportsStrictMode) on every Google model. The API code (google.go) falls
// back to them only for models without the flags, such as models.json
// entries. That fallback is temporary: removing it is a breaking change for
// models.json users of Gemini 3+, who then set the flags themselves.

var (
	// Gemini 3 Pro/Flash ids with or without a minor version, such as
	// gemini-3-flash-preview, gemini-3.1-pro-preview and gemini-3.8-flash.
	gemini3LevelRe = regexp.MustCompile(`gemini-3(?:\.\d+)?-(?:pro|flash)`)
	// Both hosted Gemma 4 naming forms: gemma-4-* and gemma4-*.
	gemma4Re = regexp.MustCompile(`gemma-?4`)
	// Unanchored: some hosts prefix the ID, e.g. randomprefix-gemini-4-argon
	// (upstream fe8a6f5dc, #12321).
	geminiMajorRe = regexp.MustCompile(`gemini(?:-live)?-(\d+)`)
)

// usesThinkingLevelByID reports whether the model ID names a model that takes
// thinkingLevel: Gemini 3 Pro or Flash, Gemini 4+, Gemma 4 (upstream
// 16235fd93, 1692bba63).
func usesThinkingLevelByID(modelID string) bool {
	id := strings.ToLower(modelID)
	// Gemini 4 and later, such as gemini-4-argon (upstream 1692bba63, #10890),
	// read off the major version since fe8a6f5dc; no version reads as 0.
	major, _ := getGeminiMajorVersion(id)
	return gemini3LevelRe.MatchString(id) ||
		major >= 4 ||
		id == "gemini-flash-latest" ||
		id == "gemini-flash-lite-latest" ||
		gemma4Re.MatchString(id)
}

// isGemini3OrLaterByID reports whether the model ID names Gemini 3 or later by
// its version, such as gemini-3.1-pro or vendor-gemini-4-argon.
func isGemini3OrLaterByID(modelID string) bool {
	major, _ := getGeminiMajorVersion(modelID)
	return major >= 3
}

// getGeminiMajorVersion extracts the first Gemini major version in the ID,
// wherever it sits, such as 4 for gemini-4-argon; false without one.
func getGeminiMajorVersion(modelID string) (int, bool) {
	m := geminiMajorRe.FindStringSubmatch(strings.ToLower(modelID))
	if m == nil {
		return 0, false
	}
	// pi's Number.parseInt never wraps (a long run is a huge number or
	// Infinity, so always a later major); saturate rather than overflow.
	n := 0
	for _, c := range m[1] {
		d := int(c - '0')
		if n > (math.MaxInt-d)/10 {
			return math.MaxInt, true
		}
		n = n*10 + d
	}
	return n, true
}
