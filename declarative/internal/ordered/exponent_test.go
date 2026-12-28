package ordered_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/declarative/internal/ordered"
)

// TestAnExponentOfSixDigitsIsRefused: a number past the bound on an exponent is
// refused by each reading of a YAML document.
func TestAnExponentOfSixDigitsIsRefused(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		read func([]byte) (any, error)
		doc  string
	}{
		"up":              {ordered.ParseYAML, "a: 1.0e+100000\n"},
		"down":            {ordered.ParseStrict, "a: 1.0e-100000\n"},
		"by 1.2":          {ordered.ParseStrict12, "a: 1e100000\n"},
		"for emitting":    {func(b []byte) (any, error) { v, _, err := ordered.ParseStrictScalars(b); return v, err }, "a: 1.0e+100000\n"},
		"801 digits, 1.1": {ordered.ParseStrict, "a: 1" + strings.Repeat("0", 800) + ".0e-800\n"},
		"801 digits, 1.2": {ordered.ParseStrict12, "a: 1" + strings.Repeat("0", 800) + "e-800\n"},
	} {
		if _, err := c.read([]byte(c.doc)); !errors.Is(err, ordered.ErrSyntax) {
			t.Errorf("%s: %v, want a syntax error", name, err)
		}
	}
}
