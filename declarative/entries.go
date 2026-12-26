package declarative

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/birdtable/gragas-plugin-sdk/declarative/internal/model"
	"github.com/birdtable/gragas-plugin-sdk/declarative/internal/ordered"
	"github.com/birdtable/gragas-plugin-sdk/declarative/internal/port"
	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// This file is the step from a wire build request to what the moved writer takes, with Plugin and New. The package's
// other new files are plan.go (Plan), entries_read.go (Entries and Findings) and rank.go (Rank); everything else is moved
// from gragas, and SOURCE lists it. gragas's Generate reads a rulebook's bindings; a plugin is handed entries
// (wire.BuildEntry), one for each key and target, each naming the rules that hold it. candidates turns each into the
// candidate generateTool writes, and Build writes the files.

// Plugin is a plugin whose operations are read from one adapter document, a tool's rules as a flat list: the
// declarative plugin of the plugin contract. It provides plan, entries, findings, rank and build
type Plugin struct {
	plugin.Unsupported
	ad model.Adapter
}

// noSchema is the Schema port of a running plugin: every document is valid. The adapter files' schema is checked by
// the plugins repository's gate, where the files live, and the reader's own Go checks run here.
type noSchema struct{}

func (noSchema) Check(string, []byte) ([]model.Problem, error) { return nil, nil }

var _ port.Schema = noSchema{}

// New reads the adapter document data: the tool's name and version from the document, then the moved reader. It is an
// error, naming every refusal, for a document the reader refuses.
func New(data []byte) (*Plugin, error) {
	v, err := ordered.ParseStrict(data)
	if err != nil {
		return nil, fmt.Errorf("the adapter does not read: %w", err)
	}
	doc, ok := v.(*ordered.Map)
	if !ok {
		return nil, fmt.Errorf("the adapter is not a mapping")
	}
	tool, _ := doc.Get("tool")
	version, _ := doc.Get("version")
	ts, _ := tool.(string)
	vs, _ := version.(string)
	ad, refused := Read(noSchema{}, model.LayerEmbedded, "adapters/"+ts+"/"+vs+".yaml", data)
	if len(refused) > 0 {
		out := make([]string, len(refused))
		for i, r := range refused {
			out[i] = r.String()
		}
		return nil, fmt.Errorf("the adapter is refused: %s", strings.Join(out, "; "))
	}
	return &Plugin{ad: ad}, nil
}

// Build writes the tool's file from the entries of one package at the repository's root: each entry is a binding of
// the tool, written as gragas writes a rulebook's, and the request's mark stands in place of the generated mark in
// the first line of each file (render takes it as a parameter). An adapter that names a settings input
// (preset.settings) is written from that input, which the request carries in inputs; a request without it is
// refused.
//
// It writes no more than that: more than one package, a project's own files and its decisions on rules are
// refused, and an entry held to some files is not written and stands in not_done. A stands_at is
// taken where no written value or option may be a relative path.
func (p *Plugin) Build(req wire.BuildRequest) (wire.BuildResponse, error) {
	if why := p.markFault(req.Mark); why != "" {
		return wire.BuildResponse{}, plugin.Refusedf("/mark", "the mark %s", why)
	}
	if err := oneRootPackage(req); err != nil {
		return wire.BuildResponse{}, err
	}
	cs, notDone, err := p.candidates(req.Packages[0].Entries)
	if err != nil {
		return wire.BuildResponse{}, err
	}
	if req.StandsAt != "" {
		if err := p.standsElsewhere(req.StandsAt, cs); err != nil {
			return wire.BuildResponse{}, err
		}
	}
	out := Generated{Mark: req.Mark}
	if st := p.ad.Preset.Settings; st != nil {
		i := slices.IndexFunc(req.Inputs, func(f wire.File) bool { return f.Path == st.File })
		if i < 0 {
			return wire.BuildResponse{}, plugin.Refusedf("/inputs", "the preset is written from the input %s, and the request carries none by that path", st.File)
		}
		if err := generateSettings(&out, p.ad, cs, req.Inputs[i].Data.Data); err != nil {
			return wire.BuildResponse{}, plugin.Refusedf(fmt.Sprintf("/inputs/%d", i), "%v", err)
		}
	} else {
		generateTool(&out, p.ad, cs)
	}
	for _, note := range out.Notes {
		notDone = append(notDone, noted(note, cs))
	}
	slices.SortStableFunc(notDone, func(a, b wire.NotDone) int {
		return cmp.Or(strings.Compare(a.Rule, b.Rule), strings.Compare(a.Why, b.Why))
	})
	resp := wire.BuildResponse{NotDone: notDone}
	for _, f := range out.Files {
		resp.Files = append(resp.Files, wire.BuiltFile{Path: f.File.Path, Text: string(f.File.Data), Role: wire.RoleBuilt})
	}
	return resp, nil
}

