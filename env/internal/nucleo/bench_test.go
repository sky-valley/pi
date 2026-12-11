package nucleo

import "testing"

// BenchmarkFuzzyPaths scores a fuzzy query against paths, most of which take
// the optimal (matrix) match.
func BenchmarkFuzzyPaths(b *testing.B) {
	paths := []string{
		"src/components/search/SearchResults.tsx",
		"packages/env/daemon/src/search.rs",
		"internal/nucleo/fuzzy_optimal.go",
		"docs/guides/searching-files.md",
		"node_modules/some-package/dist/index.js",
		"crates/nucleo-matcher/src/fuzzy_optimal.rs",
	}
	pattern := ParsePattern("srch rs", CaseIgnore, NormalizeSmart)
	m := NewMatcher(DefaultConfig().MatchPaths())
	var buf []rune
	b.ReportAllocs()
	for b.Loop() {
		for _, p := range paths {
			pattern.Score(NewStr(p, &buf), m)
		}
	}
}

func TestNewStrTakesBytesWithoutCopyingThem(t *testing.T) {
	path := []byte("src/components/search/SearchResults.tsx")
	buf := make([]rune, 0, len(path))
	allocs := testing.AllocsPerRun(100, func() { NewStr(path, &buf) })
	if allocs != 0 {
		t.Errorf("NewStr of ASCII bytes allocates %v times", allocs)
	}
	if got := NewStr(path, &buf).String(); got != string(path) {
		t.Errorf("NewStr(%q) holds %q", path, got)
	}
	if got, want := NewStr([]byte("éx"), &buf), NewStr("éx", new([]rune)); got.String() != want.String() || got.IsASCII() != want.IsASCII() {
		t.Errorf("NewStr of bytes holds %q (ASCII %v), of a string %q (ASCII %v)", got, got.IsASCII(), want, want.IsASCII())
	}
}
