// Package nucleo is the nucleo-matcher crate (0.3.1, with its default
// features) in Go: the fzf-like fuzzy matcher the Rust daemon's file search
// ranks with. Scores and match positions are nucleo's own, its quirks
// included, so a query ranks the same entries in the same order as the Rust
// daemon does.
//
// Only the parts the search uses are exported; the algorithms are complete.
package nucleo

import "runtime"

const (
	scoreMatch          uint16 = 16
	penaltyGapStart     uint16 = 3
	penaltyGapExtension uint16 = 1
	prefixBonusScale    uint16 = 2
	maxPrefixBonus             = bonusBoundary
	bonusBoundary              = scoreMatch / 2
	bonusCamel123              = bonusBoundary - penaltyGapStart
	bonusNonWord               = bonusBoundary
	bonusConsecutive           = penaltyGapStart + penaltyGapExtension
	bonusFirstCharMult  uint16 = 2
)

// Config is nucleo's Config.
type Config struct {
	delimiterChars         string
	bonusBoundaryWhite     uint16
	bonusBoundaryDelimiter uint16
	initialCharClass       charClass
	normalize              bool
	ignoreCase             bool
	preferPrefix           bool
}

// DefaultConfig is Config::DEFAULT.
func DefaultConfig() Config {
	return Config{
		delimiterChars:         "/,:;|",
		bonusBoundaryWhite:     bonusBoundary + 2,
		bonusBoundaryDelimiter: bonusBoundary + 1,
		initialCharClass:       classWhitespace,
		normalize:              true,
		ignoreCase:             true,
	}
}

// MatchPaths is Config::match_paths: bonuses for matching file paths.
func (c Config) MatchPaths() Config {
	if runtime.GOOS == "windows" {
		c.delimiterChars = "/\\"
	} else {
		c.delimiterChars = "/"
	}
	c.bonusBoundaryWhite = bonusBoundary
	c.initialCharClass = classDelimiter
	return c
}

// bonusFor is Config::bonus_for.
func (c *Config) bonusFor(prev, class charClass) uint16 {
	if class > classDelimiter {
		switch prev {
		case classWhitespace:
			return c.bonusBoundaryWhite
		case classDelimiter:
			return c.bonusBoundaryDelimiter
		case classNonWord:
			return bonusBoundary
		}
	}
	switch {
	case prev == classLower && class == classUpper || prev != classNumber && class == classNumber:
		return bonusCamel123
	case class == classWhitespace:
		return c.bonusBoundaryWhite
	case class == classNonWord:
		return bonusNonWord
	}
	return 0
}

// Matcher is nucleo's Matcher: its configuration and scratch memory. A
// Matcher is not safe for concurrent use.
type Matcher struct {
	config Config
}

// NewMatcher is Matcher::new.
func NewMatcher(config Config) *Matcher { return &Matcher{config: config} }

// none is a failed match.
const none = false

// fuzzyMatch is Matcher::fuzzy_match / fuzzy_indices.
func (m *Matcher) fuzzyMatch(haystack, needle Str, indices *[]uint32) (uint16, bool) {
	if needle.Len() > haystack.Len() {
		return 0, none
	}
	if needle.Len() == 0 {
		return 0, true
	}
	if needle.Len() == haystack.Len() {
		return m.exactMatchImpl(haystack, needle, 0, haystack.Len(), indices)
	}
	h, n := haystack.chars, needle.chars
	switch {
	case haystack.ascii && needle.ascii:
		if len(n) == 1 {
			return m.substringMatch1ASCII(h, n[0], indices)
		}
		start, greedyEnd, end, ok := m.prefilterASCII(h, n, false)
		if !ok {
			return 0, none
		}
		if len(n) == end-start {
			return m.calculateScore(true, true, h, n, start, greedyEnd, indices), true
		}
		return m.fuzzyMatchOptimal(true, true, h, n, start, greedyEnd, end, indices)
	case haystack.ascii:
		// A purely ASCII haystack never matches a needle of characters.
		return 0, none
	}
	if len(n) == 1 {
		start, _, ok := m.prefilterNonASCII(h, needle, true)
		if !ok {
			return 0, none
		}
		return m.substringMatch1NonASCII(h, n[0], start, indices), true
	}
	start, end, ok := m.prefilterNonASCII(h, needle, false)
	if !ok {
		return 0, none
	}
	if len(n) == end-start {
		return m.exactMatchImpl(haystack, needle, start, end, indices)
	}
	return m.fuzzyMatchOptimal(false, needle.ascii, h, n, start, start+1, end, indices)
}

