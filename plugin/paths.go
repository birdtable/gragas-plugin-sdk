package plugin

import (
	"fmt"
	"io/fs"
	"strings"

	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// RefuseUnsafePath refuses the config path at index i of a request when the plan would place a file at it outside
// its scratch folder: a path io/fs.ValidPath does not take (empty, absolute, not UTF-8, or a segment that is empty,
// . or ..), ".", a backslash or a NUL.
// The refusal's pointer is /config/<i>/path, so gragas can say which file of the project it was. A plugin with a
// rule of its own for a config path checks it after this one, for the same index.
func RefuseUnsafePath(i int, path string) error {
	// ValidPath takes ".", which is the folder itself and no file of it.
	if path == "." || !fs.ValidPath(path) || strings.ContainsAny(path, "\\\x00") {
		return Refusedf(fmt.Sprintf("/config/%d/path", i), "the config path %q is not a plain relative path inside the project", path)
	}
	return nil
}

// RefuseUnsafePaths is RefuseUnsafePath over every config of a request, in order: the first refusal, or nil.
func RefuseUnsafePaths(config []wire.Config) error {
	for i, c := range config {
		if err := RefuseUnsafePath(i, c.Path); err != nil {
			return err
		}
	}
	return nil
}
