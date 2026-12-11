package nucleo

// findASCIIIgnoreCase is find_ascii_ignore_case: the first c, or its upper
// case for a lower-case letter.
func findASCIIIgnoreCase(c rune, haystack []rune) int {
	if c >= 'a' && c <= 'z' {
		return indexRune2(haystack, c, c-32)
	}
	return indexRune(c, haystack)
}

func findASCIIIgnoreCaseRev(c rune, haystack []rune) int {
	if c >= 'a' && c <= 'z' {
		for i := len(haystack) - 1; i >= 0; i-- {
			if haystack[i] == c || haystack[i] == c-32 {
				return i
			}
		}
		return -1
	}
	return lastIndexRune(c, haystack)
}

func indexRune(c rune, s []rune) int {
	for i, r := range s {
		if r == c {
			return i
		}
	}
	return -1
}

func indexRune2(s []rune, a, b rune) int {
	for i, r := range s {
		if r == a || r == b {
			return i
		}
	}
	return -1
}

func lastIndexRune(c rune, s []rune) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == c {
			return i
		}
	}
	return -1
}

// prefilterASCII is Matcher::prefilter_ascii: where the first character of a
// match can be, where a greedy match ends, and (unless onlyGreedy) the last
// place the needle's last character occurs.
func (m *Matcher) prefilterASCII(haystack, needle []rune, onlyGreedy bool) (start, greedyEnd, end int, ok bool) {
	find, findRev := indexRune, lastIndexRune
	if m.config.ignoreCase {
		find, findRev = findASCIIIgnoreCase, findASCIIIgnoreCaseRev
	}
	start = find(needle[0], haystack[:len(haystack)-len(needle)+1])
	if start < 0 {
		return 0, 0, 0, false
	}
	greedyEnd = start + 1
	haystack = haystack[greedyEnd:]
	for _, c := range needle[1:] {
		idx := find(c, haystack)
		if idx < 0 {
			return 0, 0, 0, false
		}
		idx++
		greedyEnd += idx
		haystack = haystack[idx:]
	}
	if onlyGreedy {
		return start, greedyEnd, greedyEnd, true
	}
	end = greedyEnd
	if i := findRev(needle[len(needle)-1], haystack); i >= 0 {
		end += i + 1
	}
	return start, greedyEnd, end, true
}

// prefilterNonASCII is Matcher::prefilter_non_ascii.
func (m *Matcher) prefilterNonASCII(haystack []rune, needle Str, onlyGreedy bool) (start, end int, ok bool) {
	needleChar := needle.chars[0]
	start = -1
	for i, c := range haystack[:len(haystack)-needle.Len()+1] {
		if m.config.normalizeChar(false, c) == needleChar {
			start = i
			break
		}
	}
	if start < 0 {
		return 0, 0, false
	}
	needleChar = needle.chars[needle.Len()-1]
	if onlyGreedy {
		if len(haystack)-start < needle.Len() {
			return 0, 0, false
		}
		return start, start + 1, true
	}
	rest := haystack[start+1:]
	found := -1
	for i := len(rest) - 1; i >= 0; i-- {
		if m.config.normalizeChar(false, rest[i]) == needleChar {
			found = len(rest) - 1 - i
			break
		}
	}
	if found < 0 {
		return 0, 0, false
	}
	end = len(haystack) - found
	if end-start < needle.Len() {
		return 0, 0, false
	}
	return start, end, true
}
