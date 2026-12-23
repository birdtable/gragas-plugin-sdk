package declarative

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/birdtable/go-files/jsonmerge"

	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// Merge answers base with project merged into it, as compact JSON ended by a newline. It is a call to
// go-files's jsonmerge and holds no merge logic of its own; what it promises is that package's contract:
//   - objects merge member by member, the preset's order is kept, and what the project adds follows;
//   - a list that listKeys names, by its RFC 6901 pointer (each list index written *), merges element by element
//     on the member listKeys maps it to, such as "id"; every other list is the project's, whole;
//   - the project wins at every scalar, whether it weakens a rule or not, and a null never deletes a member;
//   - an input that is not one JSON value, a name twice in an object, a keyed place that is not a list, an
//     element without its string key, a key twice in a list and a clash of kinds are refused, each naming the
//     input and the place.
func Merge(base, project []byte, listKeys map[string]string) ([]byte, error) {
	return jsonmerge.Merge(base, project, listKeys)
}

// mergeable is a file of a preset that the merge reads: a JSON file, by its name.
func mergeable(path string) bool { return strings.HasSuffix(path, ".json") }

// Merge merges the project's own file into the preset's file of the same path, for each JSON file of the preset
// as shipped. A path the project holds that the preset does not is merged into an empty object, so the project's
// own lines are written as the preset would write them. A preset with no JSON file has nothing to merge, and
// Merged says false.
//
// It writes no entry: a request with entries is refused at the first, never merged without them. A plugin that
// writes them puts each into the preset's file, in the place of the entry of its key, and calls this with none.
func (p *Plugin) Merge(r wire.MergeRequest) (wire.MergeResponse, error) {
	if len(r.Entries) > 0 {
		return wire.MergeResponse{}, plugin.Refusedf("/entries/0", "this plugin writes no entry into a merged file: %s", r.Entries[0].Key)
	}
	var presets []int
	for i, f := range r.Preset {
		if mergeable(f.Path) {
			presets = append(presets, i)
		}
	}
	if len(presets) == 0 {
		return wire.MergeResponse{}, nil
	}
	project := map[string]int{}
	for i, f := range r.Project {
		if _, dup := project[f.Path]; dup {
			return wire.MergeResponse{}, plugin.Refusedf(fmt.Sprintf("/project/%d", i), "the project holds %s twice", f.Path)
		}
		project[f.Path] = i
	}
	resp := wire.MergeResponse{Merged: true}
	seen := map[string]bool{}
	for _, i := range presets {
		f := r.Preset[i]
		if seen[f.Path] {
			return wire.MergeResponse{}, plugin.Refusedf(fmt.Sprintf("/preset/%d", i), "the preset holds %s twice", f.Path)
		}
		seen[f.Path] = true
		theirs := []byte("{}")
		at := fmt.Sprintf("/preset/%d", i)
		if j, ok := project[f.Path]; ok {
			theirs, at = r.Project[j].Data.Data, fmt.Sprintf("/project/%d", j)
		}
		out, err := Merge(f.Data.Data, theirs, nil)
		if err != nil {
			return wire.MergeResponse{}, refusal(at, err)
		}
		resp.Files = append(resp.Files, wire.PresetFile{Path: f.Path, Text: string(out)})
	}
	for j, f := range r.Project {
		if seen[f.Path] || !mergeable(f.Path) {
			continue
		}
		out, err := Merge([]byte("{}"), f.Data.Data, nil)
		if err != nil {
			return wire.MergeResponse{}, refusal(fmt.Sprintf("/project/%d", j), err)
		}
		resp.Files = append(resp.Files, wire.PresetFile{Path: f.Path, Text: string(out)})
	}
	slices.SortFunc(resp.Files, func(a, b wire.PresetFile) int { return strings.Compare(a.Path, b.Path) })
	return resp, nil
}

// refusal is the plugin's refusal of the file at where, in jsonmerge's words.
func refusal(where string, err error) error {
	var e *jsonmerge.Error
	if errors.As(err, &e) {
		return plugin.Refusedf(where, "%s", e.Error())
	}
	return plugin.Refusedf(where, "%v", err)
}
