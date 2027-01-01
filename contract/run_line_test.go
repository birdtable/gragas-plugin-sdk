package contract_test

import (
	"slices"
	"testing"
)

// TestARunLineMemberAndItsWordAreJudgedBySchemaAlone: the SDK judges wiring by the manifest schema and nothing
// else, so run_line_config gets the answers run_line_shown gets. The member with its word is taken, so is either
// one without the other (the opener refuses those), and the member's placeholder in another line is refused.
func TestARunLineMemberAndItsWordAreJudgedBySchemaAlone(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ member, word, hole string }{
		{"run_line_shown", "run-line-shown", "{shown}"},
		{"run_line_config", "run-line-config", "{config}"},
	} {
		t.Run(c.member, func(t *testing.T) {
			t.Parallel()
			v := manifestValidator(t)
			line := "go tool {tool} -c " + c.hole
			with := func(member, word bool, other string) []byte {
				return mutate(t, "go-tool.json", func(m map[string]any) {
					wiring := m["wiring"].(map[string]any)
					wiring["run_line"] = "go tool {tool}"
					if member {
						wiring[c.member] = line
					}
					if other != "" {
						wiring[other] = line
					}
					if word {
						needs, _ := m["needs"].([]any)
						m["needs"] = append(slices.Clone(needs), c.word)
					}
				})
			}
			for name, doc := range map[string][]byte{
				"the member and its word": with(true, true, ""),
				"the member alone":        with(true, false, ""),
				"the word alone":          with(false, true, ""),
			} {
				if faults := faultsOf(t, v, doc); len(faults) != 0 {
					t.Errorf("%s: refused: %v", name, faults)
				}
			}
			for _, other := range []string{"run_line", "run_line_all"} {
				wantRefused(t, v, with(true, true, other), "/wiring/"+other)
			}
		})
	}
}
