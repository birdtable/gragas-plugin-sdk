package declarative_test

import (
	"reflect"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// TestABuildOfMoreThanOneRootPackageOrOfDecisionsIsRefused: a declarative plugin writes one file for the whole
// project, so a second package, a package in a folder, the project's own file and a decision about a rule are each
// refused at their pointer. Planted failure: a check dropped, so the file is built as if the request had not said it.
func TestABuildOfMoreThanOneRootPackageOrOfDecisionsIsRefused(t *testing.T) {
	t.Parallel()
	p := newPlugin(t, "testdata/bridge/plain.yaml")
	for name, c := range map[string]struct {
		edit func(*wire.BuildRequest)
		at   string
	}{
		"no package":      {func(r *wire.BuildRequest) { r.Packages = nil }, "/packages"},
		"a folder":        {func(r *wire.BuildRequest) { r.Packages[0].Folder = "web" }, "/packages"},
		"an own file":     {func(r *wire.BuildRequest) { r.Own = []wire.File{{Path: "o"}} }, "/own/0"},
		"a rule left out": {func(r *wire.BuildRequest) { r.LeftOut = []wire.RuleLeftOut{{Rule: "r"}} }, "/left_out/0"},
		"a level":         {func(r *wire.BuildRequest) { r.Level = []wire.RuleLevel{{Rule: "r"}} }, "/level/0"},
		"a change":        {func(r *wire.BuildRequest) { r.Changed = []wire.RuleChange{{Rule: "r"}} }, "/changed/0"},
		"a shown change":  {func(r *wire.BuildRequest) { r.Shown = []wire.RuleChange{{Rule: "r"}} }, "/shown/0"},
		"stands at":       {func(r *wire.BuildRequest) { r.StandsAt = "x" }, "/stands_at"},
	} {
		req := wire.BuildRequest{ToolVersion: "2.3.0", Mark: "m", Packages: []wire.BuildPackage{{}}}
		c.edit(&req)
		_, err := p.Build(req)
		if e, ok := err.(*wire.Error); !ok || e.Code != wire.CodeRefused || e.Path != c.at {
			t.Errorf("%s: %v, want refused at %s", name, err, c.at)
		}
	}
}

// TestAnEntryHeldToSomeFilesIsNotWrittenAndSaysSo: an entry with files or exempt paths cannot stand in the one file,
// so it is in not_done and the other entries are written. Planted failure: the scoped entry written for every file.
func TestAnEntryHeldToSomeFilesIsNotWrittenAndSaysSo(t *testing.T) {
	t.Parallel()
	entry := func(key string, files, exempt []string) wire.BuildEntry {
		return wire.BuildEntry{PresetEntry: presetEntry(key, "source", "error", "go."+key+".1"), Files: files, Exempt: exempt}
	}
	got, err := newPlugin(t, "testdata/bridge/plain.yaml").Build(wire.BuildRequest{ToolVersion: "2.3.0", Mark: "m",
		Packages: []wire.BuildPackage{{Entries: []wire.BuildEntry{entry("a", nil, nil), entry("b", []string{"x/**"}, nil), entry("c", nil, []string{"y"})}}}})
	if err != nil || len(got.Files) != 1 {
		t.Fatalf("files %+v, err %v", got.Files, err)
	}
	var rules []string
	for _, n := range got.NotDone {
		rules = append(rules, n.Rule+" "+n.What)
	}
	if want := []string{"go.b.1 not written", "go.c.1 not written"}; !reflect.DeepEqual(rules, want) {
		t.Errorf("not done = %q, want %q", rules, want)
	}
	if text := got.Files[0].Text; text != "# m\nversion: \"2\"\nruleDirs:\n  - rules\nrules:\n  - a\n" {
		t.Errorf("file = %q, want the entry a alone", text)
	}
}
