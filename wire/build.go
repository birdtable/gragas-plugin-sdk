package wire

// Role is what a built file is for: placed where the tool reads it, or only shown to a person.
type Role string

// The two roles.
const (
	RoleBuilt Role = "built"
	RoleShown Role = "shown"
)

// Roles are the roles in the contract's order.
func Roles() []Role { return []Role{RoleBuilt, RoleShown} }

// Form is how a line a project adds is written into a file.
type Form string

// The three forms.
const (
	FormString Form = "string"
	FormList   Form = "list"
	FormModule Form = "module"
)

// Forms are the forms in the contract's order.
func Forms() []Form { return []Form{FormString, FormList, FormModule} }

// Verdict is how a line of the project's own file stands against the entries.
type Verdict string

// The five verdicts.
const (
	VerdictCovered  Verdict = "covered"
	VerdictStricter Verdict = "stricter"
	VerdictWeaker   Verdict = "weaker"
	VerdictExtra    Verdict = "extra"
	VerdictTwice    Verdict = "twice"
)

// Verdicts are the verdicts in the contract's order.
func Verdicts() []Verdict {
	return []Verdict{VerdictCovered, VerdictStricter, VerdictWeaker, VerdictExtra, VerdictTwice}
}

// VersionFrom is where the tool version of a build comes from.
type VersionFrom string

// The two sources.
const (
	VersionInstalled VersionFrom = "installed"
	VersionManifest  VersionFrom = "manifest"
)

// VersionFroms are the sources in the contract's order.
func VersionFroms() []VersionFrom { return []VersionFrom{VersionInstalled, VersionManifest} }

// RuleSetting is the level a project gives a rule.
type RuleSetting string

// The two levels of a rule.
const (
	SetReport RuleSetting = "report"
	SetWarn   RuleSetting = "warn"
)

// RuleSettings are the levels of a rule in the contract's order.
func RuleSettings() []RuleSetting { return []RuleSetting{SetReport, SetWarn} }

// BuildEntry is an entry of a package: the files it is for and those exempt from it.
type BuildEntry struct {
	PresetEntry
	Files  []string `json:"files"`
	Exempt []string `json:"exempt"`
}

// BuildPackage is one folder of the project, "" its root, and its entries.
type BuildPackage struct {
	Folder  string       `json:"folder"`
	Tags    []string     `json:"tags"`
	Entries []BuildEntry `json:"entries"`
}

// RuleLeftOut is a rule a project leaves out of folders until a date. No folder is everywhere.
type RuleLeftOut struct {
	Rule    string   `json:"rule"`
	Folders []string `json:"folders"`
	Until   string   `json:"until"`
}

// RuleLevel is a rule a project gives another level. No folder is everywhere.
type RuleLevel struct {
	Rule    string      `json:"rule"`
	Level   RuleSetting `json:"level"`
	Folders []string    `json:"folders"`
}

// RuleChange is a value a project gives a rule. No folder is everywhere.
type RuleChange struct {
	Rule    string   `json:"rule"`
	Key     string   `json:"key"`
	Target  Target   `json:"target"`
	Value   Value    `json:"value"`
	Folders []string `json:"folders"`
}

// BuildRequest asks for every file the plugin places, from the entries of each package, what the project decided
// of rules, and its own files. Mark, when the manifest says mark: true, stands in the first line of each built file.
type BuildRequest struct {
	ToolVersion string           `json:"tool_version"`
	VersionFrom VersionFrom      `json:"version_from"`
	Mark        string           `json:"mark,omitempty"`
	Inputs      []File           `json:"inputs"`
	Places      map[string]Value `json:"places"`
	Packages    []BuildPackage   `json:"packages"`
	Own         []File           `json:"own"`
	LeftOut     []RuleLeftOut    `json:"left_out"`
	Level       []RuleLevel      `json:"level"`
	Changed     []RuleChange     `json:"changed"`
	Shown       []RuleChange     `json:"shown"`
	// StandsAt is the folder, from the repository's root, where the built files are to stand. Empty means where they
	// are built, below .gragas/presets/<tool>/, and never the root.
	StandsAt string `json:"stands_at,omitempty"`
}

// BuiltFile is a file of a build: a path and its text, written byte for byte.
type BuiltFile struct {
	Path   string `json:"path"`
	Text   string `json:"text"`
	Role   Role   `json:"role"`
	Folder string `json:"folder"`
}

