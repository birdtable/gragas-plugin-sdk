package plugintest_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/plugintest"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// tool plans nothing for a config, and refuses a run.
type tool struct{ plugin.Unsupported }

func (tool) Plan(r wire.PlanRequest) (wire.PlanResponse, error) {
	if r.For == wire.ForRun {
		return wire.PlanResponse{}, plugin.Refusedf("/for", "no run")
	}
	return wire.PlanResponse{Final: true}, nil
}

func newTool() (plugin.Plugin, error) { return tool{}, nil }

func plan(name string, purpose wire.For) plugintest.Case {
	return plugintest.Case{Name: name, Op: wire.OpPlan, Body: wire.PlanRequest{
		Gathered: wire.Gathered{ToolVersion: "1.0.0", Config: []wire.Config{}, Have: []wire.Result{}},
		For:      purpose, Target: "source",
	}}
}

func cases() []plugintest.Case {
	return []plugintest.Case{plan("1-plan", wire.ForConfig), plan("2-refused", wire.ForRun)}
}

const (
	planRequest = `{
  "contract": 4,
  "features": [],
  "op": "plan",
  "body": {
    "tool_version": "1.0.0",
    "config": [],
    "have": [],
    "for": "config",
    "target": "source",
    "round": 0
  }
}
`
	planResponse = `{
  "ok": {
    "steps": [],
    "final": true
  }
}
`
	refusedResponse = `{
  "error": {
    "code": "refused",
    "message": "no run",
    "path": "/for"
  }
}
`
)

func write(t *testing.T, text string, path ...string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(path...), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func same(t *testing.T, want string, path ...string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(path...))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != want {
		t.Errorf("%s holds\n%s\nwant\n%s", filepath.Join(path...), b, want)
	}
}

// saved is a folder with both cases as Cases writes them.
func saved(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "cases")
	plugintest.Cases(t, newTool, dir, cases(), true)
	return dir
}

// TestWhatCasesWritesHolds: with update Cases writes both files of each case, in the one form, a refusal's too, and
// both Cases and Replay then hold over them.
// Risk: a plugin's saved cases are red right after its update wrote them, or a refusal cannot be a case.
func TestWhatCasesWritesHolds(t *testing.T) {
	t.Parallel()
	dir := saved(t)
	same(t, planRequest, dir, "1-plan", "request.json")
	same(t, planResponse, dir, "1-plan", "response.json")
	same(t, refusedResponse, dir, "2-refused", "response.json")
	plugintest.Cases(t, newTool, dir, cases(), false)
	plugintest.Replay(t, newTool, dir, false)
}

// TestReplayWritesTheAnswerAndNotTheRequest: with update Replay writes response.json, one that was not there too, and
// leaves request.json as a person wrote it.
// Risk: an update rewrites a request, so the case no longer asks what it was made to ask.
func TestReplayWritesTheAnswerAndNotTheRequest(t *testing.T) {
	t.Parallel()
	dir := saved(t)
	oneLine := strings.Join(strings.Fields(planRequest), "")
	write(t, oneLine, dir, "1-plan", "request.json")
	write(t, "{}", dir, "1-plan", "response.json")
	if err := os.Remove(filepath.Join(dir, "2-refused", "response.json")); err != nil {
		t.Fatal(err)
	}
	plugintest.Replay(t, newTool, dir, true)
	same(t, oneLine, dir, "1-plan", "request.json")
	same(t, planResponse, dir, "1-plan", "response.json")
	same(t, refusedResponse, dir, "2-refused", "response.json")
	plugintest.Replay(t, newTool, dir, false)
}

// redRow names the row that this test binary runs when a test here started it.
const redRow = "PLUGINTEST_RED_ROW"

