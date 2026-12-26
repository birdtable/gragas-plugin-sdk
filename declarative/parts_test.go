package declarative_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/declarative"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// TestEveryPartOfAnEntryIsInTheFileOrInNotDone: for each shape of preset, each part an entry states (value, options,
// severity, trial) is in the written file or stands in not_done under its rule.
// Risk: the project reads a rule as applied in full while the writer dropped a part of it.
func TestEveryPartOfAnEntryIsInTheFileOrInNotDone(t *testing.T) {
	t.Parallel()
	plain := string(read(t, "testdata/bridge/plain.yaml"))
	head, rest, _ := strings.Cut(plain, "  placement:\n")
	_, tail, _ := strings.Cut(rest, "  wiring:\n")
	for name, c := range map[string]struct {
		placement string
	}{
		"a list with no table":       {placement: "    shape: list\n    each: /rules\n    key: /name\n"},
		"an object with no pointers": {placement: "    shape: object\n    each: /rules\n"},
		"an object with a value":     {placement: "    shape: object\n    each: /rules\n    value: /v\n"},
		"an object with a severity":  {placement: "    shape: object\n    each: /rules\n    severity: /s\n"},
		"an object with every place": {placement: "    shape: object\n    each: /rules\n    value: /v\n    options: /o\n    severity: /s\n"},
	} {
		doc := head + "  placement:\n" + c.placement + "  wiring:\n" + tail
		p, err := declarative.New([]byte(doc))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for _, trial := range []bool{false, true} {
			e := presetEntry("a", "source", "warning", "go.a.1")
			e.Value, e.Options, e.Trial = json.RawMessage(`"V7"`), json.RawMessage(`{"o":"O8"}`), trial
			if trial {
				e.Severity = "error"
			}
			got, err := p.Build(rootBuild(presetRequest{ToolVersion: "2.3.0", Mark: "m", Entries: []wire.PresetEntry{e}}))
			if err != nil {
				t.Errorf("%s: %v", name, err)
				continue
			}
			var what []string
			for _, n := range got.NotDone {
				if n.Rule == "go.a.1" {
					what = append(what, n.What)
				}
			}
			level := "the severity"
			if trial {
				level = "the warning level"
			}
			text := got.Files[0].Text
			for part, inFile := range map[string]bool{
				"the value": strings.Contains(text, "V7"), "the options": strings.Contains(text, "O8"), level: strings.Contains(text, "warn"),
			} {
				if inFile == slices.Contains(what, part) {
					t.Errorf("%s, trial %v: %s: in the file %v, not done %v\n%s", name, trial, part, inFile, what, text)
				}
			}
		}
	}
}

// TestATrialWithNoSeverityOnAToolWithNoWarningIsSaid: the entry states no level and fails as an error, which a trial
// is not to.
func TestATrialWithNoSeverityOnAToolWithNoWarningIsSaid(t *testing.T) {
	t.Parallel()
	doc := strings.Replace(string(read(t, "testdata/bridge/plain.yaml")), "  warning: warn\n", "", 1)
	p, err := declarative.New([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	e := presetEntry("a", "source", "", "go.a.1")
	e.Trial = true
	got, err := p.Build(rootBuild(presetRequest{ToolVersion: "2.3.0", Mark: "m", Entries: []wire.PresetEntry{e}}))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(got.NotDone, func(n wire.NotDone) bool { return n.Rule == "go.a.1" && n.What == "the warning level" }) {
		t.Errorf("not done = %+v, want the warning level of go.a.1", got.NotDone)
	}
}

// TestAStatedErrorIsSaidWhereTheDefaultIsWeaker: an entry with no level written reads as the adapter's default.
func TestAStatedErrorIsSaidWhereTheDefaultIsWeaker(t *testing.T) {
	t.Parallel()
	plain := string(read(t, "testdata/bridge/plain.yaml"))
	head, rest, _ := strings.Cut(plain, "  placement:\n")
	_, tail, _ := strings.Cut(rest, "  wiring:\n")
	doc := head + "  placement:\n    shape: object\n    each: /rules\n  wiring:\n" + tail
	doc = strings.Replace(doc, "  warning: warn\n", "  warning: warn\n  default: warn\n", 1)
	p, err := declarative.New([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	e := presetEntry("a", "source", "error", "go.a.1")
	got, err := p.Build(rootBuild(presetRequest{ToolVersion: "2.3.0", Mark: "m", Entries: []wire.PresetEntry{e}}))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(got.NotDone, func(n wire.NotDone) bool { return n.Rule == "go.a.1" && n.What == "the severity" }) {
		t.Errorf("not done = %+v, want the severity of go.a.1", got.NotDone)
	}
}

// TestATrialAtOneTargetOfAKeyIsSaid: two entries of one key that differ only in trial are not one entry.
func TestATrialAtOneTargetOfAKeyIsSaid(t *testing.T) {
	t.Parallel()
	// A preset with a place for a severity, so the first entry is written whole.
	plain := string(read(t, "testdata/bridge/plain.yaml"))
	before, rest, _ := strings.Cut(plain, "  placement:\n")
	_, after, _ := strings.Cut(rest, "  wiring:\n")
	p, err := declarative.New([]byte(before + "  placement:\n    shape: object\n    each: /rules\n    severity: /s\n  wiring:\n" + after))
	if err != nil {
		t.Fatal(err)
	}
	stands, tried := presetEntry("a", "source", "error", "go.a.1"), presetEntry("a", "config", "error", "go.a.2")
	tried.Trial = true
	got, err := p.Build(rootBuild(presetRequest{ToolVersion: "2.3.0", Mark: "m", Entries: []wire.PresetEntry{stands, tried}}))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(got.NotDone, func(n wire.NotDone) bool { return n.Rule == "go.a.2" }) {
		t.Errorf("not done = %+v, want go.a.2 named", got.NotDone)
	}
}
