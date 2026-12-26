package plugin

import (
	"slices"
	"strings"

	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// Nested is, for the folder of each package, the folders below it that are packages of their own, none of them below
// another of them. A file belongs to its deepest package and to that one alone, so what a package writes holds in its
// folder without these.
func Nested(packages []wire.BuildPackage) map[string][]string {
	folders := make([]string, 0, len(packages))
	for _, p := range packages {
		folders = append(folders, p.Folder)
	}
	slices.Sort(folders)
	folders = slices.Compact(folders)
	out := make(map[string][]string, len(folders))
	for _, above := range folders {
		var below []string
		for _, folder := range folders {
			// sorted, so a folder's own parent is met before it
			if inside(folder, above) && !slices.ContainsFunc(below, func(b string) bool { return inside(folder, b) }) {
				below = append(below, folder)
			}
		}
		out[above] = below
	}
	return out
}

// inside says whether folder is below above, where "" is the root.
func inside(folder, above string) bool {
	return folder != above && (above == "" || strings.HasPrefix(folder, above+"/"))
}
