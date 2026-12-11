package nucleo

import (
	"sort"
	"unicode"
)

// charClass is nucleo's CharClass; the order matters (bonusFor compares).
type charClass uint8

const (
	classWhitespace charClass = iota
	classNonWord
	classDelimiter
	classLower
	classUpper
	classLetter
	classNumber
)

// asciiClass is AsciiChar::char_class: c is a byte of an ASCII string, which
// may hold bytes above 0x7F (Str's ASCII form of a text whose graphemes all
// start with ASCII); those are non-word characters.
func (c *Config) asciiClass(b byte) charClass {
	switch {
	case b >= 'a' && b <= 'z':
		return classLower
	case b >= 'A' && b <= 'Z':
		return classUpper
	case b >= '0' && b <= '9':
		return classNumber
	case isASCIIWhitespace(b):
		return classWhitespace
	case c.isDelimiter(b):
		return classDelimiter
	}
	return classNonWord
}

func (c *Config) isDelimiter(b byte) bool {
	for _, d := range []byte(c.delimiterChars) {
		if d == b {
			return true
		}
	}
	return false
}

// isASCIIWhitespace is u8::is_ascii_whitespace: no vertical tab.
func isASCIIWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\f' || b == '\r'
}

// charClassNonASCII is nucleo's char_class_non_ascii with Rust's char
// properties.
func charClassNonASCII(r rune) charClass {
	switch {
	case isLowercase(r):
		return classLower
	case isUpperCase(r):
		return classUpper
	case unicode.IsNumber(r):
		return classNumber
	case isAlphabetic(r):
		return classLetter
	case isWhitespace(r):
		return classWhitespace
	}
	return classNonWord
}

// isLowercase is Rust's char::is_lowercase: the Lowercase property.
func isLowercase(r rune) bool {
	return unicode.IsLower(r) || unicode.Is(unicode.Other_Lowercase, r)
}

// isAlphabetic is Rust's char::is_alphabetic: the Alphabetic property.
func isAlphabetic(r rune) bool {
	return unicode.IsLetter(r) || unicode.Is(unicode.Nl, r) || unicode.Is(unicode.Other_Alphabetic, r)
}

// isWhitespace is Rust's char::is_whitespace: the White_Space property.
func isWhitespace(r rune) bool { return unicode.Is(unicode.White_Space, r) }

// class is Char::char_class of a haystack or needle character; ascii says
// which of nucleo's two character types holds it.
func (c *Config) class(ascii bool, r rune) charClass {
	if ascii || r < 0x80 {
		return c.asciiClass(byte(r))
	}
	return charClassNonASCII(r)
}

// classAndNormalize is Char::char_class_and_normalize.
func (c *Config) classAndNormalize(ascii bool, r rune) (rune, charClass) {
	if ascii || r < 0x80 {
		class := c.asciiClass(byte(r))
		if c.ignoreCase && class == classUpper {
			r += 32
		}
		return r, class
	}
	class := charClassNonASCII(r)
	caseFold := class == classUpper
	if c.normalize {
		r = Normalize(r)
		caseFold = true
	}
	if caseFold && c.ignoreCase {
		r = ToLowerCase(r)
	}
	return r, class
}

// normalizeChar is Char::normalize.
func (c *Config) normalizeChar(ascii bool, r rune) rune {
	if ascii {
		if c.ignoreCase && r >= 'A' && r <= 'Z' {
			r += 32
		}
		return r
	}
	if c.normalize {
		r = Normalize(r)
	}
	if c.ignoreCase {
		r = ToLowerCase(r)
	}
	return r
}

// ToLowerCase is nucleo's to_lower_case: simple Unicode case folding.
func ToLowerCase(r rune) rune {
	if i, ok := foldIndex(r); ok {
		return caseFoldingSimple[i][1]
	}
	return r
}

// isUpperCase is nucleo's is_upper_case: whether r folds to another
// character.
func isUpperCase(r rune) bool {
	_, ok := foldIndex(r)
	return ok
}

func foldIndex(r rune) (int, bool) {
	i := sort.Search(len(caseFoldingSimple), func(i int) bool { return caseFoldingSimple[i][0] >= r })
	return i, i < len(caseFoldingSimple) && caseFoldingSimple[i][0] == r
}

// normalizeTable is a dense table over one of normalize.rs's sparse lists,
// built as its generate_table builds it: every table's values are read from
// DATA1 at the position of the match in its own list (a slip upstream that
// decides what DATA2's and DATA3's characters normalize to).
type normalizeTable struct {
	start, end rune
	table      []rune
}

func newNormalizeTable(sparse [][2]rune) normalizeTable {
	start, end := sparse[0][0], sparse[len(sparse)-1][0]+1
	table := make([]rune, end-start)
	j := 0
	for i := range table {
		key := start + rune(i)
		if sparse[j][0] == key {
			table[i] = normalize1[j][1]
			j++
		} else {
			table[i] = key
		}
	}
	return normalizeTable{start, end, table}
}

var normalizeTables = [3]normalizeTable{
	newNormalizeTable(normalize1[:]),
	newNormalizeTable(normalize2[:]),
	newNormalizeTable(normalize3[:]),
}

// Normalize is nucleo's normalize: a Latin letter that is a variant of an
// ASCII letter becomes that letter.
func Normalize(r rune) rune {
	t1, t2, t3 := &normalizeTables[0], &normalizeTables[1], &normalizeTables[2]
	switch {
	case r < t1.start || r >= t3.end:
		return r
	case r < t1.end:
		return t1.table[r-t1.start]
	case r < t2.start:
		return r
	case r < t2.end:
		return t2.table[r-t2.start]
	case r < t3.start:
		return r
	}
	return t3.table[r-t3.start]
}
