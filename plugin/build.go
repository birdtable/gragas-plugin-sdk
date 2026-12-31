package plugin

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/birdtable/go-files/confine"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// The caps of the schema that a request or an answer of build, compare, report and comments is held to.
const (
	maxFiles        = 10000
	maxListed       = 100000
	maxInputs       = 16
	maxResults      = 256
	maxRequires     = 1024
	maxPath         = 4096
	maxPackages     = 10000
	maxBuildRefused = 100
	maxRule         = 128
	maxName         = 256
	maxAt           = 1024
	maxKey          = 512
	maxRules        = 4096
	maxKeys         = 1024
	maxFolders      = 10000
	maxLine         = 100000000
)

func checkBuild(r *wire.BuildRequest, body json.RawMessage) *wire.Error {
	if e := missing(body, "", "tool_version", "version_from", "inputs", "places", "packages", "own", "left_out", "level", "changed", "shown"); e != nil {
		return e
	}
	if e := checkVersion(r.ToolVersion); e != nil {
		return e
	}
	if !slices.Contains(wire.VersionFroms(), r.VersionFrom) {
		return bug("/version_from", "the version is from %q, which is not installed or manifest", string(r.VersionFrom))
	}
	if len(r.Inputs) > maxInputs {
		return bug("/inputs", "a build is given at most %d inputs", maxInputs)
	}
	for i, l := range r.Level {
		if !slices.Contains(wire.RuleSettings(), l.Level) {
			return bug(fmt.Sprintf("/level/%d/level", i), "the level %q is not report or warn", string(l.Level))
		}
	}
	if e := checkDecisions(body); e != nil {
		return e
	}
	return checkPackages(r.Packages, body)
}

// checkDecisions holds the items of a build's four lists of decisions to their required members.
func checkDecisions(body json.RawMessage) *wire.Error {
	var lists map[string]json.RawMessage
	if err := json.Unmarshal(body, &lists); err != nil {
		return bug("", "the body does not read: %v", err)
	}
	change := []string{"rule", "key", "target", "value", "folders"}
	for _, l := range []struct {
		name    string
		members []string
	}{
		{"left_out", []string{"rule", "folders", "until"}},
		{"level", []string{"rule", "level", "folders"}},
		{"changed", change},
		{"shown", change},
	} {
		var items []json.RawMessage
		if err := json.Unmarshal(lists[l.name], &items); err != nil {
			return bug("/"+l.name, "%s is not a list: %v", l.name, err)
		}
		for i, item := range items {
			if e := missing(item, fmt.Sprintf("/%s/%d", l.name, i), l.members...); e != nil {
				return e
			}
		}
	}
	return nil
}

func checkCompare(r *wire.CompareRequest, body json.RawMessage) *wire.Error {
	if e := missing(body, "", "tool_version", "packages", "built", "own", "results"); e != nil {
		return e
	}
	if e := checkVersion(r.ToolVersion); e != nil {
		return e
	}
	if len(r.Results) > maxResults {
		return bug("/results", "a comparison is given at most %d results", maxResults)
	}
	return checkPackages(r.Packages, body)
}

func checkReport(r *wire.ReportRequest, body json.RawMessage) *wire.Error {
	if e := missing(body, "", "tool_version", "report", "root", "packages"); e != nil {
		return e
	}
	if e := checkVersion(r.ToolVersion); e != nil {
		return e
	}
	return checkPackages(r.Packages, body)
}

func checkComments(r *wire.CommentsRequest, body json.RawMessage) *wire.Error {
	if e := missing(body, "", "tool_version", "files"); e != nil {
		return e
	}
	return checkVersion(r.ToolVersion)
}

