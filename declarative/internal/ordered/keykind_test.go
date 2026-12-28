package ordered_test

import (
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/declarative/internal/ordered"
)

// TestAKeyThatIsAMappingOrAListIsNamedByItsKindAlone: the refusal goes over the wire, and what is inside the key is
// not for it.
func TestAKeyThatIsAMappingOrAListIsNamedByItsKindAlone(t *testing.T) {
	t.Parallel()
	for text, kind := range map[string]string{"? {inside: secret}\n: 1\n": "a mapping", "? [secret]\n: 1\n": "a list"} {
		_, err := ordered.ParseYAML([]byte(text))
		if err == nil || !strings.Contains(err.Error(), "a mapping key must be a string, got "+kind) || strings.Contains(err.Error(), "secret") {
			t.Errorf("%q: %v", text, err)
		}
	}
}
