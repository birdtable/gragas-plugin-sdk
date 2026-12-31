package declarative_test

import (
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// TestASettingsEntryNamesEveryRuleThatHoldsIt: the comment of a line of the list names every rule of every entry of
// its key, sorted, each once. Planted failure: a reader of the config sees one of the rules that want a linter.
func TestASettingsEntryNamesEveryRuleThatHoldsIt(t *testing.T) {
	t.Parallel()
	p := newPlugin(t, "testdata/clean.yaml")
	held := func(key string, rules ...string) wire.PresetEntry {
		e := presetEntry(key, "source", "error", rules[0])
		e.Rules = rules
		return e
	}
	got, err := p.Build(rootBuild(presetRequest{ToolVersion: "2.3.0", Mark: "m",
		Entries: []wire.PresetEntry{held("no-eval", "go.c.1", "go.a.1"), held("no-eval", "go.b.1", "go.a.1"), held("yoda", "go.d.1")},
		Inputs:  []wire.File{{Path: "settings.yml", Data: wire.Bytes{Data: []byte("enable:\n  # lint:begin\n  # lint:end\n")}}}}))
	if err != nil || len(got.Files) != 1 {
		t.Fatalf("files %+v, err %v", got.Files, err)
	}
	if want := "  - no-eval # go.a.1, go.b.1, go.c.1\n  - yoda # go.d.1\n"; !strings.Contains(got.Files[0].Text, want) {
		t.Errorf("file = %q, want the lines %q", got.Files[0].Text, want)
	}
}

// TestAnEntryThatNamesNoRuleIsRefused: an entry with no rule, the list absent or empty, is refused at its rules, and
// nothing is built. Planted failure: the build panics, or writes an entry that no rule asks for.
func TestAnEntryThatNamesNoRuleIsRefused(t *testing.T) {
	t.Parallel()
	p := newPlugin(t, "testdata/bridge/plain.yaml")
	for name, rules := range map[string][]string{"absent": nil, "empty": {}} {
		none := presetEntry("b", "source", "error", "go.b.1")
		none.Rules = rules
		got, err := p.Build(rootBuild(presetRequest{ToolVersion: "2.3.0", Mark: "m",
			Entries: []wire.PresetEntry{presetEntry("a", "source", "error", "go.a.1"), none}}))
		if e, ok := err.(*wire.Error); !ok || e.Code != wire.CodeRefused || e.Path != "/packages/0/entries/1/rules" {
			t.Errorf("%s: %v, want refused at /packages/0/entries/1/rules", name, err)
		}
		if len(got.Files) != 0 || len(got.NotDone) != 0 {
			t.Errorf("%s: built %+v", name, got)
		}
	}
}