// fuzzyMatchGreedy is Matcher::fuzzy_match_greedy / fuzzy_indices_greedy.
func (m *Matcher) fuzzyMatchGreedy(haystack, needle Str, indices *[]uint32) (uint16, bool) {
	if needle.Len() > haystack.Len() {
		return 0, none
	}
	if needle.Len() == 0 {
		return 0, true
	}
	if needle.Len() == haystack.Len() {
		return m.exactMatchImpl(haystack, needle, 0, haystack.Len(), indices)
	}
	h, n := haystack.chars, needle.chars
	switch {
	case haystack.ascii && needle.ascii:
		start, greedyEnd, _, ok := m.prefilterASCII(h, n, true)
		if !ok {
			return 0, none
		}
		if len(n) == greedyEnd-start {
			return m.calculateScore(true, true, h, n, start, greedyEnd, indices), true
		}
		return m.fuzzyMatchGreedyImpl(true, true, h, n, start, greedyEnd, indices)
	case haystack.ascii:
		return 0, none
	}
	start, _, ok := m.prefilterNonASCII(h, needle, true)
	if !ok {
		return 0, none
	}
	return m.fuzzyMatchGreedyImpl(false, needle.ascii, h, n, start, start+1, indices)
}

// substringMatch is Matcher::substring_match / substring_indices.
func (m *Matcher) substringMatch(haystack, needle Str, indices *[]uint32) (uint16, bool) {
	if needle.Len() > haystack.Len() {
		return 0, none
	}
	if needle.Len() == 0 {
		return 0, true
	}
	if needle.Len() == haystack.Len() {
		return m.exactMatchImpl(haystack, needle, 0, haystack.Len(), indices)
	}
	h, n := haystack.chars, needle.chars
	switch {
	case haystack.ascii && needle.ascii:
		if len(n) == 1 {
			return m.substringMatch1ASCII(h, n[0], indices)
		}
		return m.substringMatchASCII(h, n, indices)
	case haystack.ascii:
		return 0, none
	}
	if len(n) == 1 {
		start, _, ok := m.prefilterNonASCII(h, needle, true)
		if !ok {
			return 0, none
		}
		return m.substringMatch1NonASCII(h, n[0], start, indices), true
	}
	start, _, ok := m.prefilterNonASCII(h, needle, false)
	if !ok {
		return 0, none
	}
	return m.substringMatchNonASCII(needle.ascii, h, n, start, indices)
}

// exactMatch is Matcher::exact_match / exact_indices.
func (m *Matcher) exactMatch(haystack, needle Str, indices *[]uint32) (uint16, bool) {
	if needle.Len() == 0 {
		return 0, true
	}
	leading, trailing := 0, 0
	if !isWhitespace(needle.chars[0]) {
		leading = haystack.leadingWhiteSpace()
	}
	if !isWhitespace(needle.chars[needle.Len()-1]) {
		trailing = haystack.trailingWhiteSpace()
	}
	if trailing == haystack.Len() {
		return 0, none
	}
	return m.exactMatchImpl(haystack, needle, leading, haystack.Len()-trailing, indices)
}

// prefixMatch is Matcher::prefix_match / prefix_indices.
func (m *Matcher) prefixMatch(haystack, needle Str, indices *[]uint32) (uint16, bool) {
	if needle.Len() == 0 {
		return 0, true
	}
	leading := 0
	if !isWhitespace(needle.chars[0]) {
		leading = haystack.leadingWhiteSpace()
	}
	if haystack.Len()-leading < needle.Len() {
		return 0, none
	}
	return m.exactMatchImpl(haystack, needle, leading, needle.Len()+leading, indices)
}

