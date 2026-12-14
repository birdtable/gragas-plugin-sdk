package declarative_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/declarative"
)

// The harness kind: a fixture harness that names no real one. The rows hold what contract 3 lets a harness manifest say (a folder,
// the field that carries several file patterns, the before-edit hook) and what the reader refuses.

const fixtureWasm = "sha256:0000000000000000000000000000000000000000000000000000000000000000"

// fixtureHarness is a harness manifest with a folder, a list-form pattern field and a hook that runs a saved query.
const fixtureHarness = `{
  "contract": 3,
  "needs": [],
  "kind": "harness",
  "name": "fixture-harness",
  "version": "1.0.0",
  "harness": {
    "folder": ".fixture/rules",
    "index": "INDEX.md",
    "file_pattern": {"field": "globs", "form": "list"},
    "hook": {"file": ".fixture/settings.json", "event": "PreEdit", "matcher": "Edit|Write", "argv": ["gragas", "query", "{query}", "{file}"]}
  },
  "wasm": "` + fixtureWasm + `"
}`

// edited is fixtureHarness with each old replaced by the new after it; an old the fixture does not hold fails the test, so a row never
// passes by editing nothing.
func edited(t *testing.T, pairs ...string) []byte {
	t.Helper()
	s := fixtureHarness
	for i := 0; i < len(pairs); i += 2 {
		if !strings.Contains(s, pairs[i]) {
			t.Fatalf("the fixture holds no %q", pairs[i])
		}
		s = strings.Replace(s, pairs[i], pairs[i+1], 1)
	}
	return []byte(s)
}

