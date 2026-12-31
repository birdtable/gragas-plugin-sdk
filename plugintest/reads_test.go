package plugintest_test

import (
	"fmt"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/plugintest"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// heard is a test that keeps what it was told, so that a failure can be asked about.
type heard struct {
	testing.TB
	told []string
}

func (h *heard) Helper() {}

func (h *heard) Errorf(format string, args ...any) {
	h.told = append(h.told, fmt.Sprintf(format, args...))
}

func (h *heard) Fatalf(format string, args ...any) { h.Errorf(format, args...) }

// TestReads: without config.project a step reads a config it was asked with or a built file of the tool, each by its
// whole path, and nothing else.
// Risk: a plugin reads the project's files, and whoever approves it is not told.
func TestReads(t *testing.T) {
	t.Parallel()
	const undeclared, declared = `{"tool":"tsc","config":{"files":["tsconfig.json"]}}`, `{"tool":"tsc","config":{"project":true}}`
	configs := []wire.Config{{Path: "tsconfig.json"}}
	read := func(glob string, names bool) []wire.Step {
		return []wire.Step{{Run: &wire.Run{}}, {Read: &wire.Read{Glob: glob, Names: names}}}
	}
	for _, c := range []struct {
		name  string
		steps []wire.Step
		own   bool
	}{
		{"no read", []wire.Step{{Run: &wire.Run{}}}, true},
		{"the config", read("tsconfig.json", false), true},
		{"a built file", read(".gragas/presets/tsc/strict/tsconfig.json", false), true},
		{"another file", read("tsconfig.base.json", false), false},
		{"a pattern", read("**/tsconfig.json", false), false},
		{"a pattern below the presets", read(".gragas/presets/tsc/*.json", false), false},
		{"one letter of a pattern", read("tsconfig.jso?", false), false},
		{"the config's name alone", read("tsconfig.json", true), false},
		{"another tool's built file", read(".gragas/presets/knip/knip.json", false), false},
		{"the pin", read(".gragas/pin.json", false), false},
		{"a way out of the presets", read(".gragas/presets/tsc/../../pin.json", false), false},
		{"a folder of git's", read(".gragas/presets/tsc/.GIT./config", false), false},
		{"a folder of gragas's", read(".gragas/presets/tsc/.Gragas/pin.json", false), false},
		{"a backslash", read(`.gragas/presets/tsc/a\b.json`, false), false},
		{"the tool's folder", read(".gragas/presets/tsc/", false), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h := &heard{}
			plugintest.Reads(h, []byte(undeclared), configs, c.steps)
			if (len(h.told) == 0) != c.own {
				t.Errorf("without config.project: told %q, want none: %v", h.told, c.own)
			}
			h = &heard{}
			plugintest.Reads(h, []byte(declared), configs, c.steps)
			if len(h.told) != 0 {
				t.Errorf("with config.project: told %q", h.told)
			}
		})
	}
}

// TestReadsOfAManifestNotRead: a manifest that is not JSON fails the test, and one with no tool has no built file.
// Risk: the check is green because it read nothing.
func TestReadsOfAManifestNotRead(t *testing.T) {
	t.Parallel()
	for _, manifest := range []string{"", "{", `{"config":{}}`} {
		h := &heard{}
		plugintest.Reads(h, []byte(manifest), nil, []wire.Step{{Read: &wire.Read{Glob: ".gragas/presets//a.json"}}})
		if len(h.told) != 1 {
			t.Errorf("%q: told %q", manifest, h.told)
		}
	}
}
