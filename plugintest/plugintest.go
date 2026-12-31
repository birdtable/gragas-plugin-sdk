// Package plugintest holds a plugin's answers against its saved cases, in the plugin's own tests. A case is a folder
// with a request.json and a response.json. A plugin that makes its requests from Go values calls Cases, and one whose
// requests are on disk calls Replay.
//
// Both hold response.json byte for byte, in the one form they write: the answer indented by two spaces, with one
// newline at its end. The order of an answer's members and the spelling of its numbers are the plugin's own. The
// repository that holds the files checks them out with \n on every system, as `* text=auto eol=lf` in its
// .gitattributes does.
//
// Reads holds the read steps of a plan to the manifest's config.project.
//
// What gragas's plugin test checks of a built bundle is not here: the digest, a second run and an unknown field.
//
// It imports testing, so only a test imports it: no package that a plugin's main links may.
package plugintest

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/contract"
	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

const (
	requestFile  = "request.json"
	responseFile = "response.json"
)

// Case is one request. Name is its folder's name.
type Case struct {
	Name string
	Op   wire.Op
	Body any
}

// Answer serves one request to a new plugin and gives the bytes it wrote. A refusal is an answer like any other. The
// test fails when the plugin cannot be made, and when ServeIO does not return 0.
func Answer(t testing.TB, newPlugin func() (plugin.Plugin, error), request []byte) []byte {
	t.Helper()
	p, err := newPlugin()
	if err != nil {
		t.Fatalf("the plugin was not made: %v", err)
	}
	var out bytes.Buffer
	if code := plugin.ServeIO(bytes.NewReader(request), &out, p); code != 0 {
		t.Fatalf("ServeIO returned %d: the answer was not written", code)
	}
	return out.Bytes()
}

// Cases holds that request.json and response.json, in the folder of each case under dir, are byte for byte what the
// case makes. The request names the contract this SDK is written for, and no features. With update it writes both
// files instead. No cases is a failure, and so is a name given twice, before anything is written.
//
// Only the cases given are held. A saved folder under dir that none of them names is not read, and does not fail.
func Cases(t *testing.T, newPlugin func() (plugin.Plugin, error), dir string, cases []Case, update bool) {
	t.Helper()
	if len(cases) == 0 {
		t.Fatalf("no case is given for %s, so nothing would be held", dir)
	}
	given := map[string]bool{}
	for _, c := range cases {
		if given[c.Name] {
			t.Fatalf("the case %s is given twice, and both would be one folder in %s", c.Name, dir)
		}
		given[c.Name] = true
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			request := envelope(t, c)
			at := filepath.Join(dir, c.Name)
			if update {
				if err := os.MkdirAll(at, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			hold(t, filepath.Join(at, requestFile), request, update)
			hold(t, filepath.Join(at, responseFile), indented(t, Answer(t, newPlugin, request)), update)
		})
	}
}

// Replay serves the request.json of each folder under dir, and holds that the response.json beside it is byte for
// byte the answer. With update it writes response.json instead, and never request.json. Everything in dir is taken for
// a case, so a folder with no request.json is a failure, and so is a dir with nothing in it.
func Replay(t *testing.T, newPlugin func() (plugin.Plugin, error), dir string, update bool) {
	t.Helper()
	folders, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(folders) == 0 {
		t.Fatalf("no case is in %s, so nothing would be held", dir)
	}
	for _, f := range folders {
		t.Run(f.Name(), func(t *testing.T) {
			at := filepath.Join(dir, f.Name())
			request, err := os.ReadFile(filepath.Join(at, requestFile))
			if err != nil {
				t.Fatal(err)
			}
			hold(t, filepath.Join(at, responseFile), indented(t, Answer(t, newPlugin, request)), update)
		})
	}
}

// envelope is the bytes of c's request.json.
func envelope(t *testing.T, c Case) []byte {
	t.Helper()
	body, err := json.Marshal(c.Body)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.MarshalIndent(wire.Request{Contract: contract.Version, Features: []string{}, Op: string(c.Op), Body: body}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(b, '\n')
}

// indented is an answer in the form response.json is saved in.
func indented(t *testing.T, answer []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := json.Indent(&b, bytes.TrimSpace(answer), "", "  "); err != nil {
		t.Fatalf("the answer is not JSON: %v: %s", err, answer)
	}
	b.WriteByte('\n')
	return b.Bytes()
}

// hold fails the test when the file at path does not hold made. With update it writes the file.
func hold(t *testing.T, path string, made []byte, update bool) {
	t.Helper()
	if update {
		if err := os.WriteFile(path, made, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Error(err)
		return
	}
	if !bytes.Equal(saved, made) {
		t.Errorf("%s is not what the plugin makes now\n made: %s\nsaved: %s", path, made, saved)
	}
}
