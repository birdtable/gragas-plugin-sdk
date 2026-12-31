package plugin_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// TestRefuseUnsafePathsRefusesEachKind: each kind of path that would land outside the scratch folder is refused,
// at the pointer of its own config, with the message that quotes it.
// Risk: a project's config names a file the plan writes outside its scratch folder.
func TestRefuseUnsafePathsRefusesEachKind(t *testing.T) {
	t.Parallel()
	for name, p := range map[string]string{
		"empty":           "",
		"absolute":        "/etc/a.json",
		"backslash":       `a\b.json`,
		"NUL":             "a\x00.json",
		"empty segment":   "a//b.json",
		"trailing slash":  "a/",
		"dot segment":     "./a.json",
		"dot-dot segment": "a/../../b.json",
		"dot-dot alone":   "..",
		"not UTF-8":       "a\xff.json",
		"dot alone":       ".",
	} {
		err := plugin.RefuseUnsafePaths([]wire.Config{{Path: "ok.json"}, {Path: p}})
		want := fmt.Sprintf("the config path %q is not a plain relative path inside the project", p)
		var we *wire.Error
		if !errors.As(err, &we) || we.Code != wire.CodeRefused || we.Path != "/config/1/path" || we.Message != want {
			t.Errorf("%s (%q) = %v, want refused at /config/1/path with %q", name, p, err, want)
		}
	}
}

// TestRefuseUnsafePathsPassesPlainPaths: plain relative paths, dotted names among them, pass, and so does no config
// at all; of two bad paths the first is the one answered, and the pointer carries the index given.
// Risk: the check refuses a project's ordinary config, or names the wrong file.
func TestRefuseUnsafePathsPassesPlainPaths(t *testing.T) {
	t.Parallel()
	ok := []wire.Config{{Path: "a.json"}, {Path: "dir/.eslintrc.json"}, {Path: "a/b/c..d.json"}}
	if err := plugin.RefuseUnsafePaths(ok); err != nil {
		t.Errorf("plain paths = %v", err)
	}
	if err := plugin.RefuseUnsafePaths(nil); err != nil {
		t.Errorf("no config = %v", err)
	}
	var we *wire.Error
	err := plugin.RefuseUnsafePaths([]wire.Config{{Path: "a.json"}, {Path: "/x"}, {Path: "../y"}})
	if !errors.As(err, &we) || we.Path != "/config/1/path" {
		t.Errorf("two bad paths = %v, want the first, at /config/1/path", err)
	}
	if err := plugin.RefuseUnsafePath(4, "a/./b"); !errors.As(err, &we) || we.Path != "/config/4/path" {
		t.Errorf("RefuseUnsafePath(4) = %v, want the pointer /config/4/path", err)
	}
}
