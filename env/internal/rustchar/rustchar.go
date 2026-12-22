// Package rustchar is Rust's char properties, as the Rust daemon's toolchain
// (1.100.1, Unicode 18.0.0) has them, for the Go port of the daemon's search:
// Go's unicode package is Unicode 15.0.0, and the newer characters would
// otherwise class, lower and so sort differently. Each property is Go's,
// corrected where Rust's differs (tables.go, generated from what a Rust
// harness answers for every character: testdata/chars.rs).
package rustchar

//go:generate go test -run ^TestTablesAreCurrent$ -update .

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// span is a range of characters, both ends included.
type span struct{ lo, hi rune }

// delta corrects a Go property to Rust's: on are the characters Rust gives
// it and Go does not, off the reverse.
type delta struct{ on, off []span }

func in(spans []span, r rune) bool {
	_, found := slices.BinarySearchFunc(spans, r, func(s span, r rune) int {
		switch {
		case s.hi < r:
			return -1
		case s.lo > r:
			return 1
		}
		return 0
	})
	return found
}

func (d *delta) of(r rune, goHas bool) bool {
	if goHas {
		return !in(d.off, r)
	}
	return in(d.on, r)
}

// The properties as Go's unicode package has them.

func goLowercase(r rune) bool { return unicode.IsLower(r) || unicode.Is(unicode.Other_Lowercase, r) }

func goAlphabetic(r rune) bool {
	return unicode.IsLetter(r) || unicode.Is(unicode.Nl, r) || unicode.Is(unicode.Other_Alphabetic, r)
}

func goNumeric(r rune) bool { return unicode.IsNumber(r) }

func goWhitespace(r rune) bool { return unicode.Is(unicode.White_Space, r) }

func goCased(r rune) bool {
	return unicode.IsLower(r) || unicode.IsUpper(r) || unicode.IsTitle(r) ||
		unicode.Is(unicode.Other_Lowercase, r) || unicode.Is(unicode.Other_Uppercase, r)
}

// goCaseIgnorable is Case_Ignorable: Word_Break MidLetter, MidNumLet and
// Single_Quote, and the Mn, Me, Cf, Lm and Sk categories.
func goCaseIgnorable(r rune) bool {
	switch r {
	case '\'', '.', ':', '^', '`', 0xB7, 0x387, 0x55F, 0x5F4, 0x2018, 0x2019, 0x2024, 0x2027, 0xFE13, 0xFE52, 0xFE55, 0xFF07, 0xFF0E, 0xFF1A:
		return true
	}
	return unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf, unicode.Lm, unicode.Sk)
}

// goLower is Go's simple lower-case mapping.
func goLower(r rune) rune { return unicode.ToLower(r) }

// IsLowercase is char::is_lowercase: the Lowercase property.
func IsLowercase(r rune) bool { return lowercaseDelta.of(r, goLowercase(r)) }

// IsAlphabetic is char::is_alphabetic: the Alphabetic property.
func IsAlphabetic(r rune) bool { return alphabeticDelta.of(r, goAlphabetic(r)) }

// IsNumeric is char::is_numeric: the Nd, Nl and No categories.
func IsNumeric(r rune) bool { return numericDelta.of(r, goNumeric(r)) }

// IsWhitespace is char::is_whitespace: the White_Space property.
func IsWhitespace(r rune) bool { return whitespaceDelta.of(r, goWhitespace(r)) }

// caseIgnorable is the Case_Ignorable property.
func caseIgnorable(r rune) bool { return caseIgnorableDelta.of(r, goCaseIgnorable(r)) }

// cased is the Cased property of a character that is not case-ignorable
// (Final_Sigma reads it of no other).
func cased(r rune) bool { return casedDelta.of(r, goCased(r)) }

// AppendLowercase appends char::to_lowercase of r: İ lowers to i and a
// combining dot.
func AppendLowercase(out []rune, r rune) []rune {
	if r == 'İ' {
		return append(out, 'i', 0x307)
	}
	return append(out, lower(r))
}

// lower is r's simple lower-case mapping.
func lower(r rune) rune {
	if i, found := slices.BinarySearchFunc(lowerDelta[:], r, func(e [2]rune, r rune) int { return cmp.Compare(e[0], r) }); found {
		return lowerDelta[i][1]
	}
	return goLower(r)
}

// ToLowercase is str::to_lowercase: each character's char::to_lowercase,
// except a capital sigma ending a word, which lowers to ς.
func ToLowercase(s string) string {
	if isASCII(s) {
		return strings.ToLower(s)
	}
	runes := []rune(s)
	out := make([]rune, 0, len(runes))
	for i, r := range runes {
		if r == 'Σ' {
			if casedBefore(runes[:i]) && !casedAfter(runes[i+1:]) {
				out = append(out, 'ς')
			} else {
				out = append(out, 'σ')
			}
			continue
		}
		out = AppendLowercase(out, r)
	}
	return string(out)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// casedBefore and casedAfter are the Final_Sigma context: a cased letter
// before the sigma, across case-ignorable characters, and none after it.
func casedBefore(before []rune) bool {
	for i := len(before) - 1; i >= 0; i-- {
		if !caseIgnorable(before[i]) {
			return cased(before[i])
		}
	}
	return false
}

func casedAfter(after []rune) bool {
	for _, r := range after {
		if !caseIgnorable(r) {
			return cased(r)
		}
	}
	return false
}
