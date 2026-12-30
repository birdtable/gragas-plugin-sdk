package plugin_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// gives answers build, compare, report and comments with what it is handed.
type gives struct {
	plugin.Unsupported
	build    wire.BuildResponse
	compare  wire.CompareResponse
	report   wire.ReportResponse
	comments wire.CommentsResponse
}

func (g gives) Build(wire.BuildRequest) (wire.BuildResponse, error)       { return g.build, nil }
func (g gives) Compare(wire.CompareRequest) (wire.CompareResponse, error) { return g.compare, nil }
func (g gives) Report(wire.ReportRequest) (wire.ReportResponse, error)    { return g.report, nil }
func (g gives) Comments(wire.CommentsRequest) (wire.CommentsResponse, error) {
	return g.comments, nil
}

// TestEveryCapOfAnAnswerIsHeld: what the schema refuses in an answer is a bug that names where it stands.
func TestEveryCapOfAnAnswerIsHeld(t *testing.T) {
	t.Parallel()
	long := func(n int) string { return strings.Repeat("a", n) }
	many := func(n int) []string { return slices.Repeat([]string{"a"}, n) }
	file := wire.BuiltFile{Path: "a", Text: "x\n", Role: wire.RoleBuilt}
	build := func(edit func(*wire.BuildResponse)) gives {
		r := wire.BuildResponse{Files: []wire.BuiltFile{file},
			Requires: []wire.Requirement{{Name: "n", Rules: []string{"r"}}},
			Lines:    []wire.AddLine{{File: "f", Form: "list", Target: "t"}},
			NotDone:  []wire.NotDone{{Rule: "r", What: "w", Why: "y"}}}
		edit(&r)
		return gives{build: r}
	}
	compare := func(edit func(*wire.CompareResponse)) gives {
		r := wire.CompareResponse{Lines: []wire.CompareLine{{File: "f", Rule: "r", Verdict: wire.VerdictExtra}},
			Missing: []wire.MissingRule{{Rule: "r"}}, Unread: []wire.Unread{{File: "f", Why: "y"}},
			Unseen: []wire.Unread{{File: "f", Why: "y"}}}
		edit(&r)
		return gives{compare: r}
	}
	count := func(edit func(*wire.RuleCount)) gives {
		c := wire.RuleCount{Rule: "r", Path: "p", Count: 1}
		edit(&c)
		return gives{report: wire.ReportResponse{Counts: []wire.RuleCount{c}}}
	}
	comment := func(edit func(*wire.Comment)) gives {
		c := wire.Comment{Path: "p"}
		edit(&c)
		return gives{comments: wire.CommentsResponse{Comments: []wire.Comment{c}}}
	}
	requests := map[string]string{
		"build":    req("build", bld("", ``)),
		"compare":  req("compare", `{"tool_version":"1.2.3","packages":[],"built":[],"own":[],"results":[]}`),
		"report":   req("report", `{"tool_version":"1.2.3","report":{"path":"r","data":{"text":""}},"root":"/p","packages":[]}`),
		"comments": req("comments", `{"tool_version":"1.2.3","files":[]}`),
	}
	for name, c := range map[string]struct {
		op   string
		impl gives
		at   string
	}{
		"a build as it is":   {"build", build(func(*wire.BuildResponse) {}), ""},
		"no what":            {"build", build(func(r *wire.BuildResponse) { r.NotDone[0].What = "" }), "/not_done/0/what"},
		"no why":             {"build", build(func(r *wire.BuildResponse) { r.NotDone[0].Why = "" }), "/not_done/0/why"},
		"a long rule":        {"build", build(func(r *wire.BuildResponse) { r.NotDone[0].Rule = long(129) }), "/not_done/0/rule"},
		"many folders":       {"build", build(func(r *wire.BuildResponse) { r.NotDone[0].Folders = many(10001) }), "/not_done/0/folders"},
		"a long folder":      {"build", build(func(r *wire.BuildResponse) { r.NotDone[0].Folders = []string{long(4097)} }), "/not_done/0/folders"},
		"a long name":        {"build", build(func(r *wire.BuildResponse) { r.Requires[0].Name = long(257) }), "/requires/0/name"},
		"many rules":         {"build", build(func(r *wire.BuildResponse) { r.Requires[0].Rules = many(4097) }), "/requires/0/rules"},
		"a long rule needed": {"build", build(func(r *wire.BuildResponse) { r.Requires[0].Rules = []string{long(129)} }), "/requires/0/rules"},
		"a long at":          {"build", build(func(r *wire.BuildResponse) { r.Lines[0].At = long(1025) }), "/lines/0/at"},
		"a long line folder": {"build", build(func(r *wire.BuildResponse) { r.Lines[0].Folder = long(4097) }), "/lines/0/folder"},
		"no target":          {"build", build(func(r *wire.BuildResponse) { r.Lines[0].Target = "" }), "/lines/0/target"},
		"a long target":      {"build", build(func(r *wire.BuildResponse) { r.Lines[0].Target = long(4097) }), "/lines/0/target"},
		"an absolute file":   {"build", build(func(r *wire.BuildResponse) { r.Files[0].Path = "/a" }), "/files/0/path"},
		"a file above":       {"build", build(func(r *wire.BuildResponse) { r.Files[0].Path = "b/../../a" }), "/files/0/path"},
		"a long file folder": {"build", build(func(r *wire.BuildResponse) { r.Files[0].Folder = long(4097) }), "/files/0/folder"},
		"an absolute line":   {"build", build(func(r *wire.BuildResponse) { r.Lines[0].File = "/a" }), "/lines/0/file"},

		"a comparison as it is": {"compare", compare(func(*wire.CompareResponse) {}), ""},
		"a long line rule":      {"compare", compare(func(r *wire.CompareResponse) { r.Lines[0].Rule = long(129) }), "/lines/0/rule"},
		"a line too far":        {"compare", compare(func(r *wire.CompareResponse) { r.Lines[0].EndLine = 100000001 }), "/lines/0"},
		"many line folders":     {"compare", compare(func(r *wire.CompareResponse) { r.Lines[0].Folders = many(10001) }), "/lines/0/folders"},
		"no missing rule":       {"compare", compare(func(r *wire.CompareResponse) { r.Missing[0].Rule = "" }), "/missing/0/rule"},
		"a long missing":        {"compare", compare(func(r *wire.CompareResponse) { r.Missing[0].Folders = []string{long(4097)} }), "/missing/0/folders"},
		"an unread above":       {"compare", compare(func(r *wire.CompareResponse) { r.Unread[0].File = "../a" }), "/unread/0/file"},
		"an unseen above":       {"compare", compare(func(r *wire.CompareResponse) { r.Unseen[0].File = "../a" }), "/unseen/0/file"},

		"a count as it is":    {"report", count(func(*wire.RuleCount) {}), ""},
		"a long counted rule": {"report", count(func(c *wire.RuleCount) { c.Rule = long(129) }), "/counts/0"},
		"a count too high":    {"report", count(func(c *wire.RuleCount) { c.Count = 100000001 }), "/counts/0"},

		"a comment as it is": {"comments", comment(func(*wire.Comment) {}), ""},
		"a comment too far":  {"comments", comment(func(c *wire.Comment) { c.Line = 100000001 }), "/comments/0"},
		"many keys":          {"comments", comment(func(c *wire.Comment) { c.Keys = many(1025) }), "/comments/0/keys"},
		"a long key":         {"comments", comment(func(c *wire.Comment) { c.Keys = []string{long(513)} }), "/comments/0/keys"},
		"many comment rules": {"comments", comment(func(c *wire.Comment) { c.Rules = many(4097) }), "/comments/0/rules"},
	} {
		out, _, e := call(t, c.impl, requests[c.op])
		switch {
		case c.at == "":
			if e != nil {
				t.Errorf("%s: answered %s, want ok", name, out)
			}
		case e == nil || e.Code != wire.CodeBug || e.Path != c.at:
			t.Errorf("%s: answered %.300s, want a bug at %s", name, out, c.at)
		}
	}

	over := compare(func(r *wire.CompareResponse) { r.Unseen = slices.Repeat(r.Unseen, 10001) })
	if out, _, e := call(t, over, requests["compare"]); e == nil || e.Code != wire.CodeBug {
		t.Errorf("10001 unseen: answered %.300s, want a bug", out)
	}
	// unseen is sorted by file, and left off the answer where there is none
	two := compare(func(r *wire.CompareResponse) { r.Unseen = []wire.Unread{{File: "b", Why: "y"}, {File: "a"}} })
	if out, _, e := call(t, two, requests["compare"]); e != nil || !strings.Contains(string(out), `"unseen":[{"file":"a","why":"not seen"},{"file":"b","why":"y"}]`) {
		t.Errorf("two unseen: answered %.300s, want them by file, the empty why filled", out)
	}
	none := compare(func(r *wire.CompareResponse) { r.Unseen = []wire.Unread{} })
	if out, _, e := call(t, none, requests["compare"]); e != nil || strings.Contains(string(out), "unseen") {
		t.Errorf("no unseen: answered %.300s, want the member left off", out)
	}

	// two unknown keys over the cap stay two
	out, _, e := call(t, gives{report: wire.ReportResponse{Unknown: []string{long(600) + "x", long(600) + "y"}}}, requests["report"])
	if e != nil || strings.Count(string(out), long(400)) != 2 {
		t.Errorf("two long unknown keys: answered %.200s, want both", out)
	}
}

