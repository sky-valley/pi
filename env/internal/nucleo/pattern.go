package nucleo

import "strings"

// CaseMatching is nucleo's CaseMatching.
type CaseMatching uint8

const (
	// CaseRespect never matches a character's case-folded form.
	CaseRespect CaseMatching = iota
	// CaseIgnore always does.
	CaseIgnore
	// CaseSmart ignores case when the atom has no upper-case character.
	CaseSmart
)

// Normalization is nucleo's Normalization.
type Normalization uint8

const (
	// NormalizeNever never matches a character's normalized form.
	NormalizeNever Normalization = iota
	// NormalizeSmart does unless the atom holds a character that would be
	// normalized.
	NormalizeSmart
)

// AtomKind is nucleo's AtomKind.
type AtomKind uint8

const (
	// Fuzzy matches the needle's characters in order, with gaps.
	Fuzzy AtomKind = iota
	// Substring ('foo, !foo) matches them without gaps.
	Substring
	// Prefix (^foo) matches them at the start.
	Prefix
	// Postfix (foo$) matches them at the end.
	Postfix
	// Exact (^foo$) matches the whole haystack.
	Exact
)

// Atom is nucleo's Atom: one word of a pattern.
type Atom struct {
	// Negative atoms exclude what they match and add nothing to scores.
	Negative   bool
	Kind       AtomKind
	needle     Str
	ignoreCase bool
	normalize  bool
}

func newAtom(needle string, caseMatching CaseMatching, normalization Normalization, kind AtomKind, escapeWhitespace, appendDollar bool) Atom {
	normalize := normalization == NormalizeSmart
	var ignoreCase bool
	var str Str
	if isASCII(needle) {
		if escapeWhitespace {
			needle = strings.ReplaceAll(needle, "\\ ", " ")
		}
		switch caseMatching {
		case CaseIgnore:
			ignoreCase = true
			needle = strings.ToLower(needle)
		case CaseSmart:
			ignoreCase = strings.ToLower(needle) == needle
		}
		if appendDollar {
			needle += "$"
		}
		var buf []rune
		str = asciiStr(needle, &buf)
	} else {
		ignoreCase = caseMatching == CaseIgnore || caseMatching == CaseSmart
		chars := []rune{}
		sawBackslash := false
		for _, c := range graphemes(needle, nil) {
			if escapeWhitespace {
				if sawBackslash {
					if c == ' ' {
						chars = append(chars, ' ')
						sawBackslash = false
						continue
					}
					chars = append(chars, '\\')
				}
				sawBackslash = c == '\\'
			}
			switch caseMatching {
			case CaseIgnore:
				c = ToLowerCase(c)
			case CaseSmart:
				ignoreCase = ignoreCase && !isUpperCase(c)
			}
			if normalization == NormalizeSmart {
				normalize = normalize && Normalize(c) == c
			}
			chars = append(chars, c)
		}
		if appendDollar {
			chars = append(chars, '$')
		}
		str = Str{chars: chars}
	}
	return Atom{Kind: kind, needle: str, ignoreCase: ignoreCase, normalize: normalize}
}

// ParseAtom is Atom::parse: a word with fzf's syntax ('substring, ^prefix,
// postfix$, !negation; a backslash escapes them).
func ParseAtom(raw string, caseMatching CaseMatching, normalization Normalization) Atom {
	atom := raw
	invert := false
	switch {
	case strings.HasPrefix(atom, "!"):
		atom = atom[1:]
		invert = true
	case strings.HasPrefix(atom, "\\!"):
		atom = atom[1:]
	}
	kind := Fuzzy
	switch {
	case strings.HasPrefix(atom, "^"):
		atom = atom[1:]
		kind = Prefix
	case strings.HasPrefix(atom, "'"):
		atom = atom[1:]
		kind = Substring
	case strings.HasPrefix(atom, "\\^"), strings.HasPrefix(atom, "\\'"):
		atom = atom[1:]
	}
	appendDollar := false
	switch {
	case strings.HasSuffix(atom, "\\$"):
		appendDollar = true
		atom = atom[:len(atom)-2]
	case strings.HasSuffix(atom, "$"):
		if kind == Fuzzy {
			kind = Postfix
		} else {
			kind = Exact
		}
		atom = atom[:len(atom)-1]
	}
	if invert && kind == Fuzzy {
		kind = Substring
	}
	a := newAtom(atom, caseMatching, normalization, kind, true, appendDollar)
	a.Negative = invert
	return a
}

