package declarative_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/declarative"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// TestAnErrorIsWrittenInTheSeverityTableWhereTheDefaultIsWeaker: with no table item an error reads as the adapter's
// default level, so an error has an item where that default is weaker.
func TestAnErrorIsWrittenInTheSeverityTableWhereTheDefaultIsWeaker(t *testing.T) {
	t.Parallel()
	plain := string(read(t, "testdata/bridge/plain.yaml"))
	p, err := declarative.New([]byte(strings.Replace(plain, "  form: level\n", "  form: table\n  default: warn\n", 1)))
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.Build(rootBuild(presetRequest{ToolVersion: "2.3.0", Mark: "m", Entries: []wire.PresetEntry{presetEntry("a", "source", "error", "go.a.1")}}))
	if err != nil || len(got.NotDone) != 0 {
		t.Fatalf("not done %+v, err %v", got.NotDone, err)
	}
	if text := got.Files[0].Text; !strings.Contains(text, "level: error") {
		t.Errorf("the error is in no table item:\n%s", text)
	}
}

// TestAPlanRefusesAFileThatStandsWhereTheToolWritesItsOutput: the plugin collects that path as what the tool wrote, so
// no config and no fixture stands there.
func TestAPlanRefusesAFileThatStandsWhereTheToolWritesItsOutput(t *testing.T) {
	t.Parallel()
	p := newPlugin(t, "testdata/clean.yaml")
	ok := []wire.Config{{Path: "lint.cfg", Data: &wire.Bytes{}}}
	for name, c := range map[string]struct {
		cfg      []wire.Config
		fixtures []string
		at       string
	}{
		"a fixture":                    {ok, []string{"a.js", "out.json"}, "/fixtures/1"},
		"a fixture in other case":      {ok, []string{"Out.JSON"}, "/fixtures/0"},
		"a fixture in a folded letter": {ok, []string{"out.j\u017fon"}, "/fixtures/0"},
		"a fixture below it":           {ok, []string{"out.json/a.js"}, "/fixtures/0"},
		"a config":                     {[]wire.Config{ok[0], {Path: "out.json", Data: &wire.Bytes{}}}, []string{"a.js"}, "/config/1/path"},
		"a fixture with a dot step":    {ok, []string{"./out.json"}, "/fixtures/0"},
	} {
		_, err := planOf(t, p, wire.ForRun, "source", 0, c.cfg, c.fixtures...)
		var e *wire.Error
		if !errors.As(err, &e) || e.Code != wire.CodeRefused || e.Path != c.at {
			t.Errorf("%s: %v, want refused at %s", name, err, c.at)
		}
	}
	if _, err := planOf(t, p, wire.ForRun, "source", 0, ok, "out.jsonl", "src/out.json"); err != nil {
		t.Errorf("a file beside the output's path: %v", err)
	}
}
