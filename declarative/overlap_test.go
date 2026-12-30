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
	} {
		_, err := declarative.New(plainWith(t, c.olds...))
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want %q", name, err, c.says)
		}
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
