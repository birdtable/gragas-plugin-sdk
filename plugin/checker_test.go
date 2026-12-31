package plugin_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// keeps is the sample plugin, noting the checker of the first entry a build or a comparison is given.
type keeps struct {
	tidy
	got *wire.Checker
}

func (k *keeps) Build(q wire.BuildRequest) (wire.BuildResponse, error) {
	k.got = q.Packages[0].Entries[0].Checker
	return wire.BuildResponse{}, &wire.Error{Code: wire.CodeUnsupported, Message: "kept"}
}

func (k *keeps) Compare(q wire.CompareRequest) (wire.CompareResponse, error) {
	k.got = q.Packages[0].Entries[0].Checker
	return wire.CompareResponse{}, &wire.Error{Code: wire.CodeUnsupported, Message: "kept"}
}

// checked are the requests that carry entries, each with one whose checker member is member.
func checked(member string) map[string]string {
	entry := `{"key":"rulebook/x","target":"source","severity":"error","trial":false,"rules":["a"],"files":["**"],"exempt":[],` + member + `}`
	return map[string]string{
		"build":   req("build", bld("", entry)),
		"compare": req("compare", `{"tool_version":"1.2.3","packages":[{"folder":"","tags":[],"entries":[`+entry+`]}],"built":[],"own":[],"results":[]}`),
	}
}

func checkerOf(pkg, folder string) string {
	b, _ := json.Marshal(wire.Checker{Package: pkg, Folder: folder})
	return `"checker":` + string(b)
}

func TestAnEntrysCheckerReachesThePlugin(t *testing.T) {
	longest := strings.Repeat("a", 214)
	deepest := strings.Repeat("a/", 511) + "ab"
	for name, c := range map[string]wire.Checker{
		"a name":              {Package: "gragas-rulebook", Folder: "checkers/eslint-plugin"},
		"a scoped name":       {Package: "@acme/rule.book_2", Folder: "A/b.c/_d/...x"},
		"the longest of both": {Package: longest, Folder: deepest},
	} {
		for op, request := range checked(checkerOf(c.Package, c.Folder)) {
			k := &keeps{}
			_, _, e := call(t, k, request)
			if e == nil || e.Message != "kept" || k.got == nil || *k.got != c {
				t.Errorf("%s, %s: answered %+v, the plugin got %+v", name, op, e, k.got)
			}
		}
	}
}

func TestACheckerThatCouldNameOtherCodeIsABug(t *testing.T) {
	const at = "/packages/0/entries/0/checker"
	rows := map[string]struct{ member, at string }{
		"null":              {`"checker":null`, at},
		"a text":            {`"checker":"x"`, "/body"},
		"empty":             {`"checker":{}`, at},
		"no folder":         {`"checker":{"package":"a"}`, at},
		"no package":        {`"checker":{"folder":"a"}`, at},
		"another member":    {`"checker":{"package":"a","folder":"b","entry":"c"}`, at},
		"another casing":    {`"checker":{"Package":"a","folder":"b"}`, at},
		"the member's name": {`"Checker":{"package":"..","folder":"b"}`, at + "/package"},
	}
	for name, pkg := range map[string]string{
		"empty": "", "a capital": "Rulebook", "a leading dot": ".bin", "a leading dash": "-x", "two steps": "a/b",
		"a scope alone": "@a", "three steps": "@a/b/c", "a scope that starts with a dot": "@.a/b", "a percent": "a%2e",
		"a query": "a?b", "a hash": "a#b", "a backslash": `a\b`, "a colon": "node:fs", "a space": "a b", "a quote": `a"b`,
		"the installed folder": "node_modules", "that as a scope": "@node_modules/a", "that in a scope": "@a/node_modules",
		"too long": strings.Repeat("a", 215), "not ASCII": "é",
	} {
		rows["package, "+name] = struct{ member, at string }{checkerOf(pkg, "a"), at + "/package"}
	}
	for name, folder := range map[string]string{
		"empty": "", "a leading slash": "/a", "a trailing slash": "a/", "an empty step": "a//b", "a dot": "a/./b",
		"two dots": "a/../b", "two dots alone": "..", "a percent": "%2e%2e", "a query": "a?b", "a hash": "a#b",
		"a backslash": `a\b`, "an at": "@a", "a colon": "a:b", "a line end": "a\nb", "a quote": `a'b`, "not ASCII": "é",
		"the installed folder": "a/node_modules/b", "that in capitals": "NODE_Modules", "too long": strings.Repeat("a/", 511) + "abc",
	} {
		rows["folder, "+name] = struct{ member, at string }{checkerOf("a", folder), at + "/folder"}
	}
	for name, row := range rows {
		for op, request := range checked(row.member) {
			k := &keeps{}
			_, _, e := call(t, k, request)
			if e == nil || e.Code != wire.CodeBug || e.Path != row.at || k.got != nil {
				t.Errorf("%s, %s: answered %+v, want a bug at %s", name, op, e, row.at)
			}
		}
	}
}