func readFixture(t *testing.T, pairs ...string) declarative.Harness {
	t.Helper()
	h, err := declarative.ReadHarness(edited(t, pairs...))
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// TestAHarnessManifestWithThreePatternsOnOneRuleFileValidates: the manifest reads, and the rule file's one field carries all three
// patterns, as a list in the list form and as one string in the string form.
// Risk: a harness that takes a second pattern for a second rule file, or drops all but the first.
func TestAHarnessManifestWithThreePatternsOnOneRuleFileValidates(t *testing.T) {
	t.Parallel()
	patterns := []string{"**/*.go", "cmd/**", "internal/*/x.go"}
	list := readFixture(t)
	if list.Harness.Folder != ".fixture/rules" || list.Harness.Index != "INDEX.md" || list.Name != "fixture-harness" {
		t.Fatalf("read %+v", list)
	}
	got, err := list.Harness.FilePattern.Patterns(patterns)
	if err != nil {
		t.Fatal(err)
	}
	const wantList = "globs:\n  - \"**/*.go\"\n  - \"cmd/**\"\n  - \"internal/*/x.go\"\n"
	if got != wantList {
		t.Fatalf("list form\n got %q\nwant %q", got, wantList)
	}
	str := readFixture(t, `"form": "list"`, `"form": "string", "separator": ","`)
	got, err = str.Harness.FilePattern.Patterns(patterns)
	if err != nil {
		t.Fatal(err)
	}
	const wantString = "globs: \"**/*.go,cmd/**,internal/*/x.go\"\n"
	if got != wantString {
		t.Fatalf("string form\n got %q\nwant %q", got, wantString)
	}
}

// TestAHookLineThatRunsASavedQueryIsAccepted: the hook's words read, and the line it prints holds the query where {query} stood and
// {file} still to be given at the edit.
// Risk: the placeholder is filled with the wrong word, or {file} is filled before there is a file.
func TestAHookLineThatRunsASavedQueryIsAccepted(t *testing.T) {
	t.Parallel()
	h := readFixture(t)
	if h.Harness.Hook.File != ".fixture/settings.json" || h.Harness.Hook.Event != "PreEdit" || h.Harness.Hook.Matcher != "Edit|Write" {
		t.Fatalf("read %+v", h.Harness.Hook)
	}
	got, err := h.Harness.Hook.Line("rules-for-file")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"gragas", "query", "rules-for-file", "{file}"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

// TestAHookLineRefusesAQueryThatIsNotOneWord: a query that holds a space, a quote, a brace or nothing is refused, so no word of the
// line is two or holds a placeholder.
// Risk: a saved query's name opens a second word or a second placeholder in a command the harness runs.
func TestAHookLineRefusesAQueryThatIsNotOneWord(t *testing.T) {
	t.Parallel()
	h := readFixture(t)
	for _, q := range []string{"", "a b", "a;b", `a"b`, "{file}", "$(x)", "a\nb"} {
		if _, err := h.Harness.Hook.Line(q); !errors.Is(err, declarative.ErrHarness) {
			t.Errorf("query %q: err %v", q, err)
		}
	}
}

// TestAManifestWithNoFolderIsRefused: a harness with no folder, and one with an empty folder, is refused and names the field.
// Risk: a harness that writes its rule files at the project root.
func TestAManifestWithNoFolderIsRefused(t *testing.T) {
	t.Parallel()
	for name, m := range map[string][]byte{
		"absent": edited(t, `"folder": ".fixture/rules",`, ""),
		"empty":  edited(t, `".fixture/rules"`, `""`),
	} {
		_, err := declarative.ReadHarness(m)
		if !errors.Is(err, declarative.ErrHarness) || !strings.Contains(err.Error(), "folder") {
			t.Errorf("%s: err %v", name, err)
		}
	}
}

// TestAFolderThatCouldReachOrRunCodeIsRefused: every way to name a folder out of the project, a hook folder or gragas's own, in any
// case, is refused; the segments .harness and ..x are names.
// Risk: a harness plugin writes under .git, .husky or .gragas, or out of the project.
func TestAFolderThatCouldReachOrRunCodeIsRefused(t *testing.T) {
	t.Parallel()
	bad := []string{"/abs", "..", "a/../b", ".", "a//b", "a/", ".git", ".GIT", "x/.Git/y", ".git.", ".github", ".GitHub", ".gragas", ".husky", ".githooks", ".GitHooks",
		"a/b.", "...", "a b", "a\\b", "a​", "a\nb"}
	for _, f := range bad {
		if _, err := declarative.ReadHarness(edited(t, `".fixture/rules"`, quoted(f))); !errors.Is(err, declarative.ErrHarness) {
			t.Errorf("folder %q: err %v", f, err)
		}
	}
	for _, f := range []string{".harness", "..x", "a/.harness/b", "_x", "-x", ".gitx", "git"} {
		if h := readFixture(t, `".fixture/rules"`, quoted(f)); h.Harness.Folder != f {
			t.Errorf("folder %q read as %q", f, h.Harness.Folder)
		}
	}
}

func quoted(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)
	return `"` + r.Replace(s) + `"`
}

// TestTheIndexIsNeverConfig: the index may not be named config in any case, and is one file name.
// Risk: the harness's index overwrites the tool's own config file of that name.
func TestTheIndexIsNeverConfig(t *testing.T) {
	t.Parallel()
	for _, i := range []string{"config", "Config", "CONFIG", "a/b", "", ".x", "x."} {
		if _, err := declarative.ReadHarness(edited(t, `"INDEX.md"`, quoted(i))); !errors.Is(err, declarative.ErrHarness) {
			t.Errorf("index %q: err %v", i, err)
		}
	}
	readFixture(t, `"INDEX.md"`, `"config.md"`)
}

// TestAPatternFieldHoldsTheFormItNames: the string form needs a separator, the list form refuses one, and a field that is not a key is
// refused.
// Risk: patterns written in a form the harness does not read, or joined by a character it does not split on.
func TestAPatternFieldHoldsTheFormItNames(t *testing.T) {
	t.Parallel()
	for name, m := range map[string][]byte{
		"list with separator":  edited(t, `"form": "list"`, `"form": "list", "separator": ","`),
		"string with none":     edited(t, `"form": "list"`, `"form": "string"`),
		"separator of letters": edited(t, `"form": "list"`, `"form": "string", "separator": "ab"`),
		"separator too long":   edited(t, `"form": "list"`, `"form": "string", "separator": "     "`),
		"another form":         edited(t, `"form": "list"`, `"form": "csv"`),
		"field not a key":      edited(t, `"globs"`, `"a b"`),
		"empty field":          edited(t, `"globs"`, `""`),
		"no form":              edited(t, `, "form": "list"`, ""),
	} {
		if _, err := declarative.ReadHarness(m); !errors.Is(err, declarative.ErrHarness) {
			t.Errorf("%s: err %v", name, err)
		}
	}
}

// TestPatternsRefusesWhatWouldReadBackWrong: no pattern, an empty one, one with a control character, and, in the string form, one that
// holds the separator are refused; a pattern that starts with * is quoted.
// Risk: a brace glob such as {a,b} written into a comma-joined string reads back as two patterns.
func TestPatternsRefusesWhatWouldReadBackWrong(t *testing.T) {
	t.Parallel()
	list := readFixture(t).Harness.FilePattern
	str := readFixture(t, `"form": "list"`, `"form": "string", "separator": ","`).Harness.FilePattern
	for _, ps := range [][]string{nil, {}, {""}, {"a", "b\nc"}, {"a\x00"}} {
		if _, err := list.Patterns(ps); !errors.Is(err, declarative.ErrHarness) {
			t.Errorf("list %q: err %v", ps, err)
		}
	}
	if _, err := str.Patterns([]string{"src/{a,b}.go"}); !errors.Is(err, declarative.ErrHarness) {
		t.Errorf("a pattern with the separator: err %v", err)
	}
	if got, err := list.Patterns([]string{"src/{a,b}.go"}); err != nil || got != "globs:\n  - \"src/{a,b}.go\"\n" {
		t.Errorf("the list form holds the comma: %q, %v", got, err)
	}
}

// TestTheHookIsHeldToTheWordsOfTheContract: a hook word outside the set, a fourth placeholder, no words, too many words, a bad event or
// matcher, and a settings file that leaves the project are refused.
// Risk: a manifest's hook line holds a shell metacharacter that the harness's settings run.
func TestTheHookIsHeldToTheWordsOfTheContract(t *testing.T) {
	t.Parallel()
	for name, m := range map[string][]byte{
		"a space":             edited(t, `"{query}"`, `"a b"`),
		"a semicolon":         edited(t, `"{query}"`, `"x;y"`),
		"a dollar":            edited(t, `"{query}"`, `"$HOME"`),
		"another placeholder": edited(t, `"{query}"`, `"{cwd}"`),
		"an empty word":       edited(t, `"{query}"`, `""`),
		"no words":            edited(t, `["gragas", "query", "{query}", "{file}"]`, `[]`),
		"too many words":      edited(t, `["gragas", "query", "{query}", "{file}"]`, `["a","a","a","a","a","a","a","a","a","a","a","a","a","a","a","a","a"]`),
		"a bad event":         edited(t, `"PreEdit"`, `"1x"`),
		"a bad matcher":       edited(t, `"Edit|Write"`, `"Edit Write"`),
		"a parent file":       edited(t, `".fixture/settings.json"`, `"../settings.json"`),
		"an absolute file":    edited(t, `".fixture/settings.json"`, `"/etc/x"`),
		"no argv":             edited(t, `, "argv": ["gragas", "query", "{query}", "{file}"]`, ""),
	} {
		if _, err := declarative.ReadHarness(m); !errors.Is(err, declarative.ErrHarness) {
			t.Errorf("%s: err %v", name, err)
		}
	}
	readFixture(t, `, "matcher": "Edit|Write"`, "")
}

// TestAHarnessManifestIsHeldToContractThree: a contract-2 manifest, a tool manifest, a YAML one, one with a field the schema does not
// name, a key twice, a bad digest, name or version, and a repeated feature are refused.
// Risk: an old or looser manifest is read as a harness.
func TestAHarnessManifestIsHeldToContractThree(t *testing.T) {
	t.Parallel()
	yaml := []byte("contract: 3\nkind: harness\n")
	for name, m := range map[string][]byte{
		"contract 2":           edited(t, `"contract": 3`, `"contract": 2`),
		"contract 3.0 as text": edited(t, `"contract": 3`, `"contract": "3"`),
		"a tool":               edited(t, `"kind": "harness"`, `"kind": "tool"`),
		"yaml":                 yaml,
		"an extra field":       edited(t, `"needs": [],`, `"needs": [], "extra": 1,`),
		"an extra inner":       edited(t, `"index": "INDEX.md",`, `"index": "INDEX.md", "extra": 1,`),
		"a key twice":          edited(t, `"kind": "harness",`, `"kind": "harness", "kind": "harness",`),
		"a bad digest":         edited(t, fixtureWasm, "sha256:abc"),
		"an upper name":        edited(t, `"fixture-harness"`, `"Fixture"`),
		"a leading zero":       edited(t, `"1.0.0"`, `"01.0.0"`),
		"a repeated need":      edited(t, `"needs": []`, `"needs": ["off-entries", "off-entries"]`),
		"no wasm": edited(t, `,
  "wasm": "`+fixtureWasm+`"`, ""),
		"an array": []byte(`[]`),
	} {
		if _, err := declarative.ReadHarness(m); !errors.Is(err, declarative.ErrHarness) {
			t.Errorf("%s: err %v", name, err)
		}
	}
	readFixture(t, `"needs": []`, `"needs": ["off-entries"]`)
}
