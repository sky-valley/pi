package nucleo

import "testing"

func TestNonASCIIClassesAreRusts(t *testing.T) {
	// Unicode 16 made ʕ a letter that is not lower case and added the Garay
	// digits; Unicode 18 added lower case letters at U+1DF90 and cuneiform
	// numbers at U+12475. Rust 1.100.1 (Unicode 18) has them all, Go's tables
	// (15) none.
	for _, c := range []struct {
		r    rune
		want charClass
	}{{'ʕ', classLetter}, {0x10D40, classNumber}, {0x1DF90, classLower}, {0x12475, classNumber}, {'é', classLower}, {'É', classUpper}} {
		if got := charClassNonASCII(c.r); got != c.want {
			t.Errorf("charClassNonASCII(%U) = %v, want %v", c.r, got, c.want)
		}
	}
}
