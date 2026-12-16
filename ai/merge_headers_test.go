package ai_test

import (
	"reflect"
	"testing"

	"github.com/sky-valley/pi/ai"
)

// Characterization of the exported MergeHeaders (upstream 13002ed29 made pi's
// mergeHeaders public; its behaviour is unchanged): the override's headers
// over the base's, names compared case-insensitively, a deletion marker kept,
// nil when both are nil.
func TestMergeHeadersExported(t *testing.T) {
	if got := ai.MergeHeaders(nil, nil); got != nil {
		t.Errorf("MergeHeaders(nil, nil) = %v, want nil", got)
	}
	base := ai.ProviderHeaders{"User-Agent": ai.HeaderValue("base"), "X-Keep": ai.HeaderValue("k"), "x-drop": ai.HeaderValue("d")}
	override := ai.ProviderHeaders{"user-agent": ai.HeaderValue("over"), "X-DROP": nil}
	got := ai.MergeHeaders(base, override)
	want := ai.ProviderHeaders{"user-agent": override["user-agent"], "X-Keep": base["X-Keep"], "X-DROP": nil}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("MergeHeaders = %v, want %v", got, want)
	}
	if got := ai.MergeHeaders(base, nil); !reflect.DeepEqual(got, base) {
		t.Errorf("MergeHeaders(base, nil) = %v, want a copy of base", got)
	}
	if got := ai.MergeHeaders(nil, ai.ProviderHeaders{}); got == nil || len(got) != 0 {
		t.Errorf("MergeHeaders(nil, {}) = %#v, want an empty non-nil map", got)
	}
}