// Requirement is something the built files need installed, and the rules that need it.
type Requirement struct {
	Name  string   `json:"name"`
	Rules []string `json:"rules"`
}

// AddLine is a line a person adds to a file of the project so the tool reads a built file.
type AddLine struct {
	Folder string `json:"folder"`
	File   string `json:"file"`
	At     string `json:"at"`
	Form   Form   `json:"form"`
	Target string `json:"target"`
}

// NotDone is a rule, or a part of it, the built files do not carry out, and why.
type NotDone struct {
	Rule    string   `json:"rule"`
	What    string   `json:"what"`
	Folders []string `json:"folders"`
	Why     string   `json:"why"`
}

// BuildResponse is the files, each path once, what they require, the lines a person adds and what is not done.
type BuildResponse struct {
	Files    []BuiltFile   `json:"files"`
	Requires []Requirement `json:"requires"`
	Lines    []AddLine     `json:"lines"`
	NotDone  []NotDone     `json:"not_done"`
}

// CompareRequest asks how the project's own files stand against the entries.
type CompareRequest struct {
	ToolVersion string         `json:"tool_version"`
	Packages    []BuildPackage `json:"packages"`
	Built       []File         `json:"built"`
	Own         []File         `json:"own"`
	// Results is what the plugin's own plan gave for the files of Own, and BuiltResults for the files of Built
	// alone. A plugin that does not need built-results is sent Results empty and no BuiltResults. One that needs it
	// is asked once for each folder that holds a config: Own is that folder's files, and Packages those whose
	// nearest such folder, at or above, is this one.
	Results      []Result `json:"results"`
	BuiltResults []Result `json:"built_results,omitempty"`
}

// CompareLine is one line of an own file. Looser is true where the project's value is the looser of the two, false
// where ours is, and nil where they are equal or neither is known to be.
type CompareLine struct {
	File    string   `json:"file"`
	Line    int      `json:"line"`
	EndLine int      `json:"end_line"`
	Rule    string   `json:"rule"`
	Folders []string `json:"folders"`
	Verdict Verdict  `json:"verdict"`
	Ours    Value    `json:"ours,omitempty"`
	Theirs  Value    `json:"theirs,omitempty"`
	Looser  *bool    `json:"looser,omitempty"`
}

// MissingRule is a rule of the entries that the tool is not given in folders.
type MissingRule struct {
	Rule    string   `json:"rule"`
	Folders []string `json:"folders"`
}

// Unread is a file the plugin could not compare, and why.
type Unread struct {
	File string `json:"file"`
	Why  string `json:"why"`
}

// CompareResponse is the lines compared, the rules missing and the files not read. Unseen is the files that were
// read but hold something that can't be seen whole: it ends no run, and belongs to the feature compare-unseen.
type CompareResponse struct {
	Lines   []CompareLine `json:"lines"`
	Missing []MissingRule `json:"missing"`
	Unread  []Unread      `json:"unread"`
	Unseen  []Unread      `json:"unseen,omitempty"`
}

// ReportRequest asks for the counts a report of the tool holds. Root is the project's folder as the report
// writes it.
type ReportRequest struct {
	ToolVersion string         `json:"tool_version"`
	Report      File           `json:"report"`
	Root        string         `json:"root"`
	Packages    []BuildPackage `json:"packages"`
}

// RuleCount is how often a rule is reported in a file.
type RuleCount struct {
	Rule  string `json:"rule"`
	Path  string `json:"path"`
	Count int    `json:"count"`
}

// ReportResponse is the counts, and the keys of the report that no entry has.
type ReportResponse struct {
	Counts  []RuleCount `json:"counts"`
	Unknown []string    `json:"unknown"`
}

// CommentsRequest asks for the comments of files that switch the tool off.
type CommentsRequest struct {
	ToolVersion string `json:"tool_version"`
	Files       []File `json:"files"`
}

// Comment is one such comment. No keys is every rule.
type Comment struct {
	Path    string   `json:"path"`
	Line    int      `json:"line"`
	EndLine int      `json:"end_line"`
	Keys    []string `json:"keys"`
	Rules   []string `json:"rules"`
	Text    string   `json:"text"`
}

// CommentsResponse is the comments found.
type CommentsResponse struct {
	Comments []Comment `json:"comments"`
}
