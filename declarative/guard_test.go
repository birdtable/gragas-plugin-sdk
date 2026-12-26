package declarative_test

import (
	"errors"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/declarative"
	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// served answers every operation with no error, so a refusal can only be the guard's.
type served struct{}

func (served) Plan(wire.PlanRequest) (wire.PlanResponse, error) {
	return wire.PlanResponse{Final: true}, nil
}

func (served) Entries(wire.EntriesRequest) (wire.EntriesResponse, error) {
	return wire.EntriesResponse{}, nil
}

func (served) Findings(wire.FindingsRequest) (wire.FindingsResponse, error) {
	return wire.FindingsResponse{}, nil
}

func (served) Rank(wire.RankRequest) (wire.RankResponse, error) { return wire.RankResponse{}, nil }

func (served) Build(wire.BuildRequest) (wire.BuildResponse, error) { return wire.BuildResponse{}, nil }

func (served) Compare(wire.CompareRequest) (wire.CompareResponse, error) {
	return wire.CompareResponse{}, nil
}

func (served) Report(wire.ReportRequest) (wire.ReportResponse, error) {
	return wire.ReportResponse{}, nil
}

func (served) Comments(wire.CommentsRequest) (wire.CommentsResponse, error) {
	return wire.CommentsResponse{}, nil
}

// operations calls each of the eight operations of p for the tool version v, by name.
func operations(p plugin.Plugin, v string) map[string]error {
	g := wire.Gathered{ToolVersion: v}
	_, plan := p.Plan(wire.PlanRequest{Gathered: g})
	_, entries := p.Entries(wire.EntriesRequest{Gathered: g})
	_, findings := p.Findings(wire.FindingsRequest{Gathered: g})
	_, rank := p.Rank(wire.RankRequest{ToolVersion: v})
	_, build := p.Build(wire.BuildRequest{ToolVersion: v})
	_, compare := p.Compare(wire.CompareRequest{ToolVersion: v})
	_, report := p.Report(wire.ReportRequest{ToolVersion: v})
	_, comments := p.Comments(wire.CommentsRequest{ToolVersion: v})
	return map[string]error{"plan": plan, "entries": entries, "findings": findings, "rank": rank, "build": build,
		"compare": compare, "report": report, "comments": comments}
}

// TestGuardRefusesEachOperationOutsideTheRange: a version below the range, above it, and one that is not
// major.minor.patch are unsupported in each of the eight operations, with the message that names the tool and the
// range, or the version's shape.
// Risk: a plugin answers a tool version it was never written for.
func TestGuardRefusesEachOperationOutsideTheRange(t *testing.T) {
	t.Parallel()
	g, err := declarative.Guard(served{}, "tidy", ">=1.2.0 <2.0.0")
	if err != nil {
		t.Fatal(err)
	}
	for v, want := range map[string]string{
		"1.1.9": `this plugin serves tidy >=1.2.0 <2.0.0, and the request is for 1.1.9`,
		"2.0.0": `this plugin serves tidy >=1.2.0 <2.0.0, and the request is for 2.0.0`,
		"1.5":   `the tool version "1.5" is not major.minor.patch`,
		"":      `the tool version "" is not major.minor.patch`,
	} {
		for op, err := range operations(g, v) {
			var we *wire.Error
			if !errors.As(err, &we) || we.Code != wire.CodeUnsupported || we.Message != want || we.Path != "" {
				t.Errorf("%s for %q = %v, want unsupported %q", op, v, err, want)
			}
		}
	}
}

// TestGuardPassesARequestInsideTheRangeOn: a version inside the range reaches the plugin in each operation, and an
// operation the plugin does not serve still answers its own unsupported.
// Risk: the guard swallows a request it should pass on, or answers for the plugin.
func TestGuardPassesARequestInsideTheRangeOn(t *testing.T) {
	t.Parallel()
	g, err := declarative.Guard(served{}, "tidy", ">=1.2.0 <2.0.0")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"1.2.0", "1.9.9"} {
		for op, err := range operations(g, v) {
			if err != nil {
				t.Errorf("%s for %q = %v, want it passed on", op, v, err)
			}
		}
	}
	u, err := declarative.Guard(plugin.Unsupported{}, "tidy", ">=1.2.0 <2.0.0")
	if err != nil {
		t.Fatal(err)
	}
	for op, err := range operations(u, "1.2.0") {
		var we *wire.Error
		if !errors.As(err, &we) || we.Code != wire.CodeUnsupported || we.Message == "" {
			t.Errorf("%s of a plugin that serves nothing = %v, want its own unsupported", op, err)
		}
	}
}

// TestGuardRefusesARangeThatDoesNotParse: the range is read once, when the guard is made.
// Risk: a plugin with a mistyped tool_versions serves every version.
func TestGuardRefusesARangeThatDoesNotParse(t *testing.T) {
	t.Parallel()
	for _, r := range []string{"", "^1.2.0", ">=1.2 <2.0.0"} {
		if g, err := declarative.Guard(served{}, "tidy", r); !errors.Is(err, declarative.ErrRange) || g != nil {
			t.Errorf("Guard with %q = %v, %v, want ErrRange and no plugin", r, g, err)
		}
	}
}
