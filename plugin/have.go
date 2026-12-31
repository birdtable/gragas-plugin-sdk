package plugin

import (
	"strings"

	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// LastRun is the last result of a run in have, which the plan's last step of a run gave, and its index in have; -1
// and nil where have holds none.
func LastRun(have []wire.Result) (int, *wire.Result) {
	for i := len(have) - 1; i >= 0; i-- {
		if have[i].Kind == wire.KindRun {
			return i, &have[i]
		}
	}
	return -1, nil
}

// Given says whether v holds something: it is neither absent nor null.
func Given(v wire.Value) bool {
	t := strings.TrimSpace(string(v))
	return t != "" && t != "null"
}
