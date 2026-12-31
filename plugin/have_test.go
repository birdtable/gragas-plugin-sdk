package plugin_test

import (
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// TestLastRunIsTheLastResultOfARun: a read after it is not a run, and have with no run has none.
// Risk: a plugin reads an earlier round's output, or a file's text as the tool's.
func TestLastRunIsTheLastResultOfARun(t *testing.T) {
	t.Parallel()
	have := []wire.Result{{Kind: wire.KindRun, Step: 0}, {Kind: wire.KindRun, Step: 1}, {Kind: wire.KindRead, Step: 2}}
	if i, run := plugin.LastRun(have); i != 1 || run != &have[1] {
		t.Errorf("LastRun = %d, %v, want 1 and the second result", i, run)
	}
	if i, run := plugin.LastRun(have[2:]); i != -1 || run != nil {
		t.Errorf("LastRun with no run = %d, %v, want -1 and nil", i, run)
	}
}

// TestGivenIsFalseForNothingAndForNull.
// Risk: a plugin takes a setting the config holds as null for one that is set.
func TestGivenIsFalseForNothingAndForNull(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]bool{"": false, " ": false, "null": false, " null\n": false, "0": true, "false": true, `""`: true, "{}": true} {
		if got := plugin.Given(wire.Value(value)); got != want {
			t.Errorf("Given(%q) = %v, want %v", value, got, want)
		}
	}
}
