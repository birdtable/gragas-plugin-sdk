package declarative

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/birdtable/gragas-plugin-sdk/declarative/internal/canon"
)

// ErrHarness is a harness manifest, or a call on one, that contract 3 does not allow. Every refusal below wraps it
// and says which field.
var ErrHarness = errors.New("the harness is refused")

func refusedHarness(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrHarness, fmt.Sprintf(format, a...))
}

// Harness is the plugin of an agent harness: the folder its rule files go in, the field that attaches a rule file by
// the file patterns of its rules, and the form of its before-edit hook. The SDK names no harness: everything true of
// one is in its manifest.
type Harness struct {
	Name, Version string
	// Folder is the folder below the project where the index and the rule files go, with / between its segments.
	Folder string
	// Index is the index's file name in Folder.
	Index       string
	FilePattern FilePattern
	Hook        Hook
}

// FilePattern is the harness's field that holds the file patterns of a rule file, which may be several.
type FilePattern struct {
	// Field is the key of the rule file's front matter.
	Field string
	// List is the list form, one item per pattern; otherwise the patterns are one string joined by Separator.
	List      bool
	Separator string
}

// Hook is the harness's before-edit hook. gragas prints it and never writes it.
type Hook struct {
	// File is the settings file the hook stands in.
	File    string
	Event   string
	Matcher string
	// Argv holds the words of the hook's command, with {query} and {file} left in them.
	Argv []string
}

// The patterns of contract 3's schema for the fields below, held word for word.
var (
	harnessWord    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	harnessSemver  = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
	harnessWasm    = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	harnessNeed    = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	harnessSegment = regexp.MustCompile(`^\.{0,2}[A-Za-z0-9_-]([A-Za-z0-9._-]*[A-Za-z0-9_-])?$`)
	harnessPlace   = regexp.MustCompile(`^[A-Za-z0-9_]([A-Za-z0-9._-]*[A-Za-z0-9_-])?$`)
	harnessHookDir = regexp.MustCompile(`^\.{0,2}[A-Za-z0-9_-][A-Za-z0-9._-]*(/\.{0,2}[A-Za-z0-9_-][A-Za-z0-9._-]*)*$`)
	harnessField   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)
	harnessSep     = regexp.MustCompile(`^[ ,;]+$`)
	harnessEvent   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)
	harnessMatcher = regexp.MustCompile(`^[A-Za-z0-9_|*-]+$`)
	harnessArg     = regexp.MustCompile(`^([A-Za-z0-9@._/:,=+-]|\{query\}|\{file\})+$`)
)

// folders no harness may write into: gragas is the only writer of .gragas, and the others run code at commit.
var harnessBarred = map[string]bool{".git": true, ".github": true, ".gragas": true, ".husky": true, ".githooks": true}

// ReadHarness reads the manifest of a harness plugin, as contract 3 says it: JSON alone, strict, with no field
// the schema does not name and each one it requires.
func ReadHarness(manifest []byte) (Harness, error) {
	v, err := canon.Decode(manifest)
	if err != nil {
		return Harness{}, refusedHarness("the manifest is not JSON: %v", err)
	}
	top, ok := v.(canon.Object)
	if !ok {
		return Harness{}, refusedHarness("the manifest is not an object")
	}
	if err := harnessTop(top); err != nil {
		return Harness{}, err
	}
	inner, err := harnessObject(top, "harness", "folder", "index", "file_pattern", "hook")
	if err != nil {
		return Harness{}, err
	}
	h := Harness{Name: harnessText(top["name"]), Version: harnessText(top["version"])}
	if err := h.readWhere(inner); err != nil {
		return Harness{}, err
	}
	if h.FilePattern, err = readFilePattern(inner["file_pattern"]); err != nil {
		return Harness{}, err
	}
	if h.Hook, err = readHook(inner["hook"]); err != nil {
		return Harness{}, err
	}
	return h, nil
}

func harnessText(v canon.Value) string {
	s, _ := v.(canon.String)
	return string(s)
}