// checkPackages holds the packages of a request, and each entry of theirs, to their shape.
func checkPackages(packages []wire.BuildPackage, body json.RawMessage) *wire.Error {
	if len(packages) > maxPackages {
		return bug("/packages", "a request holds at most %d packages", maxPackages)
	}
	var raws struct {
		Packages []json.RawMessage `json:"packages"`
	}
	if err := json.Unmarshal(body, &raws); err != nil {
		return bug("/packages", "the packages do not read: %v", err)
	}
	for i, raw := range raws.Packages {
		at := fmt.Sprintf("/packages/%d", i)
		if e := missing(raw, at, "folder", "tags", "entries"); e != nil {
			return e
		}
		var p struct {
			Entries []json.RawMessage `json:"entries"`
		}
		if err := json.Unmarshal(raw, &p); err != nil {
			return bug(at+"/entries", "the entries do not read: %v", err)
		}
		if len(p.Entries) > maxEntries {
			return bug(at+"/entries", "a package holds at most %d entries", maxEntries)
		}
		for j, entry := range p.Entries {
			in := fmt.Sprintf("%s/entries/%d", at, j)
			if e := missing(entry, in, "key", "target", "trial", "rules", "files", "exempt"); e != nil {
				return e
			}
			en := packages[i].Entries[j]
			if len(en.Rules) == 0 {
				return bug(in+"/rules", "an entry names no rule")
			}
			if e := unknownTarget(en.Target); e != nil {
				e.Path = in + "/target"
				return e
			}
			if e := checkChecker(entry, en.Checker, in+"/checker"); e != nil {
				return e
			}
		}
	}
	return nil
}

// The caps of a checker's two members, in bytes, and the folder packages are installed in.
const (
	maxPackageName   = 214
	maxCheckerFolder = 1024
	installed        = "node_modules"
)

// The forms of a checker's two members. A plugin writes them into an import, which is read as a URL, so none of
// %, ?, #, \ or : may pass. The package's name is the one the engine takes of a release.
var (
	packageForm = regexp.MustCompile(`^(@[a-z0-9][a-z0-9._-]*/)?[a-z0-9][a-z0-9._-]*$`)
	folderForm  = regexp.MustCompile(`^[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+)*$`)
)

// checkChecker holds the checker of an entry, as sent and as read, to its two members and their forms, so that an
// import made of them names a folder inside that package.
func checkChecker(entry json.RawMessage, c *wire.Checker, at string) *wire.Error {
	var sent map[string]json.RawMessage
	if err := json.Unmarshal(entry, &sent); err != nil {
		return bug(at, "the entry does not read: %v", err)
	}
	if raw, ok := sent["checker"]; ok {
		var members map[string]json.RawMessage
		_ = json.Unmarshal(raw, &members) // what is no object has no members
		if members["package"] == nil || members["folder"] == nil || len(members) != 2 {
			return bug(at, "a checker is an object of package and folder, and nothing else")
		}
	}
	if c == nil {
		return nil
	}
	if len(c.Package) > maxPackageName || !packageForm.MatchString(c.Package) ||
		slices.Contains(strings.Split(strings.TrimPrefix(c.Package, "@"), "/"), installed) {
		return bug(at+"/package", "a checker's package is the name of one package, of at most %d bytes", maxPackageName)
	}
	steps := strings.Split(c.Folder, "/")
	if len(c.Folder) > maxCheckerFolder || !folderForm.MatchString(c.Folder) || slices.ContainsFunc(steps, func(step string) bool {
		return step == "." || step == ".." || strings.EqualFold(step, installed)
	}) {
		return bug(at+"/folder", "a checker's folder is a path inside its package, of at most %d bytes, with no step . or .. or %s", maxCheckerFolder, installed)
	}
	return nil
}

// pathFault is why path is not a path of an answer, "" when it is: of the schema's length, and each step a name by
// confine.Portable of go-files, the rule the engine's decoder holds it to. No step is empty, . or .., so a path is
// from a folder and never above it.
func pathFault(path string) string {
	if path == "" || len(path) > maxPath {
		return "a path is 1 to 4096 bytes"
	}
	for step := range strings.SplitSeq(path, "/") {
		if _, err := confine.Portable(step); err != nil {
			return fmt.Sprintf("not a path the engine takes: %v", err)
		}
	}
	return ""
}

// textIn is whether s is of least to most bytes.
func textIn(s string, least, most int) bool { return len(s) >= least && len(s) <= most }

// textsIn is whether list holds at most n texts, each of least to most bytes.
func textsIn(list []string, n, least, most int) bool {
	return len(list) <= n && !slices.ContainsFunc(list, func(s string) bool { return !textIn(s, least, most) })
}

