package declarative_test

import (
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/declarative"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// The documents shape: a tool that reads one file of YAML documents, one document per entry, as ast-grep reads a file given to
// `scan --rule`. The rows hold what the preset writes (one file, each entry a document, in the order of the keys), what its read gives
// back, and what the adapter reader and the document reader refuse.

// documentsEdit is ast-grep's adapter moved to one file of documents: the preset a documents placement with options_top, and the
// config read a file of documents.
var documentsEdit = []string{
	"      config: sgconfig.yml\n      dirs: /ruleDirs\n      ext: [.yml, .yaml]\n", "      config: rules.yml\n      documents: true\n",
	"  path: sgconfig.yml\n", "  path: rules.yml\n",
	"  lines:\n    - key: ruleDirs\n      items: [rules]\n", "",
	"    shape: files\n    dir: rules\n", "    shape: documents\n",
	placementEnd, "    severity: /severity\n    options_top: true\n  wiring:",
	entriesEnd, "      severity: /severity\n      options_top: true\nrun:",
}

func astGrepDocuments(t *testing.T) *declarative.Plugin {
	t.Helper()
	p, err := declarative.New(adapterText(t, documentsEdit...))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestADocumentsPresetWritesOneFileWithEachEntryAsADocument: two bindings are two documents of the one file, opened by ---, in the order
// of their keys whatever the order they were given in, each with its options at the top.
// Risk: a multi-document tool is given one file per rule, or documents in an order that changes with the book.
func TestADocumentsPresetWritesOneFileWithEachEntryAsADocument(t *testing.T) {
	t.Parallel()
	p := astGrepDocuments(t)
	eval := ruleEntry("no-eval", "js.a.1", `{"language":"javascript"}`)
	logs := ruleEntry("no-console", "js.a.2", `{"language":"javascript"}`)
	logs.Value = []byte(`{"pattern":"console.log($A)"}`)
	logs.Severity = "warning"
	const want = "# gragas:preset\n" +
		"---\nid: no-console\nrule:\n  pattern: \"console.log($A)\"\nlanguage: javascript\nseverity: warning\n" +
		"---\nid: no-eval\nrule:\n  pattern: \"eval($A)\"\nlanguage: javascript\nseverity: error\n"
	for _, order := range [][]wire.PresetEntry{{eval, logs}, {logs, eval}} {
		resp := presetOf(t, p, order...)
		got, ok := fileText(resp, "rules.yml")
		if !ok || got != want || len(resp.Files) != 1 {
			t.Errorf("files = %d, rules.yml =\n%s\nwant one file,\n%s", len(resp.Files), got, want)
		}
	}
}

// TestADocumentsOptionWhereThePlacementWritesIsNotWritten: as for files, an option named as the first step of the key pointer is where
// the entry's own id goes, so the binding is not written and the note names it.
// Risk: an option replaces a rule's id in one document of the file.
func TestADocumentsOptionWhereThePlacementWritesIsNotWritten(t *testing.T) {
	t.Parallel()
	resp := presetOf(t, astGrepDocuments(t), ruleEntry("no-eval", "js.a.1", `{"language":"javascript","id":"x"}`))
	want := `js.a.1: ast-grep source no-eval is not written: its option "id" is where placement.key writes`
	if len(resp.Notes) != 1 || resp.Notes[0] != want {
		t.Errorf("notes = %q, want %q", resp.Notes, want)
	}
}

// TestADocumentsReadAsksForTheFileAndReadsEachDocumentAsOneEntry: no config in the request is a read of the file, not final; with the
// file in have the plan is final with no step; each document is one entry (key, level, value, as a files read gives them).
// Risk: the rules of a multi-document file are read as the first one only, or the file is never asked for.
func TestADocumentsReadAsksForTheFileAndReadsEachDocumentAsOneEntry(t *testing.T) {
	t.Parallel()
	p := astGrepDocuments(t)
	got, err := configPlan(t, p, 0, nil)
	if want := `{"steps":[{"kind":"read","glob":"rules.yml"}],"final":false}`; err != nil || got != want {
		t.Errorf("round 0 plan = %s, %v, want %s", got, err, want)
	}
	file := readResult(0, 0, textFile("rules.yml", "# gragas:preset\n---\n"+ruleError+"---\n"+ruleNoSeverity+"--- # off\n"+ruleOff))
	got, err = configPlan(t, p, 1, nil, file)
	if want := `{"steps":[],"final":true}`; err != nil || got != want {
		t.Errorf("round 1 plan = %s, %v, want %s", got, err, want)
	}
	got, err = filesEntries(t, p, file)
	const want = `{"entries":[` +
		`{"key":"no-eval","on":true,"severity":"error","value":{"pattern":"eval($A)"},"options":{"language":"js"}},` +
		`{"key":"no-var","on":true,"severity":"info","value":{"pattern":"var $A"},"options":{"language":"js"}},` +
		`{"key":"quiet","on":false,"value":{"pattern":"x"},"options":{"language":"js"}}]}`
	if err != nil || got != want {
		t.Errorf("entries =\n%s, %v\nwant\n%s", got, err, want)
	}
	got, err = filesEntries(t, p)
	if err != nil || got != `{"entries":[]}` {
		t.Errorf("no file: entries = %s, %v, want none", got, err)
	}
}

// TestADocumentsReadRefusesWhatItCannotNameOrHold: a document that is not one mapping, one id in two documents, a --- with text after
// it and a ... end each answer unreadable.
// Risk: a rule is read wrong and no one is told.
func TestADocumentsReadRefusesWhatItCannotNameOrHold(t *testing.T) {
	t.Parallel()
	p := astGrepDocuments(t)
	for name, c := range map[string]struct{ text, want string }{
		"a list":         {"---\n- a\n- b\n", "document 1 is not one mapping"},
		"one id twice":   {"---\n" + ruleError + "---\n" + ruleError, `the key "no-eval" is in two documents`},
		"text after ---": {"--- id: x\n", "opens a document with text after the ---"},
		"a document end": {"---\n" + ruleError + "...\n", "is a ... document end"},
	} {
		_, err := filesEntries(t, p, readResult(0, 0, textFile("rules.yml", c.text)))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want a refusal saying %q", name, err, c.want)
		}
	}
}

// TestADocumentsAreRefusedWhereTheFileCannotHoldThem: in the adapter, a documents placement with each, dir, a severity table or a fixed
// line, a documents read with dirs or ext, with a config that is not YAML, and with a print format that is not YAML.
// Risk: an adapter names documents where the writer or the reader would drop or misplace what it names.
func TestADocumentsAreRefusedWhereTheFileCannotHoldThem(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		extra []string
		want  string
	}{
		"placement each": {[]string{"    shape: documents\n", "    shape: documents\n    each: /rules\n"}, "preset.placement.each is set, and documents are the file's own"},
		"placement dir":  {[]string{"    shape: documents\n", "    shape: documents\n    dir: rules\n"}, "preset.placement.dir is set, and documents are one file"},
		"a table":        {[]string{"    shape: documents\n", "    shape: documents\n    severity_table: /t\n"}, "preset.placement.severity_table is set, and the documents"},
		"a fixed line":   {[]string{"  placement:\n", "  lines:\n    - key: a\n      value: b\n  placement:\n"}, "preset.lines is set with placement.shape documents"},
		"read with dirs": {[]string{"      documents: true\n", "      documents: true\n      dirs: /ruleDirs\n"}, "config[0].files.dirs is set beside documents"},
		"read with ext":  {[]string{"      documents: true\n", "      documents: true\n      ext: [.yml]\n"}, "config[0].files.ext is set beside documents"},
		"a json config":  {[]string{"      config: rules.yml\n", "      config: rules.json\n"}, "a file of documents is YAML"},
		"a json print":   {[]string{"    format: yaml\n    entries:", "    format: json\n    entries:"}, "a file of documents is YAML"},
	} {
		_, err := declarative.New(adapterText(t, append(append([]string{}, documentsEdit...), c.extra...)...))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want a refusal saying %q", name, err, c.want)
		}
	}
}

