package plugin_test

import (
	"reflect"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

func TestNestedIsThePackagesDirectlyBelowEach(t *testing.T) {
	t.Parallel()
	of := func(folders ...string) []wire.BuildPackage {
		var out []wire.BuildPackage
		for _, f := range folders {
			out = append(out, wire.BuildPackage{Folder: f})
		}
		return out
	}
	for name, row := range map[string]struct {
		in   []wire.BuildPackage
		want map[string][]string
	}{
		"three levels": {of("a/b", "", "a"), map[string][]string{"": {"a"}, "a": {"a/b"}, "a/b": nil}},
		"names that only begin alike": {of("apps/web", "apps/web-admin", "apps/web/x"), map[string][]string{
			"apps/web": {"apps/web/x"}, "apps/web-admin": nil, "apps/web/x": nil,
		}},
		"a sibling sorts between a folder and what is below it": {of("", "a", "a-b", "a/c"), map[string][]string{
			"": {"a", "a-b"}, "a": {"a/c"}, "a-b": nil, "a/c": nil,
		}},
	} {
		if got := plugin.Nested(row.in); !reflect.DeepEqual(got, row.want) {
			t.Errorf("%s: %v, want %v", name, got, row.want)
		}
	}
}
