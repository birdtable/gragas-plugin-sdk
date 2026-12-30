package declarative

import (
	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// Guard wraps p so that a request for a tool version outside versions answers unsupported, in each of the eight
// operations, and every other request passes on to p. tool names the tool in the refusal; versions is the range
// of the plugin's tool_versions, which ParseRange reads. A range that does not parse is the error, matching
// ErrRange.
//
// An operation p does not serve still answers unsupported inside the range: Guard passes the request on.
func Guard(p plugin.Plugin, tool, versions string) (plugin.Plugin, error) {
	r, err := ParseRange(versions)
	if err != nil {
		return nil, err
	}
	return guard{Plugin: p, in: func(v string) error {
		ok, err := InRange(r, v)
		if err != nil {
			return plugin.Unsupportedf("the tool version %q is not major.minor.patch", v)
		}
		if !ok {
			return plugin.Unsupportedf("this plugin serves %s %s, and the request is for %s", tool, versions, v)
		}
		return nil
	}}, nil
}

// guard is the plugin Guard returns: in answers the refusal for a version outside the range, or nil.
type guard struct {
	plugin.Plugin
	in func(version string) error
}

func (g guard) Plan(r wire.PlanRequest) (wire.PlanResponse, error) {
	if err := g.in(r.ToolVersion); err != nil {
		return wire.PlanResponse{}, err
	}
	return g.Plugin.Plan(r)
}

func (g guard) Entries(r wire.EntriesRequest) (wire.EntriesResponse, error) {
	if err := g.in(r.ToolVersion); err != nil {
		return wire.EntriesResponse{}, err
	}
	return g.Plugin.Entries(r)
}

func (g guard) Findings(r wire.FindingsRequest) (wire.FindingsResponse, error) {
	if err := g.in(r.ToolVersion); err != nil {
		return wire.FindingsResponse{}, err
	}
	return g.Plugin.Findings(r)
}

func (g guard) Rank(r wire.RankRequest) (wire.RankResponse, error) {
	if err := g.in(r.ToolVersion); err != nil {
		return wire.RankResponse{}, err
	}
	return g.Plugin.Rank(r)
}

func (g guard) Build(r wire.BuildRequest) (wire.BuildResponse, error) {
	if err := g.in(r.ToolVersion); err != nil {
		return wire.BuildResponse{}, err
	}
	return g.Plugin.Build(r)
}

func (g guard) Compare(r wire.CompareRequest) (wire.CompareResponse, error) {
	if err := g.in(r.ToolVersion); err != nil {
		return wire.CompareResponse{}, err
	}
	return g.Plugin.Compare(r)
}

func (g guard) Report(r wire.ReportRequest) (wire.ReportResponse, error) {
	if err := g.in(r.ToolVersion); err != nil {
		return wire.ReportResponse{}, err
	}
	return g.Plugin.Report(r)
}

func (g guard) Comments(r wire.CommentsRequest) (wire.CommentsResponse, error) {
	if err := g.in(r.ToolVersion); err != nil {
		return wire.CommentsResponse{}, err
	}
	return g.Plugin.Comments(r)
}
