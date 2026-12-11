package nucleo

import "testing"

func TestNonASCIIClassesAreRusts(t *testing.T) {
	// Unicode 16 made ʕ a letter that is not lower case and added the Garay
	// digits; Rust 1.96 (Unicode 17) has both, Go's tables (15) neither.
	for _, c := range []struct {
		r    rune
		want charClass
	}{{'ʕ', classLetter}, {0x10D40, classNumber}, {'é', classLower}, {'É', classUpper}} {
		if got := charClassNonASCII(c.r); got != c.want {
			t.Errorf("charClassNonASCII(%U) = %v, want %v", c.r, got, c.want)
		}
	}
}
