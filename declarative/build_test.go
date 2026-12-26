package declarative_test

import (
	"encoding/json"
	"reflect"
	"strings"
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

// TestEveryRuleOfAnEntryThatIsNotWrittenIsInNotDone: an entry held by two rules that is not written stands in not_done
// once under each, whichever step leaves it out.
func TestEveryRuleOfAnEntryThatIsNotWrittenIsInNotDone(t *testing.T) {
	t.Parallel()
	two := func(key string, target wire.Target) wire.PresetEntry {
		e := presetEntry(key, target, "error", "go.a.1")
		e.Rules = []string{"go.a.1", "go.b.1"}
		return e
	}
	settings := []wire.File{{Path: "settings.yml", Data: wire.Bytes{Data: []byte("enable:\n  # lint:begin\n  # lint:end\n")}}}
	clash := two("k", "source")
	clash.Value = json.RawMessage(`2`)
	for name, c := range map[string]struct {
		adapter string
		inputs  []wire.File
		entries []wire.BuildEntry
	}{
		"held to some files":   {"testdata/bridge/plain.yaml", nil, []wire.BuildEntry{{PresetEntry: two("k", "source"), Files: []string{"x/**"}}}},
		"a target not covered": {"testdata/bridge/plain.yaml", nil, []wire.BuildEntry{{PresetEntry: two("k", "prose")}}},
		"a note of the writer": {"testdata/bridge/plain.yaml", nil, []wire.BuildEntry{{PresetEntry: presetEntry("k", "source", "error", "go.0.1")}, {PresetEntry: clash}}},
		"a note of the settings": {"testdata/clean.yaml", settings, []wire.BuildEntry{
			{PresetEntry: presetEntry("ok", "source", "error", "go.0.1")}, {PresetEntry: two("no linter!", "source")}}},
	} {
		got, err := newPlugin(t, c.adapter).Build(wire.BuildRequest{ToolVersion: "2.3.0", Mark: "m", Inputs: c.inputs,
			Packages: []wire.BuildPackage{{Entries: c.entries}}})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var rules []string
		for _, n := range got.NotDone {
			rules = append(rules, n.Rule)
		}
		if want := []string{"go.a.1", "go.b.1"}; !reflect.DeepEqual(rules, want) {
			t.Errorf("%s: not done = %+v, want one under each of %q", name, got.NotDone, want)
		}
	}
}

// TestAFileThatStandsElsewhereIsBuiltOnlyWhereItHoldsNoRelativePath: the plugin writes values and options as they are
// given, so below a stands_at it builds a file with no relative path, and refuses one that may hold one, by its rule.
// Planted failure: the path written as it was, so the tool reads it from another folder.
func TestAFileThatStandsElsewhereIsBuiltOnlyWhereItHoldsNoRelativePath(t *testing.T) {
	t.Parallel()
	p := newPlugin(t, "testdata/bridge/plain.yaml")
	request := func(standsAt, value string) wire.BuildRequest {
		e := presetEntry("a", "source", "error", "go.a.1")
		e.Value = json.RawMessage(value)
		req := rootBuild(presetRequest{ToolVersion: "2.3.0", Mark: "m", Entries: []wire.PresetEntry{e}})
		req.StandsAt = standsAt
		return req
	}
	for _, value := range []string{`1`, `"error"`, `"https://example.org/a"`, `"/abs/path"`} {
		if _, err := p.Build(request("web", value)); err != nil {
			t.Errorf("value %s: %v", value, err)
		}
	}
	for _, value := range []string{`"./a"`, `".."`, `["ok", "src/x"]`, `{"in": {"^src/": 1}}`} {
		_, err := p.Build(request("web", value))
		if e, ok := err.(*wire.Error); !ok || e.Code != wire.CodeRefused || e.Path != "/stands_at" || !strings.Contains(e.Message, "go.a.1") {
			t.Errorf("value %s: %v, want refused at /stands_at naming go.a.1", value, err)
		}
		if _, err := p.Build(request("", value)); err != nil {
			t.Errorf("value %s built in place: %v", value, err)
		}
	}
}