// TestWhatMustFailFails: each row fails, and says why. A failure ends the test it is in, so each row runs in a process
// of its own: this test again, with the row's name in the environment.
// Risk: a plugin's test is green over no cases, over an answer that changed, or over a case that another overwrote.
func TestWhatMustFailFails(t *testing.T) {
	t.Parallel()
	rows := []struct {
		name, want string
		run        func(t *testing.T)
	}{
		{"cases-none", "no case is given", func(t *testing.T) {
			plugintest.Cases(t, newTool, t.TempDir(), nil, false)
		}},
		{"cases-none-update", "no case is given", func(t *testing.T) {
			plugintest.Cases(t, newTool, t.TempDir(), nil, true)
		}},
		{"cases-request-differs", "request.json is not what the plugin makes now", func(t *testing.T) {
			dir := saved(t)
			write(t, strings.Replace(planRequest, "1.0.0", "1.0.1", 1), dir, "1-plan", "request.json")
			plugintest.Cases(t, newTool, dir, cases(), false)
		}},
		{"cases-response-differs", "response.json is not what the plugin makes now", func(t *testing.T) {
			dir := saved(t)
			write(t, planResponse, dir, "2-refused", "response.json")
			plugintest.Cases(t, newTool, dir, cases(), false)
		}},
		{"cases-not-saved", "3-new", func(t *testing.T) {
			dir := saved(t)
			plugintest.Cases(t, newTool, dir, append(cases(), plan("3-new", wire.ForConfig)), false)
		}},
		{"cases-name-twice", "the case 1-plan is given twice", func(t *testing.T) {
			plugintest.Cases(t, newTool, saved(t), append(cases(), plan("1-plan", wire.ForConfig)), false)
		}},
		{"cases-name-twice-update", "nothing was written", func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "cases")
			defer func() {
				if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
					t.Log("nothing was written")
				}
			}()
			plugintest.Cases(t, newTool, dir, append(cases(), plan("1-plan", wire.ForRun)), true)
		}},
		{"replay-none", "no case is in", func(t *testing.T) {
			plugintest.Replay(t, newTool, t.TempDir(), false)
		}},
		{"replay-none-update", "no case is in", func(t *testing.T) {
			plugintest.Replay(t, newTool, t.TempDir(), true)
		}},
		{"replay-no-folder", "not-there", func(t *testing.T) {
			plugintest.Replay(t, newTool, filepath.Join(t.TempDir(), "not-there"), false)
		}},
		{"replay-no-request", "request.json", func(t *testing.T) {
			dir := saved(t)
			if err := os.Mkdir(filepath.Join(dir, "3-empty"), 0o755); err != nil {
				t.Fatal(err)
			}
			plugintest.Replay(t, newTool, dir, false)
		}},
		{"replay-stray-file", filepath.Join("README.md", "request.json"), func(t *testing.T) {
			dir := saved(t)
			write(t, "the cases\n", dir, "README.md")
			plugintest.Replay(t, newTool, dir, false)
		}},
		{"replay-no-response", "response.json", func(t *testing.T) {
			dir := saved(t)
			if err := os.Remove(filepath.Join(dir, "1-plan", "response.json")); err != nil {
				t.Fatal(err)
			}
			plugintest.Replay(t, newTool, dir, false)
		}},
		{"replay-response-differs", "response.json is not what the plugin makes now", func(t *testing.T) {
			dir := saved(t)
			write(t, planResponse, dir, "2-refused", "response.json")
			plugintest.Replay(t, newTool, dir, false)
		}},
		{"replay-response-in-another-form", "response.json is not what the plugin makes now", func(t *testing.T) {
			dir := saved(t)
			write(t, `{"ok":{"steps":[],"final":true}}`+"\n", dir, "1-plan", "response.json")
			plugintest.Replay(t, newTool, dir, false)
		}},
		{"answer-no-plugin", "the plugin was not made: no such range", func(t *testing.T) {
			plugintest.Answer(t, func() (plugin.Plugin, error) { return nil, errors.New("no such range") }, []byte(planRequest))
		}},
	}
	if name := os.Getenv(redRow); name != "" {
		for _, r := range rows {
			if r.name == name {
				r.run(t)
			}
		}
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command(exe, "-test.run=^TestWhatMustFailFails$")
			cmd.Env = append(os.Environ(), redRow+"="+r.name)
			out, err := cmd.CombinedOutput()
			if exit := (*exec.ExitError)(nil); !errors.As(err, &exit) {
				t.Fatalf("the row ended with %v, and it must fail:\n%s", err, out)
			}
			if !strings.Contains(string(out), r.want) {
				t.Errorf("the row does not say %q:\n%s", r.want, out)
			}
		})
	}
}
