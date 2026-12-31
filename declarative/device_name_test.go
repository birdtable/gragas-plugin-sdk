package declarative_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// TestAKeyThatIsADeviceNameIsNotWrittenAndIsSaid: where a tool keeps one file for each entry, a key whose file name
// Windows keeps for a device is left out on every system and said under each of its rules, and the other entries are
// written as if it were not there. The answer is served. Planted failure: the whole build ends as a bug of the plugin,
// and no rule is named.
func TestAKeyThatIsADeviceNameIsNotWrittenAndIsSaid(t *testing.T) {
	t.Parallel()
	p := newPlugin(t, "testdata/adapters/ast-grep/1.1.0.yaml")
	build := func(keys ...string) wire.BuildResponse {
		var entries []string
		for _, k := range keys {
			entries = append(entries, `{"key":"`+k+`","target":"source","trial":false,"severity":"error","value":{"pattern":"x"},"rules":["go.a.1","go.b.1"],"files":[],"exempt":[]}`)
		}
		body := `{"tool_version":"0.40.0","version_from":"manifest","mark":"m","inputs":[],"places":{},"packages":[{"folder":"","tags":[],"entries":[` + strings.Join(entries, ",") + `]}],"own":[],"left_out":[],"level":[],"changed":[],"shown":[]}`
		var out bytes.Buffer
		if code := plugin.ServeIO(strings.NewReader(`{"contract":4,"features":[],"op":"build","body":`+body+`}`), &out, p); code != 0 {
			t.Fatalf("exit %d", code)
		}
		var resp struct {
			OK    wire.BuildResponse `json:"ok"`
			Error *wire.Error        `json:"error"`
		}
		if err := json.Unmarshal(out.Bytes(), &resp); err != nil || resp.Error != nil {
			t.Fatalf("%q: answered %s", keys, out.String())
		}
		return resp.OK
	}
	written := []string{"com10", "console", "null", "plain"}
	refused := []string{"LPT9", "NUL", "aux.x", "com1", "con", "prn"}
	got, without := build(slices.Concat(refused, written)...), build(written...)
	if !reflect.DeepEqual(got.Files, without.Files) || len(got.Files) != len(written)+1 {
		t.Errorf("files = %+v, want those of a build without %q", got.Files, refused)
	}
	said := map[string][]string{}
	for _, n := range got.NotDone {
		for _, k := range refused {
			if strings.Contains(n.Why, " source "+k+" is not written: ") && n.What == "the entry" {
				said[k] = append(said[k], n.Rule)
			}
		}
	}
	for _, k := range refused {
		if want := []string{"go.a.1", "go.b.1"}; !reflect.DeepEqual(said[k], want) {
			t.Errorf("%s: said under %q, want %q: %+v", k, said[k], want, got.NotDone)
		}
	}
	if len(got.NotDone) != 2*len(refused) {
		t.Errorf("not done = %+v, want the refused keys alone", got.NotDone)
	}
}