// TestADecisionWithoutAMemberTheSchemaWantsIsRefused: the items of left_out, level, changed and shown are held to
// their required members.
func TestADecisionWithoutAMemberTheSchemaWantsIsRefused(t *testing.T) {
	t.Parallel()
	change := `{"rule":"r","key":"k","target":"source","value":null,"folders":[]}`
	for name, c := range map[string]struct {
		list, item, at string
	}{
		"left out whole":          {"left_out", `{"rule":"r","folders":[],"until":""}`, ""},
		"left out with no until":  {"left_out", `{"rule":"r","folders":[]}`, "/left_out/0/until"},
		"a level with no rule":    {"level", `{"level":"warn","folders":[]}`, "/level/0/rule"},
		"a level with no folders": {"level", `{"rule":"r","level":"warn"}`, "/level/0/folders"},
		"a change whole":          {"changed", change, ""},
		"a change with no value":  {"changed", `{"rule":"r","key":"k","target":"source","folders":[]}`, "/changed/0/value"},
		"a shown with no key":     {"shown", `{"rule":"r","target":"source","value":1,"folders":[]}`, "/shown/0/key"},
	} {
		body := strings.Replace(bld("", ``), `"`+c.list+`":[]`, `"`+c.list+`":[`+c.item+`]`, 1)
		out, _, e := call(t, gives{build: wire.BuildResponse{Files: []wire.BuiltFile{{Path: "a", Role: wire.RoleBuilt}}}}, req("build", body))
		switch {
		case c.at == "":
			if e != nil {
				t.Errorf("%s: answered %s, want ok", name, out)
			}
		case e == nil || e.Path != c.at:
			t.Errorf("%s: answered %s, want refused at %s", name, out, c.at)
		}
	}
}
