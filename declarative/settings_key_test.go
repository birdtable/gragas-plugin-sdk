package declarative_test

import (
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// TestAnEntryWithNoKeyIsNamedInNotDone: a settings input lists keys, and an entry with none is named in not_done.
func TestAnEntryWithNoKeyIsNamedInNotDone(t *testing.T) {
	t.Parallel()
	p := newPlugin(t, "testdata/clean.yaml")
	got, err := p.Build(rootBuild(presetRequest{ToolVersion: "2.3.0", Entries: []wire.PresetEntry{presetEntry("", "source", "error", "go.a.1"), presetEntry("no-eval", "source", "error", "go.b.1")},
		Inputs: []wire.File{{Path: "settings.yml", Data: wire.Bytes{Data: []byte("enable:\n  # lint:begin\n  # lint:end\n")}}}}))
	if err != nil || len(got.NotDone) != 1 || got.NotDone[0].Rule != "go.a.1" || !strings.Contains(got.NotDone[0].Why, "no key") {
		t.Errorf("not done %+v, err %v", got.NotDone, err)
	}
}