// foldersFault is the bug of a list of folders over the schema's caps.
func foldersFault(at string, folders []string) *wire.Error {
	if !textsIn(folders, maxFolders, 0, maxPath) {
		return bug(at+"/folders", "at most %d folders, each of at most %d bytes", maxFolders, maxPath)
	}
	return nil
}

// lineFault is whether either line is one the schema does not take.
func lineFault(line, end int) bool { return min(line, end) < 0 || max(line, end) > maxLine }

// finishBuild sorts the files by path and writes each list as a list. A path stands once, also by case, and the
// mark, when the request names one, stands in the first line of each built file.
func finishBuild(req *wire.BuildRequest, r *wire.BuildResponse) *wire.Error {
	if len(r.Files) == 0 || len(r.Files) > maxFiles {
		return bug("/files", "a build answers 1 to %d files", maxFiles)
	}
	if len(r.Requires) > maxRequires || len(r.Lines) > maxFiles || len(r.NotDone) > maxListed {
		return bug("", "a build answers at most %d requires, %d lines and %d not_done", maxRequires, maxFiles, maxListed)
	}
	seen := map[string]bool{}
	for i, f := range r.Files {
		at := fmt.Sprintf("/files/%d", i)
		if why := pathFault(f.Path); why != "" {
			return bug(at+"/path", "%s", why)
		}
		if !textIn(f.Folder, 0, maxPath) {
			return bug(at+"/folder", "a folder is at most %d bytes", maxPath)
		}
		folded := strings.ToLower(f.Path)
		if seen[folded] {
			return bug(at+"/path", "the path %q is given twice, by case too: each file stands once", f.Path)
		}
		seen[folded] = true
		if !slices.Contains(wire.Roles(), f.Role) {
			return bug(at+"/role", "the role %q is not built or shown", string(f.Role))
		}
		if first, _, _ := strings.Cut(f.Text, "\n"); req.Mark != "" && f.Role == wire.RoleBuilt && !strings.Contains(first, req.Mark) {
			return bug(at+"/text", "the file %q does not hold the mark %q in its first line", f.Path, req.Mark)
		}
	}
	slices.SortStableFunc(r.Files, func(a, b wire.BuiltFile) int { return strings.Compare(a.Path, b.Path) })
	r.Requires, r.Lines, r.NotDone = list(r.Requires), list(r.Lines), list(r.NotDone)
	for i, q := range r.Requires {
		at := fmt.Sprintf("/requires/%d", i)
		switch {
		case !textIn(q.Name, 1, maxName):
			return bug(at+"/name", "a requirement has a name of 1 to %d bytes", maxName)
		case len(q.Rules) == 0 || !textsIn(q.Rules, maxRules, 0, maxRule):
			return bug(at+"/rules", "a requirement names 1 to %d rules, each of at most %d bytes", maxRules, maxRule)
		}
	}
	for i, l := range r.Lines {
		at := fmt.Sprintf("/lines/%d", i)
		if why := pathFault(l.File); why != "" {
			return bug(at+"/file", "%s", why)
		}
		if !slices.Contains(wire.Forms(), l.Form) {
			return bug(at+"/form", "the form %q is not string, list or module", string(l.Form))
		}
		switch {
		case !textIn(l.Folder, 0, maxPath):
			return bug(at+"/folder", "a folder is at most %d bytes", maxPath)
		case !textIn(l.At, 0, maxAt):
			return bug(at+"/at", "at is at most %d bytes", maxAt)
		case !textIn(l.Target, 1, maxPath):
			return bug(at+"/target", "a target is 1 to %d bytes", maxPath)
		}
	}
	for i := range r.NotDone {
		n, at := &r.NotDone[i], fmt.Sprintf("/not_done/%d", i)
		switch {
		case !textIn(n.Rule, 1, maxRule):
			return bug(at+"/rule", "what is not done names its rule, of at most %d bytes", maxRule)
		case n.What == "":
			return bug(at+"/what", "what is not done says what")
		case n.Why == "":
			return bug(at+"/why", "what is not done says why")
		}
		if e := foldersFault(at, n.Folders); e != nil {
			return e
		}
		n.Folders = list(n.Folders)
		n.What, n.Why = clip(n.What, 64, ""), clip(n.Why, 1024, "")
	}
	return nil
}

