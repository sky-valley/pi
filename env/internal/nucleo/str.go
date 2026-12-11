package nucleo

import "github.com/sky-valley/pi/env/internal/rustchar"

// Str is nucleo's Utf32Str: a text as the matcher sees it, either ASCII bytes
// or characters. Which of the two matters beyond the characters: an ASCII
// haystack never matches a needle held as characters, and a text whose
// graphemes all start with an ASCII character is held as its bytes even when
// a combining mark follows one of them.
type Str struct {
	ascii bool
	// chars are the characters; for an ASCII text, its bytes, each as a rune.
	chars []rune
}

// text is UTF-8 text, held either way.
type text interface{ ~string | ~[]byte }

// NewStr is Utf32Str::new: s as ASCII bytes if it is ASCII, else the first
// character of each of its graphemes, unless all of those are ASCII (then its
// bytes). buf is reused for the characters.
func NewStr[S text](s S, buf *[]rune) Str {
	if isASCII(s) {
		return asciiStr(s, buf)
	}
	*buf = graphemes(s, *buf)
	for _, r := range *buf {
		if r >= 0x80 {
			return Str{chars: *buf}
		}
	}
	return asciiStr(s, buf)
}

func asciiStr[S text](s S, buf *[]rune) Str {
	chars := (*buf)[:0]
	for i := 0; i < len(s); i++ {
		chars = append(chars, rune(s[i]))
	}
	*buf = chars
	return Str{ascii: true, chars: chars}
}

// Unicode is Utf32Str::Unicode: chars held as characters, ASCII or not.
func Unicode(chars []rune) Str { return Str{chars: chars} }

func isASCII[S text](s S) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// Len is the number of characters (bytes of an ASCII text).
func (s Str) Len() int { return len(s.chars) }

// IsASCII reports whether s is held as ASCII bytes.
func (s Str) IsASCII() bool { return s.ascii }

// Slice is Utf32Str::slice of characters [start, end).
func (s Str) Slice(start, end int) Str { return Str{ascii: s.ascii, chars: s.chars[start:end]} }

// Chars are the characters (bytes of an ASCII text, each as a rune).
func (s Str) Chars() []rune { return s.chars }

func (s Str) String() string {
	if s.ascii {
		b := make([]byte, len(s.chars))
		for i, r := range s.chars {
			b[i] = byte(r)
		}
		return string(b)
	}
	return string(s.chars)
}

// isWhitespaceIn is the whitespace test Utf32Str applies to its form.
func (s Str) isWhitespaceIn(r rune) bool {
	if s.ascii {
		return isASCIIWhitespace(byte(r))
	}
	return rustchar.IsWhitespace(r)
}

// leadingWhiteSpace is Utf32Str::leading_white_space: 0 also when all of s
// is whitespace.
func (s Str) leadingWhiteSpace() int {
	for i, r := range s.chars {
		if !s.isWhitespaceIn(r) {
			return i
		}
	}
	return 0
}

// trailingWhiteSpace is Utf32Str::trailing_white_space.
func (s Str) trailingWhiteSpace() int {
	for i := len(s.chars) - 1; i >= 0; i-- {
		if !s.isWhitespaceIn(s.chars[i]) {
			return len(s.chars) - 1 - i
		}
	}
	return 0
}
