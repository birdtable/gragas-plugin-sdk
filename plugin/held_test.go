package plugin_test

import (
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// holds answers entries with what it is handed.
type holds struct {
	plugin.Unsupported
	held []string
}

func (h holds) Entries(wire.EntriesRequest) (wire.EntriesResponse, error) {
	return wire.EntriesResponse{Held: h.held}, nil
}

// TestHeldAnswersOnlyWhatWasPlaced: held answers a request's placed and names only its paths, each once, as gragas
// holds it.
func TestHeldAnswersOnlyWhatWasPlaced(t *testing.T) {
	t.Parallel()
	ask := func(placed string) string {
		return req("entries", `{"tool_version":"1.0.0","config":[],"have":[],"target":"source"`+placed+`}`)
	}
	two := ask(`,"placed":["a/one.json","a/two.json"]`)
	for name, c := range map[string]struct {
		request string
		held    []string
		at      string
		says    string
	}{
		"not answered":       {two, nil, "", `{"entries":[]}`},
		"none held":          {two, []string{}, "", `"held":[]`},
		"the export's order": {two, []string{"a/two.json", "a/one.json"}, "", `"held":["a/two.json","a/one.json"]`},
		"nothing was placed": {ask(""), []string{}, "/held", ""},
		"a path not placed":  {two, []string{"a/one.json", "a/three.json"}, "/held/1", ""},
		"a path twice":       {two, []string{"a/one.json", "a/one.json"}, "/held/1", ""},
	} {
		out, _, e := call(t, holds{held: c.held}, c.request)
		switch {
		case c.at == "":
			if e != nil || !strings.Contains(string(out), c.says) {
				t.Errorf("%s: answered %s, want %s", name, out, c.says)
			}
		case e == nil || e.Path != c.at:
			t.Errorf("%s: answered %s, want refused at %s", name, out, c.at)
		}
	}
}
