package plugintest_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const self = "github.com/birdtable/gragas-plugin-sdk/plugintest"

// importers reads the import lines of every Go file under root that is not a test, whatever system it is built for. It
// gives the folders it read, and the files that import this package.
func importers(t *testing.T, root string) (folders, files []string) {
	t.Helper()
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			// The pattern ./... leaves out the folders of these names.
			if name := d.Name(); rel != "." && (name == "testdata" || name[0] == '.' || name[0] == '_') {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		if dir := path.Dir(rel); !slices.Contains(folders, dir) {
			folders = append(folders, dir)
		}
		for _, i := range f.Imports {
			name, err := strconv.Unquote(i.Path.Value)
			if err != nil {
				return err
			}
			if name == self {
				files = append(files, rel)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return folders, files
}

// TestNoPackageOfTheSDKImportsThisOne: no package of this module imports plugintest outside its tests, so none that a
// plugin's main imports does.
// Risk: every plugin's module links testing, and what testing links.
func TestNoPackageOfTheSDKImportsThisOne(t *testing.T) {
	t.Parallel()
	folders, files := importers(t, "..")
	for _, want := range []string{"plugin", "declarative", "sample/cmd/tidy"} {
		if !slices.Contains(folders, want) {
			t.Errorf("the package %s was not read; read: %v", want, folders)
		}
	}
	if len(files) != 0 {
		t.Errorf("%v import plugintest, and only a test may", files)
	}
}

// TestAnImportOfThisPackageIsFound: a file built for wasip1 alone that imports plugintest is named, and a test that
// does is not.
// Risk: the test above is green because it finds no import anywhere.
func TestAnImportOfThisPackageIsFound(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	text := "package a\n\nimport _ \"" + self + "\"\n"
	write(t, "//go:build wasip1\n\n"+text, root, "a", "a.go")
	write(t, text, root, "a", "a_test.go")
	if _, files := importers(t, root); !slices.Equal(files, []string{"a/a.go"}) {
		t.Errorf("found %v, want a/a.go alone", files)
	}
}