// harnessObject is the member key of o as an object that holds exactly the keys named, and each of them.
func harnessObject(o canon.Object, key string, keys ...string) (canon.Object, error) {
	m, ok := o[key].(canon.Object)
	if !ok {
		return nil, refusedHarness("%s is missing or is not an object", key)
	}
	return m, harnessKeys(key, m, keys, nil)
}

// harnessKeys refuses a member of m that is neither required nor optional, and a required one that is missing.
func harnessKeys(where string, m canon.Object, required, optional []string) error {
	known := map[string]bool{}
	for _, k := range required {
		known[k] = true
		if _, ok := m[k]; !ok {
			return refusedHarness("%s has no %s", where, k)
		}
	}
	for _, k := range optional {
		known[k] = true
	}
	for k := range m {
		if !known[k] {
			return refusedHarness("%s has %q, which contract 3 does not name", where, k)
		}
	}
	return nil
}

func harnessTop(top canon.Object) error {
	if err := harnessKeys("the manifest", top, []string{"contract", "needs", "kind", "name", "version", "harness", "wasm"}, nil); err != nil {
		return err
	}
	if n, ok := top["contract"].(canon.Int); !ok || n != 3 {
		return refusedHarness("contract is not 3: a contract-2 manifest is refused")
	}
	if harnessText(top["kind"]) != "harness" {
		return refusedHarness("kind is not harness")
	}
	for key, re := range map[string]*regexp.Regexp{"name": harnessWord, "version": harnessSemver, "wasm": harnessWasm} {
		if s := harnessText(top[key]); !re.MatchString(s) || len(s) > 256 || (key == "name" && len(s) > 64) {
			return refusedHarness("%s %q is not in the form contract 3 gives it", key, s)
		}
	}
	return harnessNeeds(top["needs"])
}

func harnessNeeds(v canon.Value) error {
	needs, ok := v.(canon.Array)
	if !ok || len(needs) > 64 {
		return refusedHarness("needs is not a list of at most 64 features")
	}
	seen := map[string]bool{}
	for _, n := range needs {
		s := harnessText(n)
		if len(s) > 64 || !harnessNeed.MatchString(s) || seen[s] {
			return refusedHarness("needs holds %q, which is not one feature once", s)
		}
		seen[s] = true
	}
	return nil
}

func (h *Harness) readWhere(inner canon.Object) error {
	folder, index := harnessText(inner["folder"]), harnessText(inner["index"])
	if err := checkFolder(folder); err != nil {
		return err
	}
	if len(index) > 128 || !harnessPlace.MatchString(index) || strings.EqualFold(index, "config") {
		return refusedHarness("index %q is not one file name, and is never config", index)
	}
	h.Folder, h.Index = folder, index
	return nil
}

// checkFolder holds the folder to contract 3's rule: relative, every segment a name, and none of the folders that
// run code at commit or that gragas alone writes, in any case.
func checkFolder(folder string) error {
	if folder == "" || len(folder) > 4096 {
		return refusedHarness("folder is empty or past 4096 bytes")
	}
	for _, seg := range strings.Split(folder, "/") {
		if !harnessSegment.MatchString(seg) {
			return refusedHarness("folder %q has the segment %q, which is not a name (no empty, ., .. or trailing dot)", folder, seg)
		}
		if harnessBarred[strings.ToLower(seg)] {
			return refusedHarness("folder %q has the segment %q, which no harness may write into", folder, seg)
		}
	}
	return nil
}

func readFilePattern(v canon.Value) (FilePattern, error) {
	o, ok := v.(canon.Object)
	if !ok {
		return FilePattern{}, refusedHarness("file_pattern is not an object")
	}
	if err := harnessKeys("file_pattern", o, []string{"field", "form"}, []string{"separator"}); err != nil {
		return FilePattern{}, err
	}
	f := FilePattern{Field: harnessText(o["field"])}
	if len(f.Field) > 64 || !harnessField.MatchString(f.Field) {
		return FilePattern{}, refusedHarness("file_pattern field %q is not a front matter key", f.Field)
	}
	sep, hasSep := o["separator"]
	switch harnessText(o["form"]) {
	case "list":
		f.List = true
		if hasSep {
			return FilePattern{}, refusedHarness("file_pattern is a list and has a separator")
		}
	case "string":
		f.Separator = harnessText(sep)
		if !hasSep || len(f.Separator) > 4 || !harnessSep.MatchString(f.Separator) {
			return FilePattern{}, refusedHarness("file_pattern is a string and has no separator of spaces, commas and semicolons")
		}
	default:
		return FilePattern{}, refusedHarness("file_pattern form is not list or string")
	}
	return f, nil
}