// oneRootPackage refuses what this plugin cannot build from.
func oneRootPackage(req wire.BuildRequest) error {
	switch {
	case len(req.Packages) != 1 || req.Packages[0].Folder != "":
		return plugin.Refusedf("/packages", "this plugin builds one package, at the repository's root")
	case len(req.Own) > 0:
		return plugin.Refusedf("/own/0", "this plugin takes no file of the project's own: %s", req.Own[0].Path)
	case len(req.LeftOut) > 0:
		return plugin.Refusedf("/left_out/0", "this plugin cannot leave a rule out")
	case len(req.Level) > 0:
		return plugin.Refusedf("/level/0", "this plugin cannot give a rule another level")
	case len(req.Changed) > 0:
		return plugin.Refusedf("/changed/0", "this plugin cannot give a rule another value")
	case len(req.Shown) > 0:
		return plugin.Refusedf("/shown/0", "this plugin shows no file")
	}
	return nil
}

// standsElsewhere refuses a file that is to stand in the folder at and that this plugin cannot write truthfully
// there: it writes values and options as they are given and rewrites no path, so one that may be relative to the
// place the file is built would be read from another folder.
func (p *Plugin) standsElsewhere(at string, cs []candidate) error {
	if p.ad.Preset.Settings != nil {
		return plugin.Refusedf("/stands_at", "this plugin writes its file from a hand-kept input whose paths it cannot read, so it cannot place it at %s", at)
	}
	for _, c := range cs {
		if s, ok := relativePath(c.b.Value, c.b.Options); ok {
			return plugin.Refusedf("/stands_at", "the rule %s holds %q, which may be a relative path, and this plugin cannot rewrite one for a file at %s", c.rule, s, at)
		}
	}
	return nil
}

// relativePath is the first text in the decoded values that may be a relative path: "." or "..", or one that holds a
// slash, does not start with one and names no scheme. A folder named without a slash is not seen.
func relativePath(values ...any) (string, bool) {
	for _, v := range values {
		switch v := v.(type) {
		case string:
			if v == "." || v == ".." || strings.Contains(v, "/") && !strings.HasPrefix(v, "/") && !strings.Contains(v, "://") {
				return v, true
			}
		case []any:
			if s, ok := relativePath(v...); ok {
				return s, true
			}
		case map[string]any:
			for _, k := range slices.Sorted(maps.Keys(v)) {
				if s, ok := relativePath(k, v[k]); ok {
					return s, true
				}
			}
		}
	}
	return "", false
}

// noted is a note of the writer, "<rule>: <why>", as what is not done. A note of the tool as a whole stands at the
// first entry's rule, so that it is not lost.
func noted(note string, cs []candidate) wire.NotDone {
	rule, why, _ := strings.Cut(note, ": ")
	has := func(c candidate) bool { return string(c.rule) == rule || slices.Contains(c.also, model.RuleID(rule)) }
	if !slices.ContainsFunc(cs, has) && len(cs) > 0 {
		rule, why = string(cs[0].rule), note
	}
	return wire.NotDone{Rule: rule, What: "not written", Why: why}
}