// NeedleText is the needle the matcher is given; match positions of the
// needle index it.
func (a *Atom) NeedleText() Str { return a.needle }

func (a *Atom) match(haystack Str, m *Matcher, indices *[]uint32) (uint16, bool) {
	m.config.ignoreCase = a.ignoreCase
	m.config.normalize = a.normalize
	switch a.Kind {
	case Exact:
		return m.exactMatch(haystack, a.needle, indices)
	case Substring:
		return m.substringMatch(haystack, a.needle, indices)
	case Prefix:
		return m.prefixMatch(haystack, a.needle, indices)
	case Postfix:
		return m.postfixMatch(haystack, a.needle, indices)
	}
	return m.fuzzyMatch(haystack, a.needle, indices)
}

// Score is Atom::score: the atom's score in haystack, ok false when it does
// not match (a negative atom: when it does).
func (a *Atom) Score(haystack Str, m *Matcher) (uint16, bool) {
	score, ok := a.match(haystack, m, nil)
	if a.Negative {
		return 0, !ok
	}
	return score, ok
}

// Indices is Atom::indices: Score, appending the positions of the matched
// characters to indices (none for a negative atom).
func (a *Atom) Indices(haystack Str, m *Matcher, indices *[]uint32) (uint16, bool) {
	if a.Negative {
		_, ok := a.match(haystack, m, nil)
		return 0, !ok
	}
	if indices == nil {
		indices = new([]uint32)
	}
	return a.match(haystack, m, indices)
}

// Pattern is nucleo's Pattern: its atoms, all of which must match.
type Pattern struct {
	Atoms []Atom
}

// patternAtoms is pattern_atoms: the words of pattern, split at spaces not
// escaped by a backslash.
func patternAtoms(pattern string) []string {
	var words []string
	sawBackslash := false
	start := 0
	for i, c := range pattern {
		if c == ' ' && !sawBackslash {
			words = append(words, pattern[start:i])
			start = i + 1
			continue
		}
		sawBackslash = c == '\\'
	}
	return append(words, pattern[start:])
}

// ParsePattern is Pattern::parse: each word an atom with fzf's syntax; empty
// atoms are dropped.
func ParsePattern(pattern string, caseMatching CaseMatching, normalization Normalization) *Pattern {
	p := &Pattern{}
	for _, word := range patternAtoms(pattern) {
		if atom := ParseAtom(word, caseMatching, normalization); atom.needle.Len() > 0 {
			p.Atoms = append(p.Atoms, atom)
		}
	}
	return p
}

// Score is Pattern::score: the sum of its atoms' scores, ok false when one
// does not match.
func (p *Pattern) Score(haystack Str, m *Matcher) (uint32, bool) {
	var score uint32
	for i := range p.Atoms {
		s, ok := p.Atoms[i].Score(haystack, m)
		if !ok {
			return 0, false
		}
		score += uint32(s)
	}
	return score, true
}

// Indices is Pattern::indices: Score, appending each atom's matched positions
// to indices in turn (not sorted, not deduplicated).
func (p *Pattern) Indices(haystack Str, m *Matcher, indices *[]uint32) (uint32, bool) {
	var score uint32
	for i := range p.Atoms {
		s, ok := p.Atoms[i].Indices(haystack, m, indices)
		if !ok {
			return 0, false
		}
		score += uint32(s)
	}
	return score, true
}
