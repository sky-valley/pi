package nucleo

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"os"
	"reflect"
	"runtime"
	"testing"
)

// testdata/oracle.jsonl.gz holds what nucleo-matcher 0.3.1 (with
// unicode-segmentation 1.14.0) answers for pattern and haystack pairs, with
// Config::DEFAULT.match_paths() on Linux, CaseMatching::Ignore and
// Normalization::Smart, as the Rust daemon's search parses queries: the
// haystack as Utf32Str::new holds it, each atom's needle, scores and
// positions, and the pattern's positions in the haystack held as characters.
// It is captured from the crate (a Rust harness, see the file's first line),
// never edited.

type oracleAtom struct {
	Negative     bool     `json:"negative"`
	Kind         string   `json:"kind"`
	Needle       []rune   `json:"needle"`
	ASCII        bool     `json:"ascii"`
	Score        *uint16  `json:"score"`
	IndicesScore *uint16  `json:"indicesScore"`
	Indices      []uint32 `json:"indices"`
}

type oracleCase struct {
	Pattern        string       `json:"pattern"`
	Haystack       string       `json:"haystack"`
	ASCII          bool         `json:"ascii"`
	Chars          []rune       `json:"chars"`
	Atoms          []oracleAtom `json:"atoms"`
	Score          *uint32      `json:"score"`
	IndicesScore   *uint32      `json:"indicesScore"`
	Indices        []uint32     `json:"indices"`
	UnicodeScore   *uint32      `json:"unicodeScore"`
	UnicodeIndices []uint32     `json:"unicodeIndices"`
}

var kindNames = map[AtomKind]string{Fuzzy: "fuzzy", Substring: "substring", Prefix: "prefix", Postfix: "postfix", Exact: "exact"}

func optional[T any](value T, ok bool) *T {
	if !ok {
		return nil
	}
	return &value
}

func orEmpty(s []uint32) []uint32 {
	if s == nil {
		return []uint32{}
	}
	return s
}

func readOracle(t *testing.T) []oracleCase {
	t.Helper()
	path := os.Getenv("NUCLEO_ORACLE")
	if path == "" {
		path = "testdata/oracle.jsonl.gz"
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	scanner := bufio.NewScanner(z)
	scanner.Buffer(nil, 1<<24)
	var cases []oracleCase
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		var c oracleCase
		if err := json.Unmarshal(line, &c); err != nil {
			t.Fatal(err)
		}
		cases = append(cases, c)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 1000 {
		t.Fatalf("the oracle holds %d cases", len(cases))
	}
	return cases
}

func TestMatchesTheCrate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("captured with Linux's path delimiters")
	}
	m := NewMatcher(DefaultConfig().MatchPaths())
	failures := 0
	for _, c := range readOracle(t) {
		var buf []rune
		h := NewStr(c.Haystack, &buf)
		pattern := ParsePattern(c.Pattern, CaseIgnore, NormalizeSmart)
		var got oracleCase
		got.Pattern, got.Haystack, got.ASCII, got.Chars = c.Pattern, c.Haystack, h.IsASCII(), h.Chars()
		for i := range pattern.Atoms {
			a := &pattern.Atoms[i]
			var indices []uint32
			score, ok := a.Score(h, m)
			iscore, iok := a.Indices(h, m, &indices)
			got.Atoms = append(got.Atoms, oracleAtom{
				Negative: a.Negative, Kind: kindNames[a.Kind], Needle: a.NeedleText().Chars(), ASCII: a.NeedleText().IsASCII(),
				Score: optional(score, ok), IndicesScore: optional(iscore, iok), Indices: orEmpty(indices),
			})
		}
		score, ok := pattern.Score(h, m)
		got.Score = optional(score, ok)
		var indices []uint32
		iscore, iok := pattern.Indices(h, m, &indices)
		got.IndicesScore, got.Indices = optional(iscore, iok), orEmpty(indices)
		var uindices []uint32
		uscore, uok := pattern.Indices(Unicode([]rune(c.Haystack)), m, &uindices)
		got.UnicodeScore, got.UnicodeIndices = optional(uscore, uok), orEmpty(uindices)
		want := c
		want.Indices, want.UnicodeIndices = orEmpty(want.Indices), orEmpty(want.UnicodeIndices)
		for i := range want.Atoms {
			want.Atoms[i].Indices = orEmpty(want.Atoms[i].Indices)
		}
		if want.Atoms == nil {
			want.Atoms = []oracleAtom{}
		}
		if got.Atoms == nil {
			got.Atoms = []oracleAtom{}
		}
		if !reflect.DeepEqual(got, want) {
			failures++
			if failures <= 20 {
				g, _ := json.Marshal(got)
				w, _ := json.Marshal(want)
				t.Errorf("%q in %q:\n  go:   %s\n  rust: %s", c.Pattern, c.Haystack, g, w)
			}
		}
	}
	if failures > 0 {
		t.Errorf("%d cases differ", failures)
	}
}

func TestNormalizeKeepsUpstreamsTableSlip(t *testing.T) {
	// normalize.rs builds its second and third tables from the first one's
	// values: U+1D04 (small capital C) is DATA2's third entry, so it takes
	// DATA1's third value, 'A'.
	for _, c := range []struct{ in, want rune }{{'ä', 'a'}, {0x1D00, 'A'}, {0x1D04, 'A'}, {0x2071, 'A'}, {0x2184, 'E'}, {'x', 'x'}} {
		if got := Normalize(c.in); got != c.want {
			t.Errorf("Normalize(%U) = %q, want %q", c.in, got, c.want)
		}
	}
}
