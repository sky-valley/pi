package nucleo

import "slices"

// Substring matching (exact.rs).

// firstCharScore is the score of a match starting at i: its first
// character's bonus, doubled, and one character's match.
func (m *Matcher) firstCharScore(haystack []rune, i int, class charClass) (score, bonus uint16) {
	prev := m.config.initialCharClass
	if i > 0 {
		prev = m.config.asciiClass(byte(haystack[i-1]))
	}
	bonus = m.config.bonusFor(prev, class)
	return bonus*bonusFirstCharMult + scoreMatch, bonus
}

// substringMatch1ASCII is Matcher::substring_match_1_ascii: the best place
// of one character.
func (m *Matcher) substringMatch1ASCII(haystack []rune, c rune, indices *[]uint32) (uint16, bool) {
	var maxScore uint16
	maxPos := 0
	if m.config.ignoreCase && c >= 'a' && c <= 'z' {
		for i, h := range haystack {
			if h != c && h != c-32 {
				continue
			}
			score, bonus := m.firstCharScore(haystack, i, m.config.asciiClass(byte(h)))
			if score > maxScore {
				maxPos, maxScore = i, score
				if bonus >= m.config.bonusBoundaryWhite {
					break
				}
			}
		}
	} else {
		class := m.config.asciiClass(byte(c))
		for i, h := range haystack {
			if h != c {
				continue
			}
			score, bonus := m.firstCharScore(haystack, i, class)
			if score > maxScore {
				maxPos, maxScore = i, score
				if bonus >= m.config.bonusBoundaryWhite {
					break
				}
			}
		}
	}
	if maxScore == 0 {
		return 0, false
	}
	if indices != nil {
		*indices = append(*indices, uint32(maxPos))
	}
	return maxScore, true
}

// substringMatchASCIIWithPrefilter is
// Matcher::substring_match_ascii_with_prefilter: the best of the candidate
// starts whose rest matches.
func (m *Matcher) substringMatchASCIIWithPrefilter(haystack, needle []rune, prefilterLen int, candidates []int) (uint16, int) {
	rest := needle[prefilterLen:]
	var maxScore uint16
	maxPos := 0
	for _, i := range candidates {
		score, bonus := m.firstCharScore(haystack, i, m.config.asciiClass(byte(haystack[i])))
		if score > maxScore && m.restMatches(haystack[i+prefilterLen:min(i+len(needle), len(haystack))], rest) {
			maxPos, maxScore = i, score
			if bonus >= m.config.bonusBoundaryWhite {
				break
			}
		}
	}
	return maxScore, maxPos
}

func (m *Matcher) restMatches(haystack, needle []rune) bool {
	if len(haystack) != len(needle) {
		return false
	}
	for i := range haystack {
		if m.config.normalizeChar(true, haystack[i]) != needle[i] {
			return false
		}
	}
	return true
}

// positions are memchr's (or memchr2's) matches: every place of a or b.
func positions(haystack []rune, a, b rune) []int {
	var out []int
	for i, c := range haystack {
		if c == a || c == b {
			out = append(out, i)
		}
	}
	return out
}

// findIter is memmem::find_iter: the non-overlapping places of needle.
func findIter(haystack, needle []rune) []int {
	var out []int
	for i := 0; i+len(needle) <= len(haystack); {
		if slices.Equal(haystack[i:i+len(needle)], needle) {
			out = append(out, i)
			i += max(1, len(needle))
			continue
		}
		i++
	}
	return out
}

