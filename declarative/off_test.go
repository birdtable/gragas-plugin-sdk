package declarative_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/declarative"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// offPlugin is the ESLint adapter with "off" first among its off words, as the ESLint plugin names it: the word a
// preset writes for an entry that is switched off is the first.
func offPlugin(t *testing.T) *declarative.Plugin {
	t.Helper()
	b := bytes.Replace(read(t, "testdata/adapters/eslint/1.1.0.yaml"), []byte(`off_words: ["0"]`), []byte(`off_words: ["off", "0"]`), 1)
	if !bytes.Contains(b, []byte(`"off", "0"`)) {
		t.Fatal("the adapter's off_words line is not the one this test replaces")
	}
	p, err := declarative.New(b)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// offLine is the whole entry of key in the preset's text: the line that names it, and the lines after it up to the one
// that closes its array. The ESLint adapter writes an entry as an array (the severity first, then the options), which
// spans lines.
func offLine(t *testing.T, text, key string) string {
	t.Helper()
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if !strings.Contains(l, `"`+key+`"`) {
			continue
		}
		end := i
		if strings.HasSuffix(strings.TrimSpace(l), "[") {
			for end = i + 1; end < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[end]), "]"); end++ {
			}
		}
		if end >= len(lines) {
			end = len(lines) - 1
		}
		return strings.Join(lines[i:end+1], "\n")
	}
	t.Fatalf("no line of the preset names %s:\n%s", key, text)
	return ""
}

// TestAnOffEntryIsWrittenAsTheToolsOffWordAndASeverityEntryIsUnchanged: an entry with off and no severity is written
// with the first off word of the adapter, never with a level, and an entry with a severity is written as it was.
// Risk: a rule the rulebook leaves off is written on, at the strictest level, or a severity entry changes.
func TestAnOffEntryIsWrittenAsTheToolsOffWordAndASeverityEntryIsUnchanged(t *testing.T) {
	t.Parallel()
	resp, err := offPlugin(t).Preset(wire.PresetRequest{ToolVersion: "10.13.0", Mark: "gragas:preset", Inputs: []wire.File{}, Entries: []wire.PresetEntry{
		{Key: "no-console", Target: "source", Off: true, Rules: []string{"ts.a.1"}},
		{Key: "eqeqeq", Target: "source", Severity: "error", Rules: []string{"ts.b.1"}},
		{Key: "no-var", Target: "source", Severity: "warning", Rules: []string{"ts.c.1"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Files) != 1 {
		t.Fatalf("files = %+v, want one", resp.Files)
	}
	text := resp.Files[0].Text
	if l := offLine(t, text, "no-console"); !strings.Contains(l, `"off"`) || strings.Contains(l, "error") || strings.Contains(l, "warn") {
		t.Errorf("the off entry is %q, want the word \"off\" and no level", l)
	}
	if l := offLine(t, text, "eqeqeq"); !strings.Contains(l, `"error"`) {
		t.Errorf("the entry at error is %q, want \"error\"", l)
	}
	if l := offLine(t, text, "no-var"); !strings.Contains(l, `"warn"`) {
		t.Errorf("the entry at warning is %q, want \"warn\"", l)
	}
}

// TestAnOffTrialEntryIsOffAndNotAWarning: an entry of a trial rule that is off is written off, not at the tool's
// warning level.
func TestAnOffTrialEntryIsOffAndNotAWarning(t *testing.T) {
	t.Parallel()
	resp, err := offPlugin(t).Preset(wire.PresetRequest{ToolVersion: "10.13.0", Mark: "gragas:preset", Inputs: []wire.File{}, Entries: []wire.PresetEntry{
		{Key: "no-console", Target: "source", Off: true, Trial: true, Rules: []string{"ts.a.1"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if l := offLine(t, resp.Files[0].Text, "no-console"); !strings.Contains(l, `"off"`) || strings.Contains(l, "warn") {
		t.Errorf("the off trial entry is %q, want the word \"off\"", l)
	}
}

// TestAnEntryThatIsOffAndHasASeverityIsRefusedNamingTheKey: off and a severity together say two things, so the
// preset is refused at the severity, with the entry's key in the message.
func TestAnEntryThatIsOffAndHasASeverityIsRefusedNamingTheKey(t *testing.T) {
	t.Parallel()
	_, err := offPlugin(t).Preset(wire.PresetRequest{ToolVersion: "10.13.0", Mark: "gragas:preset", Inputs: []wire.File{}, Entries: []wire.PresetEntry{
		presetEntry("eqeqeq", "source", "error", "ts.b.1"),
		{Key: "no-console", Target: "source", Severity: "error", Off: true, Rules: []string{"ts.a.1"}},
	}})
	e, ok := err.(*wire.Error)
	if !ok || e.Code != wire.CodeRefused || e.Path != "/entries/1/severity" || !strings.Contains(e.Message, "no-console") {
		t.Errorf("err = %#v, want a refusal at /entries/1/severity naming no-console", err)
	}
}

// TestAnOffEntryOfAToolWithNoOffWordIsRefused: a tool with no word of its own for off cannot be sent an off entry,
// so the preset is refused naming the key, never written with the entry on.
func TestAnOffEntryOfAToolWithNoOffWordIsRefused(t *testing.T) {
	t.Parallel()
	_, err := newPlugin(t, "testdata/bridge/plain.yaml").Preset(wire.PresetRequest{ToolVersion: "2.3.0", Inputs: []wire.File{}, Entries: []wire.PresetEntry{
		{Key: "no-eval", Target: "source", Off: true, Rules: []string{"go.a.1"}},
	}})
	e, ok := err.(*wire.Error)
	if !ok || e.Code != wire.CodeRefused || e.Path != "/entries/0/off" || !strings.Contains(e.Message, "no-eval") {
		t.Errorf("err = %#v, want a refusal at /entries/0/off naming no-eval", err)
	}
}
