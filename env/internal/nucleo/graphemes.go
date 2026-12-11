package nucleo

import (
	"cmp"
	"slices"
	"unicode/utf8"
)

// Extended grapheme clusters as unicode-segmentation 1.14.0 finds them, the
// crate nucleo segments with: nucleo matches a grapheme by its first
// character.

type graphemeCat uint8

const (
	gcAny graphemeCat = iota
	gcCR
	gcControl
	gcExtend
	gcExtendedPictographic
	gcInCBConsonant
	gcL
	gcLF
	gcLV
	gcLVT
	gcPrepend
	gcRegionalIndicator
	gcSpacingMark
	gcT
	gcV
	gcZWJ
)

type graphemeRange struct {
	lo, hi rune
	cat    graphemeCat
}

// graphemeCategory is GraphemeCursor::grapheme_category.
func graphemeCategory(r rune) graphemeCat {
	if r <= 0x7e {
		switch {
		case r >= 0x20:
			return gcAny
		case r == '\n':
			return gcLF
		case r == '\r':
			return gcCR
		}
		return gcControl
	}
	// The first range that does not end before r.
	i, _ := slices.BinarySearchFunc(graphemeCategories[:], r, func(g graphemeRange, r rune) int { return cmp.Compare(g.hi, r) })
	if i < len(graphemeCategories) && graphemeCategories[i].lo <= r {
		return graphemeCategories[i].cat
	}
	return gcAny
}

func isInCBLinker(r rune) bool {
	for _, span := range incbLinkers {
		if r >= span[0] && r <= span[1] {
			return true
		}
	}
	return false
}

// isInCBExtend is the crate's is_incb_extend.
func isInCBExtend(cat graphemeCat, r rune) bool {
	return (cat == gcExtend || cat == gcZWJ) && r != 0x200c && !isInCBLinker(r)
}

type pairResult uint8

const (
	pairNotBreak pairResult = iota
	pairBreak
	pairExtended
	pairInCBConsonant
	pairRegional
	pairEmoji
)

// checkPair is the crate's check_pair, in its rules' order.
func checkPair(before, after graphemeCat) pairResult {
	switch {
	case before == gcCR && after == gcLF:
		return pairNotBreak // GB3
	case before == gcControl || before == gcCR || before == gcLF:
		return pairBreak // GB4
	case after == gcControl || after == gcCR || after == gcLF:
		return pairBreak // GB5
	case before == gcL && (after == gcL || after == gcV || after == gcLV || after == gcLVT):
		return pairNotBreak // GB6
	case (before == gcLV || before == gcV) && (after == gcV || after == gcT):
		return pairNotBreak // GB7
	case (before == gcLVT || before == gcT) && after == gcT:
		return pairNotBreak // GB8
	case after == gcExtend || after == gcZWJ:
		return pairNotBreak // GB9
	case after == gcSpacingMark:
		return pairExtended // GB9a
	case before == gcPrepend:
		return pairExtended // GB9b
	case after == gcInCBConsonant:
		return pairInCBConsonant // GB9c
	case before == gcZWJ && after == gcExtendedPictographic:
		return pairEmoji // GB11
	case before == gcRegionalIndicator && after == gcRegionalIndicator:
		return pairRegional // GB12, GB13
	}
	return pairBreak // GB999
}

// isBoundary decides the boundary before chars[i] (0 < i < len), with the
// whole text at hand.
func isBoundary(chars []rune, cats []graphemeCat, i int) bool {
	switch checkPair(cats[i-1], cats[i]) {
	case pairNotBreak, pairExtended:
		return false
	case pairInCBConsonant:
		for j := i - 1; j >= 0; j-- {
			switch {
			case isInCBExtend(cats[j], chars[j]):
				continue
			case isInCBLinker(chars[j]):
				return false
			}
			return true
		}
		return true
	case pairRegional:
		count := 0
		for j := i - 1; j >= 0 && cats[j] == gcRegionalIndicator; j-- {
			count++
		}
		return count%2 == 0
	case pairEmoji:
		// The character before is the ZWJ.
		for j := i - 2; j >= 0; j-- {
			switch cats[j] {
			case gcExtend:
				continue
			case gcExtendedPictographic:
				return false
			}
			return true
		}
		return true
	}
	return true
}

// graphemes is nucleo's chars::graphemes: the first character of each
// extended grapheme cluster of s (UTF-8).
func graphemes(s string, out []rune) []rune {
	out = out[:0]
	chars := make([]rune, 0, len(s))
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		chars = append(chars, r)
		s = s[size:]
	}
	cats := make([]graphemeCat, len(chars))
	for i, r := range chars {
		cats[i] = graphemeCategory(r)
	}
	for i, r := range chars {
		if i == 0 || isBoundary(chars, cats, i) {
			out = append(out, r)
		}
	}
	return out
}
