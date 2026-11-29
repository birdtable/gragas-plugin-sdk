package plugin

import (
	"fmt"
	"strings"

	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// RefuseUnsafePath refuses the config path at index i of a request when the plan would place a file at it outside
// its scratch folder: an empty path, an absolute path, a backslash, a NUL, or a segment that is empty, . or .. .
// The refusal's pointer is /config/<i>/path, so gragas can say which file of the project it was. A plugin with a
// rule of its own for a config path checks it after this one, for the same index.
func RefuseUnsafePath(i int, path string) error {
	bad := path == "" || strings.HasPrefix(path, "/") || strings.ContainsAny(path, "\\\x00")
	for _, seg := range strings.Split(path, "/") {
		bad = bad || seg == "" || seg == "." || seg == ".."
	}
	if bad {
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
