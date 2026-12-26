package plugin_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// TestEverySavedCaseOfTheContractIsReadAndAnsweredAsSaved: each saved request of gragas's contract cases is read by
// Serve, and a plugin that answers what the case holds gets the saved answer out, member for member. A case the SDK
// cannot read or cannot write is red by its name.
// Each request is its saved op and body under this contract's envelope: the older cases name contract 2, and gragas,
// whose cases these are, reads the body alone.
// Risk: the SDK refuses a request the engine sends, or drops a member of an answer the engine reads.
func TestEverySavedCaseOfTheContractIsReadAndAnsweredAsSaved(t *testing.T) {
	t.Parallel()
	dirs, err := filepath.Glob(filepath.Join("testdata", "cases", "[0-9]*"))
	if err != nil || len(dirs) != 34 {
		t.Fatalf("%d cases, %v; want 34", len(dirs), err)
	}
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			read := func(name string) []byte {
				b, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				return b
			}
			var saved struct {
				OK    json.RawMessage `json:"ok"`
				Error *wire.Error     `json:"error"`
			}
			want := read("response.json")
			if err := json.Unmarshal(want, &saved); err != nil {
				t.Fatal(err)
			}
			var request wire.Request
			if err := json.Unmarshal(read("request.json"), &request); err != nil {
				t.Fatal(err)
			}
			out, _, _ := call(t, replay{t: t, ok: saved.OK, err: saved.Error}, req(string(request.Op), string(request.Body)))
			var g, w any
			if err := json.Unmarshal(out, &g); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(want, &w); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(g, w) {
				t.Errorf("answered %s, saved %s", out, want)
			}
		})
	}
}

// replay answers every operation with the saved answer.
type replay struct {
	t   *testing.T
	ok  json.RawMessage
	err *wire.Error
}

func saved[T any](p replay) (T, error) {
	var r T
	if p.err != nil {
		return r, p.err
	}
	if err := json.Unmarshal(p.ok, &r); err != nil {
		p.t.Errorf("the saved answer does not read: %v", err)
	}
	return r, nil
}

var _ plugin.Plugin = replay{}

func (p replay) Plan(wire.PlanRequest) (wire.PlanResponse, error) { return saved[wire.PlanResponse](p) }

func (p replay) Entries(wire.EntriesRequest) (wire.EntriesResponse, error) {
	return saved[wire.EntriesResponse](p)
}

func (p replay) Findings(wire.FindingsRequest) (wire.FindingsResponse, error) {
	return saved[wire.FindingsResponse](p)
}

func (p replay) Rank(wire.RankRequest) (wire.RankResponse, error) { return saved[wire.RankResponse](p) }

func (p replay) Build(wire.BuildRequest) (wire.BuildResponse, error) {
	return saved[wire.BuildResponse](p)
}

func (p replay) Compare(wire.CompareRequest) (wire.CompareResponse, error) {
	return saved[wire.CompareResponse](p)
}

func (p replay) Report(wire.ReportRequest) (wire.ReportResponse, error) {
	return saved[wire.ReportResponse](p)
}

func (p replay) Comments(wire.CommentsRequest) (wire.CommentsResponse, error) {
	return saved[wire.CommentsResponse](p)
}
