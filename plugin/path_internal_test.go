package plugin

import (
	"strings"
	"testing"
)

// TestAPathIsRefusedAsTheEngineRefusesIt: an author learns of a bad path from the SDK's own tests.
func TestAPathIsRefusedAsTheEngineRefusesIt(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"", "/a", "..", "a/../b", `a\b`, "a\nb", "a\x00b", "a\x7fb", ".", "./a", "a/./b", "a//b", "a/", "C:/x", "c:x",
		// What gragas's decoder refuses of a step, by the same function.
		"ab:c", "1:x", "a*b", "a.", "a ", "con", "x/NUL.txt", "GIT~1", ".git/x", ".GIT", "a\u200bb", "a\xff", strings.Repeat("a", 256)} {
		if pathFault(path) == "" {
			t.Errorf("%q passes", path)
		}
	}
	for _, path := range []string{"a", "a/b.yml", ".github/x.yml", "a..b", ".gitignore", "console.log", "ü/x"} {
		if why := pathFault(path); why != "" {
			t.Errorf("%q: %s", path, why)
		}
	}
}