func readHook(v canon.Value) (Hook, error) {
	o, ok := v.(canon.Object)
	if !ok {
		return Hook{}, refusedHarness("hook is not an object")
	}
	if err := harnessKeys("hook", o, []string{"file", "event", "argv"}, []string{"matcher"}); err != nil {
		return Hook{}, err
	}
	h := Hook{File: harnessText(o["file"]), Event: harnessText(o["event"]), Matcher: harnessText(o["matcher"])}
	if len(h.File) > 4096 || !harnessHookDir.MatchString(h.File) || len(h.Event) > 64 || !harnessEvent.MatchString(h.Event) {
		return Hook{}, refusedHarness("hook file %q or event %q is not in the form contract 3 gives it", h.File, h.Event)
	}
	if _, has := o["matcher"]; has && (len(h.Matcher) > 128 || !harnessMatcher.MatchString(h.Matcher)) {
		return Hook{}, refusedHarness("hook matcher %q is not in the form contract 3 gives it", h.Matcher)
	}
	argv, err := readArgv(o["argv"])
	h.Argv = argv
	return h, err
}

func readArgv(v canon.Value) ([]string, error) {
	words, ok := v.(canon.Array)
	if !ok || len(words) == 0 || len(words) > 16 {
		return nil, refusedHarness("hook argv is not 1 to 16 words")
	}
	argv := make([]string, 0, len(words))
	for _, w := range words {
		s := harnessText(w)
		if len(s) > 256 || !harnessArg.MatchString(s) {
			return nil, refusedHarness("hook argv word %q is not in the form contract 3 gives it", s)
		}
		argv = append(argv, s)
	}
	return argv, nil
}

// Patterns is how a rule file's front matter carries its file patterns, as the harness's field says: one line of
// the field's key, and either a list with an item per pattern or one string. It refuses an empty list of patterns,
// a pattern that is empty or holds a control character, and, in the string form, one that holds a character of the
// separator, which would read back as two.
func (f FilePattern) Patterns(patterns []string) (string, error) {
	if len(patterns) == 0 {
		return "", refusedHarness("a rule file has no file pattern")
	}
	for _, p := range patterns {
		if err := f.checkPattern(p); err != nil {
			return "", err
		}
	}
	if !f.List {
		return f.Field + ": " + quote(strings.Join(patterns, f.Separator)) + "\n", nil
	}
	var b strings.Builder
	b.WriteString(f.Field + ":\n")
	for _, p := range patterns {
		b.WriteString("  - " + quote(p) + "\n")
	}
	return b.String(), nil
}

func (f FilePattern) checkPattern(p string) error {
	if p == "" || strings.IndexFunc(p, unicode.IsControl) >= 0 {
		return refusedHarness("the file pattern %q is empty or holds a control character", p)
	}
	if !f.List && strings.ContainsAny(p, f.Separator) {
		return refusedHarness("the file pattern %q holds a character of the separator %q", p, f.Separator)
	}
	return nil
}

// quote is s as a double-quoted scalar, which both JSON and YAML read the same way: a pattern that starts with * is
// an alias in YAML unquoted.
func quote(s string) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(s)
	return strings.TrimSuffix(b.String(), "\n")
}

// Line is the words of the hook's command with {query} replaced by the saved query it runs. {file} stays in them:
// the harness gives it at the edit. The query is one word of the form the manifest's words take.
func (h Hook) Line(query string) ([]string, error) {
	if len(query) > 256 || !harnessArg.MatchString(query) || strings.ContainsAny(query, "{}") {
		return nil, refusedHarness("the query %q is not one word", query)
	}
	line := make([]string, len(h.Argv))
	for i, w := range h.Argv {
		line[i] = strings.ReplaceAll(w, "{query}", query)
	}
	return line, nil
}
