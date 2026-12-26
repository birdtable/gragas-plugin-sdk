package declarative_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/birdtable/go-files/jsonmerge"

	"github.com/birdtable/gragas-plugin-sdk/declarative"
)

// mergeFile is a file of testdata/merge.
func mergeFile(t *testing.T, name string) []byte {
	t.Helper()
	return read(t, filepath.Join("testdata", "merge", name))
}

func mergeOf(t *testing.T, preset, project string, listKeys map[string]string) string {
	t.Helper()
	out, err := declarative.Merge(mergeFile(t, preset), mergeFile(t, project), listKeys)
	if err != nil {
		t.Fatalf("Merge(%s, %s): %v", preset, project, err)
	}
	return string(out)
}

func TestObjectsMergeByKeyKeepingThePresetsOrderAndTheProjectWins(t *testing.T) {
	got := mergeOf(t, "objects/preset.json", "objects/project.json", nil)
	if want := string(mergeFile(t, "objects/merged.golden")); got != want {
		t.Fatalf("merged:\n%s\nwant:\n%s", got, want)
	}
}

func TestAListTheCallerNamesMergesByItsKey(t *testing.T) {
	got := mergeOf(t, "keyed/preset.json", "keyed/project.json", map[string]string{"/rules": "id"})
	if want := string(mergeFile(t, "keyed/merged.golden")); got != want {
		t.Fatalf("merged:\n%s\nwant:\n%s", got, want)
	}
}

func TestAListNoOneNamedIsTheProjectsWhole(t *testing.T) {
	out, err := declarative.Merge([]byte(`{"a":[1,2]}`), []byte(`{"a":[3]}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(out), "{\"a\":[3]}\n"; got != want {
		t.Fatalf("merged %q, want %q", got, want)
	}
}

func TestASecondMergeAfterAnUpgradeKeepsTheProjectsLinesOnTheNewPreset(t *testing.T) {
	first := mergeOf(t, "upgrade/preset.json", "upgrade/project.json", nil)
	if want := string(mergeFile(t, "upgrade/merged.golden")); first != want {
		t.Fatalf("first merge:\n%s\nwant:\n%s", first, want)
	}
	next := mergeOf(t, "upgrade/preset-next.json", "upgrade/project.json", nil)
	if want := string(mergeFile(t, "upgrade/merged-next.golden")); next != want {
		t.Fatalf("merge after the upgrade:\n%s\nwant:\n%s", next, want)
	}
	again, err := declarative.Merge([]byte(first), mergeFile(t, "upgrade/project.json"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != first {
		t.Fatalf("merging the project again changed the file:\n%s\nwant:\n%s", again, first)
	}
}

func TestAValueThatWeakensARuleShowsInTheOutput(t *testing.T) {
	got := mergeOf(t, "weaken/preset.json", "weaken/project.json", nil)
	if want := string(mergeFile(t, "weaken/merged.golden")); got != want {
		t.Fatalf("merged:\n%s\nwant:\n%s", got, want)
	}
}

func TestMergeRefusesWhatJsonmergeRefuses(t *testing.T) {
	cases := []struct {
		name            string
		preset, project string
		listKeys        map[string]string
		want            error
	}{
		{"a name twice", `{"a":1,"a":2}`, `{}`, nil, jsonmerge.ErrDuplicateName},
		{"not one value", `{} {}`, `{}`, nil, jsonmerge.ErrNotOneValue},
		{"a clash of kinds", `{"a":{}}`, `{"a":1}`, nil, jsonmerge.ErrKindClash},
		{"a key twice", `{"a":[{"id":"x"},{"id":"x"}]}`, `{}`, map[string]string{"/a": "id"}, jsonmerge.ErrDuplicateKey},
	}
	for _, c := range cases {
		_, err := declarative.Merge([]byte(c.preset), []byte(c.project), c.listKeys)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
	}
}
