package plugin

import "testing"

// TestAPathIsRefusedAsTheEngineRefusesIt: an author learns of a bad path from the SDK's own tests.
func TestAPathIsRefusedAsTheEngineRefusesIt(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"", "/a", "..", "a/../b", `a\b`, "a\nb", "a\x00b", "a\x7fb", ".", "./a", "a/./b", "a//b", "a/", "C:/x", "c:x"} {
		if pathFault(path) == "" {
			t.Errorf("%q passes", path)
		}
	}
	for _, path := range []string{"a", "a/b.yml", ".github/x.yml", "a..b", "ab:c", "1:x", "ü/x"} {
		if why := pathFault(path); why != "" {
			t.Errorf("%q: %s", path, why)
		}
	}
}
