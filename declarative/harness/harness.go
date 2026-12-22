// Package harness reads the manifest of the plugin of an agent harness. It is apart from package declarative, which a
// tool plugin links, because the schema library it reads with costs every call that links it its initialisation.
package harness

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/birdtable/gragas-plugin-sdk/contract"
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
	Name    string `json:"name"`
	Version string `json:"version"`
	Harness struct {
		// Folder is the folder below the project where the index and the rule files go, with / between its segments.
		Folder string `json:"folder"`
		// Index is the index's file name in Folder.
		Index       string      `json:"index"`
		FilePattern FilePattern `json:"file_pattern"`
		Hook        Hook        `json:"hook"`
	} `json:"harness"`
}

// FilePattern is the harness's field that holds the file patterns of a rule file, which may be several.
type FilePattern struct {
	// Field is the key of the rule file's front matter.
	Field string `json:"field"`
	// Form is list, one item per pattern, or string, the patterns joined by Separator.
	Form      string `json:"form"`
	Separator string `json:"separator"`
}

// Hook is the harness's before-edit hook. gragas prints it and never writes it.
type Hook struct {
	// File is the settings file the hook stands in.
	File    string `json:"file"`
	Event   string `json:"event"`
	Matcher string `json:"matcher"`
	// Argv holds the words of the hook's command, with {query} and {file} left in them: the schema names {file} as
	// the file about to be edited, and each harness plugin maps it.
	Argv []string `json:"argv"`
}

var (
	manifestOnce   sync.Once
	manifestSchema *jsonschema.Schema
	manifestErr    error
)

// schema is contract 3's manifest schema, the copy the SDK carries, compiled once.
func schema() (*jsonschema.Schema, error) {
	manifestOnce.Do(func() {
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(contract.Manifest()))
		if err != nil {
			manifestErr = err
			return
		}
		c := jsonschema.NewCompiler()
		const url = "manifest.schema.json"
		if manifestErr = c.AddResource(url, doc); manifestErr == nil {
			manifestSchema, manifestErr = c.Compile(url)
		}
	})
	return manifestSchema, manifestErr
}

// ReadHarness reads the manifest of a harness plugin as contract 3 says it: JSON alone, with no key twice, held to
// the schema, and of the kind harness. The schema is the only copy of the field rules.
func ReadHarness(manifest []byte) (Harness, error) {
	if _, err := canon.Decode(manifest); err != nil {
		return Harness{}, refusedHarness("the manifest is not JSON: %v", err)
	}
	s, err := schema()
	if err != nil {
		return Harness{}, fmt.Errorf("the contract's manifest schema does not compile: %w", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(manifest))
	if err != nil {
		return Harness{}, refusedHarness("the manifest is not JSON: %v", err)
	}
	if err := s.Validate(doc); err != nil {
		return Harness{}, refusedHarness("the manifest does not hold to contract 3: %v", err)
	}
	var h Harness
	var kind struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(manifest, &kind); err != nil || kind.Kind != "harness" {
		return Harness{}, refusedHarness("kind is not harness")
	}
	if err := json.Unmarshal(manifest, &h); err != nil {
		return Harness{}, refusedHarness("the manifest does not read: %v", err)
	}
	return h, h.Harness.FilePattern.check()
}

// check holds what the schema leaves to the opener: a separator where the form is string, and none where it is list.
func (f FilePattern) check() error {
	if f.Form == "string" && f.Separator == "" {
		return refusedHarness("file_pattern is a string and has no separator")
	}
	if f.Form == "list" && f.Separator != "" {
		return refusedHarness("file_pattern is a list and has a separator")
	}
	return nil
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
	if f.Form == "string" {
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
	if f.Form == "string" && strings.ContainsAny(p, f.Separator) {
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
// the schema has the harness give the file about to be edited. Each word it returns holds to the schema's form of a
// hook word, so a query that is not one such word is refused, and so is one that holds a brace.
func (h Hook) Line(query string) ([]string, error) {
	word, err := hookWord()
	if err != nil {
		return nil, err
	}
	if strings.ContainsAny(query, "{}") {
		return nil, refusedHarness("the query %q holds a brace", query)
	}
	line := make([]string, len(h.Argv))
	for i, w := range h.Argv {
		line[i] = strings.ReplaceAll(w, "{query}", query)
		if err := word.Validate(line[i]); err != nil {
			return nil, refusedHarness("the query %q makes the word %q, which is not a hook word", query, line[i])
		}
	}
	return line, nil
}

var (
	wordOnce sync.Once
	wordOf   *jsonschema.Schema
	wordErr  error
)

// hookWord is the schema's subschema for one word of a hook's argv.
func hookWord() (*jsonschema.Schema, error) {
	wordOnce.Do(func() {
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(contract.Manifest()))
		if err != nil {
			wordErr = err
			return
		}
		c := jsonschema.NewCompiler()
		const url = "manifest.schema.json"
		if wordErr = c.AddResource(url, doc); wordErr == nil {
			wordOf, wordErr = c.Compile(url + "#/$defs/harness/properties/harness/properties/hook/properties/argv/items")
		}
	})
	return wordOf, wordErr
}
