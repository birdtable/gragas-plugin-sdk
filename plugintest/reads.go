package plugintest

import (
	"encoding/json"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// Reads fails the test for each read step of steps that asks for another file of the project, where manifest does
// not say config.project: true. gragas refuses such a read, and whoever approves the plugin is shown the member.
//
// configs are those the plan was asked with. Without the member a step reads one of them by its whole path, or a built
// file of the tool by its whole path below .gragas/presets/<tool>/: no pattern, and no read of names.
//
// Where the request holds several configs, Reads lets a step read any of them. gragas closes a read around one, so it
// may still refuse a plan that passes here.
func Reads(t testing.TB, manifest []byte, configs []wire.Config, steps []wire.Step) {
	t.Helper()
	var m struct {
		Tool   string `json:"tool"`
		Config struct {
			Project bool `json:"project"`
		} `json:"config"`
	}
	if err := json.Unmarshal(manifest, &m); err != nil {
		t.Fatalf("the manifest is not read: %v", err)
		return
	}
	if m.Config.Project {
		return
	}
	for i, s := range steps {
		if s.Read == nil || ownRead(*s.Read, m.Tool, configs) {
			continue
		}
		t.Errorf("step %d reads %q, another file of the project, and the manifest does not say config.project: true", i, s.Read.Glob)
	}
}

// ownRead is whether r reads one of configs or a built file of tool, and nothing else.
func ownRead(r wire.Read, tool string, configs []wire.Config) bool {
	if r.Names || strings.ContainsAny(r.Glob, "*?") {
		return false
	}
	if slices.ContainsFunc(configs, func(c wire.Config) bool { return c.Path == r.Glob }) {
		return true
	}
	below, built := strings.CutPrefix(r.Glob, ".gragas/presets/"+tool+"/")
	if tool == "" || !built || !fs.ValidPath(below) || strings.ContainsRune(below, '\\') {
		return false
	}
	// No step of the path is a folder gragas or git keeps for itself.
	return !slices.ContainsFunc(strings.Split(below, "/"), func(step string) bool {
		step = strings.TrimRight(step, ". ")
		return strings.EqualFold(step, ".gragas") || strings.EqualFold(step, ".git")
	})
}