// TestADocumentsPlanRefusesAFileNoEntryCanBeReadFrom: a file that is no file of mapping documents, given in the request (round 0), is refused at its
// place in it; read in round 1, it is unreadable at its place in have. A good file is as before.
// Risk: a plan is final over a file the entries then refuse, so the fault is found a call late and with no path to the input that gave it.
func TestADocumentsPlanRefusesAFileNoEntryCanBeReadFrom(t *testing.T) {
	t.Parallel()
	p := astGrepDocuments(t)
	bad := "# gragas:preset\n---\n- not\n- a rule\n"
	_, err := configPlan(t, p, 0, []wire.Config{{Path: "rules.yml", Data: &wire.Bytes{Data: []byte(bad)}}})
	if we, ok := err.(*wire.Error); !ok || we.Code != wire.CodeRefused || we.Path != "/config/0/data" {
		t.Errorf("round 0 over a bad config = %v, want refused at /config/0/data", err)
	}
	_, err = configPlan(t, p, 1, nil, readResult(0, 0, textFile("rules.yml", bad)))
	if we, ok := err.(*wire.Error); !ok || we.Code != wire.CodeUnreadable || we.Path != "/have/0/files/0/data" {
		t.Errorf("round 1 over a bad file = %v, want unreadable at /have/0/files/0/data", err)
	}
	good := "# gragas:preset\n---\n" + ruleError
	got, err := configPlan(t, p, 0, []wire.Config{{Path: "rules.yml", Data: &wire.Bytes{Data: []byte(good)}}})
	if want := `{"steps":[],"final":true}`; err != nil || got != want {
		t.Errorf("round 0 over a good config = %s, %v, want %s", got, err, want)
	}
}
