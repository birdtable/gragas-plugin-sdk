package declarative_test

import (
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/declarative"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

func plainWith(t *testing.T, olds ...string) []byte {
	t.Helper()
	doc := string(read(t, "testdata/bridge/plain.yaml"))
	for i := 0; i < len(olds); i += 2 {
		if !strings.Contains(doc, olds[i]) {
			t.Fatalf("plain.yaml holds no %q", olds[i])
		}
		doc = strings.Replace(doc, olds[i], olds[i+1], 1)
	}
	return []byte(doc)
}

// TestAPlacementThatWouldBeWrittenOverTheRestIsRefused: a severity table at or above each, and an each through a
// fixed line, are refused. Risk: one side is lost and both are reported as written.
func TestAPlacementThatWouldBeWrittenOverTheRestIsRefused(t *testing.T) {
	t.Parallel()
	if _, err := declarative.New(plainWith(t)); err != nil {
		t.Fatal(err)
	}
	if _, err := declarative.New(plainWith(t, "each: /rules\n    key", "each: /ruleDirs\n    key")); err != nil {
		t.Errorf("a list that adds to a fixed line's items: %v", err)
	}
	for name, c := range map[string]struct {
		olds []string
		says string
	}{
		"the table at each":           {[]string{"severity_table: /severity", "severity_table: /rules"}, "over placement.each"},
		"the table above each":        {[]string{"each: /rules\n    key", "each: /severity/rules\n    key"}, "over placement.each"},
		"the table over a fixed line": {[]string{"severity_table: /severity", "severity_table: /version"}, `over the fixed line "version"`},
		"each through a fixed line":   {[]string{"each: /rules\n    key", "each: /version\n    key"}, `over the fixed line "version"`},
		"the table below a list":      {[]string{"severity_table: /severity", "severity_table: /rules/severity"}, "over placement.each"},
		"a list of digits at the top": {[]string{"severity_table: /severity", "severity_table: /0"}, "a step of digits"},
		"each of digits at the top":   {[]string{"each: /rules\n    key", "each: /0\n    key"}, "a step of digits"},
		"a list where each has names": {[]string{"each: /rules\n    key", "each: /a/rules\n    key", "severity_table: /severity", "severity_table: /a/0"}, "a list and as an object"},
		"names where each has a list": {[]string{"each: /rules\n    key", "each: /a/0\n    key", "severity_table: /severity", "severity_table: /a/severity"}, "a list and as an object"},
	} {
		_, err := declarative.New(plainWith(t, c.olds...))
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want %q", name, err, c.says)
		}
	}
	const list = "shape: list\n    each: /rules\n    key: /name\n    severity_table: /severity\n"
	below := plainWith(t, list, "shape: object\n    each: /rules\n    severity_table: /rules/0\n")
	if _, err := declarative.New(below); err == nil || !strings.Contains(err.Error(), "a list and as an object") {
		t.Errorf("digits below an object each: %v", err)
	}
}

// TestAnEntryWhoseKeyIsAFixedLinesIsNotWritten: with the entries at the top of the file, such an entry is named in
// not_done and the fixed line stands.
func TestAnEntryWhoseKeyIsAFixedLinesIsNotWritten(t *testing.T) {
	t.Parallel()
	p, err := declarative.New(plainWith(t,
		"shape: list\n    each: /rules\n    key: /name\n    severity_table: /severity\n    severity_item:\n      shape: list\n      key: /linters\n      key_form: list\n      level: /level\n",
		"shape: object\n    each: \"\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.Build(rootBuild(presetRequest{ToolVersion: "2.3.0", Mark: "m", Entries: []wire.PresetEntry{presetEntry("version", "source", "error", "go.a.1")}}))
	if err != nil || len(got.NotDone) != 1 || !strings.Contains(got.NotDone[0].Why, "a fixed line") {
		t.Fatalf("not done %+v, err %v", got.NotDone, err)
	}
	if text := got.Files[0].Text; !strings.Contains(text, `version: "2"`) {
		t.Errorf("the fixed line is gone:\n%s", text)
	}
}

// TestAnOptionsAtThatMakesAValueAListAndAnObjectIsRefused: options_at writes each step before {key} as an object,
// so a placement that writes one of them as a list is refused. Risk: one side is lost and both are reported as written.
func TestAnOptionsAtThatMakesAValueAListAndAnObjectIsRefused(t *testing.T) {
	t.Parallel()
	const at = "    options_at: /a/b/{key}\n    key: /name\n"
	for name, olds := range map[string][]string{
		"beside each":  {"each: /rules\n    key: /name\n", "each: /a/0\n" + at},
		"beside table": {"each: /rules\n    key: /name\n", "each: /rules\n" + at, "severity_table: /severity", "severity_table: /a/0"},
	} {
		if _, err := declarative.New(plainWith(t, olds...)); err == nil || !strings.Contains(err.Error(), "options_at") || !strings.Contains(err.Error(), "a list and as an object") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