// substringMatchASCII is Matcher::substring_match_ascii.
func (m *Matcher) substringMatchASCII(haystack, needle []rune, indices *[]uint32) (uint16, bool) {
	var maxScore uint16
	maxPos := 0
	if m.config.ignoreCase {
		letter := -1
		for i, c := range needle {
			if c >= 'a' && c <= 'z' {
				letter = i
				break
			}
		}
		switch letter {
		case -1:
			// No letter: a case-sensitive search finds the same.
		case 0:
			maxScore, maxPos = m.substringMatchASCIIWithPrefilter(haystack, needle, 1,
				positions(haystack[:len(haystack)-len(needle)+1], needle[0], needle[0]-32))
			if maxScore == 0 {
				return 0, false
			}
		case 1:
			maxScore, maxPos = m.substringMatchASCIIWithPrefilter(haystack, needle, 1,
				positions(haystack[:len(haystack)-len(needle)+1], needle[0], needle[0]))
			if maxScore == 0 {
				return 0, false
			}
		default:
			maxScore, maxPos = m.substringMatchASCIIWithPrefilter(haystack, needle, 1,
				findIter(haystack[:len(haystack)-len(needle)+letter], needle))
			if maxScore == 0 {
				return 0, false
			}
		}
	}
	if maxScore == 0 {
		class := m.config.asciiClass(byte(needle[0]))
		for _, i := range findIter(haystack, needle) {
			score, bonus := m.firstCharScore(haystack, i, class)
			if score > maxScore {
				maxPos, maxScore = i, score
				if bonus >= m.config.bonusBoundaryWhite {
					break
				}
			}
		}
		if maxScore == 0 {
			return 0, false
		}
	}
	return m.calculateScore(true, true, haystack, needle, maxPos, maxPos+len(needle), indices), true
}

// substringMatch1NonASCII is Matcher::substring_match_1_non_ascii; as
// upstream, the previous character's class only moves on at matches.
func (m *Matcher) substringMatch1NonASCII(haystack []rune, needle rune, start int, indices *[]uint32) uint16 {
	var maxScore uint16
	maxPos := 0
	prevClass := m.config.initialCharClass
	if start > 0 {
		prevClass = m.config.class(false, haystack[start-1])
	}
	for i, c := range haystack[start:] {
		c, class := m.config.classAndNormalize(false, c)
		if c != needle {
			continue
		}
		bonus := m.config.bonusFor(prevClass, class)
		prevClass = class
		score := bonus*bonusFirstCharMult + scoreMatch
		if score > maxScore {
			maxPos, maxScore = i, score
			if bonus >= m.config.bonusBoundaryWhite {
				break
			}
		}
	}
	if indices != nil {
		*indices = append(*indices, uint32(maxPos+start))
	}
	return maxScore
}

// substringMatchNonASCII is Matcher::substring_match_non_ascii; as upstream,
// the previous character's class only moves on at first-character matches,
// and the last possible start is not tried.
func (m *Matcher) substringMatchNonASCII(nASCII bool, haystack, needle []rune, start int, indices *[]uint32) (uint16, bool) {
	var maxScore uint16
	maxPos := 0
	prevClass := m.config.initialCharClass
	if start > 0 {
		prevClass = m.config.class(false, haystack[start-1])
	}
	end := len(haystack) - len(needle)
	for i, c := range haystack[start:end] {
		c, class := m.config.classAndNormalize(false, c)
		if c != needle[0] {
			continue
		}
		bonus := m.config.bonusFor(prevClass, class)
		prevClass = class
		score := bonus*bonusFirstCharMult + scoreMatch
		if score > maxScore && m.restMatchesChars(haystack[start+i+1:start+i+len(needle)], needle[1:]) {
			maxPos, maxScore = i, score
			if bonus >= m.config.bonusBoundaryWhite {
				break
			}
		}
	}
	if maxScore == 0 {
		return 0, false
	}
	return m.calculateScore(false, nASCII, haystack, needle, start+maxPos, start+maxPos+len(needle), indices), true
}

func (m *Matcher) restMatchesChars(haystack, needle []rune) bool {
	if len(haystack) != len(needle) {
		return false
	}
	for i := range haystack {
		if m.config.normalizeChar(false, haystack[i]) != needle[i] {
			return false
		}
	}
	return true
}