// candidates are the entries as the candidates the moved writer takes, one for each, and what is not done of those
// not shipped: an entry of a target the tool does not cover, as in gragas's collect, and one held to some files. A
// value that is not JSON and options that are not an object are refused at their pointer.
func (p *Plugin) candidates(entries []wire.BuildEntry) ([]candidate, []wire.NotDone, error) {
	var cs []candidate
	var notDone []wire.NotDone
	for i, e := range entries {
		at := fmt.Sprintf("/packages/0/entries/%d", i)
		rule := model.RuleID(e.Rules[0])
		var also []model.RuleID
		for _, r := range e.Rules[1:] {
			also = append(also, model.RuleID(r))
		}
		target := model.TargetType(e.Target)
		if !slices.Contains(p.ad.Targets, target) {
			for _, r := range e.Rules {
				notDone = append(notDone, wire.NotDone{Rule: r, What: "not written", Why: fmt.Sprintf("%s %s %s is not shipped: the tool does not cover that target", p.ad.Tool, target, e.Key)})
			}
			continue
		}
		if len(e.Files) > 0 || len(e.Exempt) > 0 {
			for _, r := range e.Rules {
				notDone = append(notDone, wire.NotDone{Rule: r, What: "not written", Why: fmt.Sprintf("%s %s %s is held to some files, and this plugin writes one file for them all", p.ad.Tool, target, e.Key)})
			}
			continue
		}
		severity := model.Severity(e.Severity)
		if e.Off {
			if e.Severity != "" {
				return nil, nil, plugin.Refusedf(at+"/severity", "the entry %s is off and also has the severity %s: an off entry has none", e.Key, e.Severity)
			}
			if len(p.ad.Severities.Off) == 0 || p.ad.Severities.Form == model.SeverityTable {
				return nil, nil, plugin.Refusedf(at+"/off", "the entry %s is off, and %s has no word of its own to write an off entry with", e.Key, p.ad.Tool)
			}
			severity = offSeverity
		}
		value, err := decode(e.Value)
		if err != nil {
			return nil, nil, plugin.Refusedf(at+"/value", "the value does not read: %v", err)
		}
		var options map[string]any
		if len(e.Options) > 0 {
			o, err := decode(e.Options)
			if err != nil {
				return nil, nil, plugin.Refusedf(at+"/options", "the options do not read: %v", err)
			}
			switch m := o.(type) {
			case nil:
			case map[string]any:
				options = m
			default:
				return nil, nil, plugin.Refusedf(at+"/options", "the options of %s are not an object, which this plugin writes", e.Key)
			}
		}
		b := model.Binding{Tool: p.ad.Tool, Target: target, Key: e.Key, Value: value, Options: options, Severity: severity}
		cs = append(cs, candidate{rule: rule, also: also, trial: e.Trial, b: b})
	}
	return cs, notDone, nil
}

// decode is a wire value in the forms the writers take: nil, bool, string, int64 where the number is whole and
// float64 where it is not, []any and map[string]any. An absent value is nil.
func decode(raw json.RawMessage) (any, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("a second JSON value follows the first")
	}
	return numbers(v), nil
}

func numbers(v any) any {
	switch x := v.(type) {
	case json.Number:
		if n, err := x.Int64(); err == nil {
			return n
		}
		f, _ := x.Float64()
		return f
	case map[string]any:
		for k, e := range x {
			x[k] = numbers(e)
		}
	case []any:
		for i, e := range x {
			x[i] = numbers(e)
		}
	}
	return v
}

// markFault is why mark cannot stand in a comment of the adapter's syntax, "" when it can. The engine sets the mark, but the
// writer does not trust its shape: a control character or a line end (a CR, which YAML reads as a line break, among them)
// would end the comment and begin a line of the config, and the closer */ would end a block comment early.
func (p *Plugin) markFault(mark string) string {
	for _, r := range mark {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return fmt.Sprintf("holds the control or line-end character U+%04X, which would end its comment", r)
		}
	}
	if p.ad.Preset.Comment == model.CommentBlock && strings.Contains(mark, "*/") {
		return "holds */, which would close the block comment it stands in"
	}
	return ""
}
