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
