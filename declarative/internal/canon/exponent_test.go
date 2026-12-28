package canon

import (
	"strings"
	"testing"
)

// TestAnExponentIsBounded: up to five digits are read, leading zeros and a zero
// number are outside the bound, and six digits are refused.
func TestAnExponentIsBounded(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		lit  string
		past int
	}{
		"five digits":   {"1e-99999", 0},
		"leading zeros": {"1e+0000001", 0},
		"a zero number": {"0.0e100000", 0},
		"six up":        {"1e100000", 1},
		"six down":      {"1e-100000", -1},
		"801 digits":    {"1" + strings.Repeat("0", 800) + "e-800", 1},
		"800 digits":    {"1" + strings.Repeat("0", 799) + "e-799", 0},
	} {
		if got := ExponentOut(c.lit); got != c.past {
			t.Errorf("%s: %d, want %d", name, got, c.past)
		}
	}
}

// TestTextThatIsNotUTF8KeepsOneOrder: three strings, two of them not UTF-8,
// compare in one order.
func TestTextThatIsNotUTF8KeepsOneOrder(t *testing.T) {
	t.Parallel()
	for _, p := range [][2]string{{"\xef\xc3\xa9", "\xef\x80"}, {"\xef\x80", "\ufffd"}, {"\xef\xc3\xa9", "\ufffd"}} {
		if Compare(p[0], p[1]) != -1 || Compare(p[1], p[0]) != 1 {
			t.Errorf("%q and %q are out of order", p[0], p[1])
		}
	}
}