// finishCompare sorts the lines by file and line, the missing by rule and the unread and unseen by file.
func finishCompare(_ *wire.CompareRequest, r *wire.CompareResponse) *wire.Error {
	if len(r.Lines) > maxListed || len(r.Missing) > maxListed || len(r.Unread) > maxFiles || len(r.Unseen) > maxFiles {
		return bug("", "a comparison answers at most %d lines, %d missing, %d unread and %d unseen", maxListed, maxListed, maxFiles, maxFiles)
	}
	r.Lines, r.Missing, r.Unread = list(r.Lines), list(r.Missing), list(r.Unread)
	for i := range r.Lines {
		l, at := &r.Lines[i], fmt.Sprintf("/lines/%d", i)
		if why := pathFault(l.File); why != "" {
			return bug(at+"/file", "%s", why)
		}
		if !slices.Contains(wire.Verdicts(), l.Verdict) {
			return bug(at+"/verdict", "the verdict %q is not one of the contract", string(l.Verdict))
		}
		if lineFault(l.Line, l.EndLine) {
			return bug(at, "a line is 0 to %d", maxLine)
		}
		if !textIn(l.Rule, 0, maxRule) {
			return bug(at+"/rule", "a rule is at most %d bytes", maxRule)
		}
		if e := foldersFault(at, l.Folders); e != nil {
			return e
		}
		for _, v := range []wire.Value{l.Ours, l.Theirs} {
			if why := valueFault(v); why != "" {
				return bug(at, "a value %s, and the engine refuses it", why)
			}
		}
		l.Folders = list(l.Folders)
	}
	for i, m := range r.Missing {
		at := fmt.Sprintf("/missing/%d", i)
		if !textIn(m.Rule, 1, maxRule) {
			return bug(at+"/rule", "what is missing names its rule, of at most %d bytes", maxRule)
		}
		if e := foldersFault(at, m.Folders); e != nil {
			return e
		}
		r.Missing[i].Folders = list(r.Missing[i].Folders)
	}
	for i := range r.Unread {
		if why := pathFault(r.Unread[i].File); why != "" {
			return bug(fmt.Sprintf("/unread/%d/file", i), "%s", why)
		}
		r.Unread[i].Why = clip(r.Unread[i].Why, 1024, "not read")
	}
	for i := range r.Unseen {
		if why := pathFault(r.Unseen[i].File); why != "" {
			return bug(fmt.Sprintf("/unseen/%d/file", i), "%s", why)
		}
		r.Unseen[i].Why = clip(r.Unseen[i].Why, 1024, "not seen")
	}
	slices.SortStableFunc(r.Lines, func(a, b wire.CompareLine) int {
		return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.EndLine, b.EndLine))
	})
	slices.SortStableFunc(r.Missing, func(a, b wire.MissingRule) int { return strings.Compare(a.Rule, b.Rule) })
	slices.SortStableFunc(r.Unread, func(a, b wire.Unread) int { return strings.Compare(a.File, b.File) })
	slices.SortStableFunc(r.Unseen, func(a, b wire.Unread) int { return strings.Compare(a.File, b.File) })
	return nil
}

// finishReport sorts the counts by rule and path, each pair once, and the unknown keys, each once.
func finishReport(_ *wire.ReportRequest, r *wire.ReportResponse) *wire.Error {
	if len(r.Counts) > maxListed || len(r.Unknown) > maxFiles {
		return bug("", "a report answers at most %d counts and %d unknown keys", maxListed, maxFiles)
	}
	r.Counts, r.Unknown = list(r.Counts), list(r.Unknown)
	for i, c := range r.Counts {
		at := fmt.Sprintf("/counts/%d", i)
		if why := pathFault(c.Path); why != "" {
			return bug(at+"/path", "%s", why)
		}
		if !textIn(c.Rule, 1, maxRule) || c.Count < 1 || c.Count > maxLine {
			return bug(at, "a count names its rule, of at most %d bytes, and is 1 to %d", maxRule, maxLine)
		}
	}
	byRuleAndPath := func(a, b wire.RuleCount) int {
		return cmp.Or(strings.Compare(a.Rule, b.Rule), strings.Compare(a.Path, b.Path))
	}
	slices.SortStableFunc(r.Counts, byRuleAndPath)
	for i := 1; i < len(r.Counts); i++ {
		if byRuleAndPath(r.Counts[i-1], r.Counts[i]) == 0 {
			return bug("/counts", "the rule %q is counted twice in %q", r.Counts[i].Rule, r.Counts[i].Path)
		}
	}
	for i := range r.Unknown {
		r.Unknown[i] = clipApart(r.Unknown[i], maxKey)
	}
	slices.Sort(r.Unknown)
	r.Unknown = slices.Compact(r.Unknown)
	return nil
}

