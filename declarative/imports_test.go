package declarative_test

import (
	"go/build"
	"strings"
	"testing"
)

// TestDeclarativeDoesNotLinkTheSchemaLibrary: no package of this module that declarative imports, itself among them,
// imports the JSON Schema library.
// Risk: a plugin pays the library's package initialisation, which compiles its metaschemas, on every call, inside the
// call's time limit, and uses none of it.
func TestDeclarativeDoesNotLinkTheSchemaLibrary(t *testing.T) {
	t.Parallel()
	const module = "github.com/birdtable/gragas-plugin-sdk/"
	seen := map[string]bool{}
	var walk func(dir string)
	walk = func(dir string) {
		if seen[dir] {
			return
		}
		seen[dir] = true
		pkg, err := build.ImportDir("../"+dir, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, imported := range pkg.Imports {
			if strings.HasPrefix(imported, "github.com/santhosh-tekuri/jsonschema") {
				t.Errorf("%s imports %s", dir, imported)
			}
			if rest, ours := strings.CutPrefix(imported, module); ours {
				walk(rest)
			}
		}
	}
	walk("declarative")
}