// postfixMatch is Matcher::postfix_match / postfix_indices.
func (m *Matcher) postfixMatch(haystack, needle Str, indices *[]uint32) (uint16, bool) {
	if needle.Len() == 0 {
		return 0, true
	}
	trailing := 0
	if !isWhitespace(needle.chars[needle.Len()-1]) {
		trailing = haystack.trailingWhiteSpace()
	}
	if haystack.Len()-trailing < needle.Len() {
		return 0, none
	}
	return m.exactMatchImpl(haystack, needle, haystack.Len()-needle.Len()-trailing, haystack.Len()-trailing, indices)
}

// exactMatchImpl is Matcher::exact_match_impl: needle against
// haystack[start:end], characters compared normalized.
func (m *Matcher) exactMatchImpl(haystack, needle Str, start, end int, indices *[]uint32) (uint16, bool) {
	if needle.Len() != end-start {
		return 0, none
	}
	if haystack.ascii && !needle.ascii {
		return 0, none
	}
	h, n := haystack.chars, needle.chars
	if haystack.ascii && !m.config.ignoreCase {
		// Upstream compares the whole haystack here, not the range.
		if !equalRunes(h, n) {
			return 0, none
		}
	} else {
		for i := range n {
			if m.config.normalizeChar(haystack.ascii, h[start+i]) != m.config.normalizeChar(needle.ascii, n[i]) {
				return 0, none
			}
		}
	}
	return m.calculateScore(haystack.ascii, needle.ascii, h, n, start, end, indices), true
}

func equalRunes(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// calculateScore is Matcher::calculate_score: the score of the match that
// starts at start and ends before end, matching needle's characters greedily.
func (m *Matcher) calculateScore(hASCII, nASCII bool, haystack, needle []rune, start, end int, indices *[]uint32) uint16 {
	c := &m.config
	prevClass := c.initialCharClass
	if start > 0 {
		prevClass = c.class(hASCII, haystack[start-1])
	}
	next := 0
	needleChar := needle[next]
	next++
	inGap := false
	consecutive := 1
	if indices != nil {
		*indices = append(*indices, uint32(start))
	}
	class := c.class(hASCII, haystack[start])
	firstBonus := c.bonusFor(prevClass, class)
	score := scoreMatch + firstBonus*bonusFirstCharMult
	prevClass = class
	if next < len(needle) {
		needleChar = needle[next]
		next++
	}
	for i := start + 1; i < end; i++ {
		ch, class := c.classAndNormalize(hASCII, haystack[i])
		if ch == needleChar {
			if indices != nil {
				*indices = append(*indices, uint32(i))
			}
			bonus := c.bonusFor(prevClass, class)
			if consecutive != 0 {
				if bonus >= bonusBoundary && bonus > firstBonus {
					firstBonus = bonus
				}
				bonus = max(bonus, firstBonus, bonusConsecutive)
			} else {
				firstBonus = bonus
			}
			score += scoreMatch + bonus
			inGap = false
			consecutive++
			if next < len(needle) {
				needleChar = needle[next]
				next++
			}
		} else {
			penalty := penaltyGapStart
			if inGap {
				penalty = penaltyGapExtension
			}
			score = saturatingSub(score, penalty)
			inGap = true
			consecutive = 0
		}
		prevClass = class
	}
	if c.preferPrefix {
		if start != 0 {
			penalty := penaltyGapStart + penaltyGapStart*uint16(min(start-1, 0xffff))
			score += saturatingSub(maxPrefixBonus, penalty/prefixBonusScale)
		} else {
			score += maxPrefixBonus
		}
	}
	return score
}

func saturatingSub(a, b uint16) uint16 {
	if a < b {
		return 0
	}
	return a - b
}