// finishComments sorts the comments by path and line.
func finishComments(_ *wire.CommentsRequest, r *wire.CommentsResponse) *wire.Error {
	if len(r.Comments) > maxListed {
		return bug("/comments", "at most %d comments are answered", maxListed)
	}
	r.Comments = list(r.Comments)
	for i := range r.Comments {
		c, at := &r.Comments[i], fmt.Sprintf("/comments/%d", i)
		if why := pathFault(c.Path); why != "" {
			return bug(at+"/path", "%s", why)
		}
		switch {
		case lineFault(c.Line, c.EndLine):
			return bug(at, "a line is 0 to %d", maxLine)
		case !textsIn(c.Keys, maxKeys, 1, maxKey):
			return bug(at+"/keys", "at most %d keys, each of 1 to %d bytes", maxKeys, maxKey)
		case !textsIn(c.Rules, maxRules, 0, maxRule):
			return bug(at+"/rules", "at most %d rules, each of at most %d bytes", maxRules, maxRule)
		}
		c.Keys, c.Rules = list(c.Keys), list(c.Rules)
		c.Text = clip(c.Text, 4096, "")
	}
	slices.SortStableFunc(r.Comments, func(a, b wire.Comment) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line), cmp.Compare(a.EndLine, b.EndLine))
	})
	return nil
}

// clipApart is clip where two long texts with one start stay two: the cut one ends in a mark of the whole.
func clipApart(s string, n int) string {
	if len(s) <= n {
		return s
	}
	sum := sha256.Sum256([]byte(s))
	mark := "~" + hex.EncodeToString(sum[:8])
	return clip(s, n-len(mark), "") + mark
}

// list is s, or an empty list where s is nil: the contract takes no null.
func list[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// refusalFault is why the list of e is no list of refusals op may answer, "" for none or a good one.
func refusalFault(op wire.Op, e *wire.Error) string {
	if e.Refusals == nil {
		return ""
	}
	all := *e.Refusals
	switch {
	case op != wire.OpBuild || e.Code != wire.CodeRefused:
		return "is a list, which only a build's refused holds"
	case len(all) == 0 || len(all) > maxBuildRefused:
		return "holds 1 to 100 refusals"
	case all[0].Message != e.Message || all[0].Path != e.Path:
		return "does not start with the error's own message and path"
	}
	for _, r := range all {
		if !jsontext.Pointer(marked(r.Path)).IsValid() {
			return "holds a path that is not a JSON pointer"
		}
	}
	return ""
}

// exceptFault is why x is not the form of an exception, "" when it is.
func exceptFault(x wire.Except) string {
	for _, g := range slices.Concat(x.Files, x.Outside) {
		if g == "" || strings.HasPrefix(g, "!") {
			return "has a glob that is empty or starts with !: say those paths by outside"
		}
	}
	said := x.Files != nil || x.Outside != nil
	switch {
	case x.Files != nil && x.Outside != nil:
		return "holds files and outside: an exception says its files by one of the two"
	case !said && !x.Partial:
		return "holds neither files nor outside, and is not partial"
	case x.On == nil && !x.Partial:
		return "holds no on, and is not partial"
	case x.Partial && x.At == "":
		return "is partial and holds no at, the setting's place"
	case valueFault(x.Value) != "" || valueFault(x.Options) != "":
		return "has a value or options over the engine's caps"
	}
	return ""
}
