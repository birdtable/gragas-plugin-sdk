package declarative_test

import (
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/declarative"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

const jsonOutput = "    format: json\n    each: /issues\n    fields:\n      key: /rule\n      path: /file\n      line: /line\n"

// emptyRunForms is each output form of an adapter that names exit 1 and 2 as runs, with its stdout read: a report
// with one finding, and a report with none.
var emptyRunForms = []struct{ name, output, one, none string }{
	{
		name:   "json",
		output: jsonOutput,
		one:    `{"issues":[{"rule":"no-eval","file":"a.js","line":3}]}`,
		none:   `{"issues":[]}`,
	},
	{
		name:   "lines",
		output: "    format: lines\n    only_form: true\n    pattern: '^(?P<path>[^:]+):(?P<line>[0-9]+): (?P<key>[a-z-]+) (?P<message>.*)$'\n",
		one:    "a.js:3: no-eval eval is evil",
		none:   "error TS5083: Cannot read file.",
	},
	{
		name:   "sarif",
		output: "    format: sarif\n",
		one:    `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"lint-a"}},"results":[{"ruleId":"no-eval","message":{"text":"eval is evil"}}]}]}`,
		none:   `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"lint-a"}},"results":[]}]}`,
	},
}

func emptyRunPlugin(t *testing.T, output string) *declarative.Plugin {
	t.Helper()
	return withVariant(t, `, --out, "{output}", "{fixtures}"]`+"\n  output:\n"+jsonOutput,
		`, "{fixtures}"]`+"\n  output:\n    ran_codes: [0, 1, 2]\n"+output)
}

// TestARanCodeButZeroWithNoFindingIsNoRun: in each output form, a run that exited with a ran code that is not 0 and
// from whose output no finding is read did not run, with the first line of stderr, else of stdout, in the reason; the
// same code with a finding ran, and 0 with none is a clean run.
// Risk: a tool that failed with a code it also gives for findings is read as a tool that found nothing.
func TestARanCodeButZeroWithNoFindingIsNoRun(t *testing.T) {
	t.Parallel()
	for _, form := range emptyRunForms {
		t.Run(form.name, func(t *testing.T) {
			t.Parallel()
			p := emptyRunPlugin(t, form.output)
			read := func(exit int, stdout, stderr string) wire.FindingsResponse {
				t.Helper()
				r := runResult(exit, stdout)
				r.Stderr = &wire.Bytes{Data: []byte(stderr)}
				got, err := findingsOf(t, p, "/tmp/s1", r)
				if err != nil {
					t.Fatalf("exit %d: %v", exit, err)
				}
				return got
			}
			const head = "the tool exited 2 and no finding was read from its output, so it did not run"
			for name, c := range map[string]struct{ stdout, stderr, want string }{
				"stderr first":       {form.none, "\nno such project\nat line 2\n", head + ": no such project"},
				"else stdout":        {form.none, " \n", head + ": " + firstLine(form.none)},
				"neither":            {"", "", head},
				"the scratch is cut": {form.none, "cannot read /tmp/s1/tsconfig.json", head + ": cannot read tsconfig.json"},
			} {
				got := read(2, c.stdout, c.stderr)
				if got.Ran || got.Findings == nil || len(got.Findings) != 0 || got.Why != c.want {
					t.Errorf("%s: ran %v, %d findings, why %q, want %q", name, got.Ran, len(got.Findings), got.Why, c.want)
				}
			}
			if got := read(2, form.one, "a warning"); !got.Ran || len(got.Findings) != 1 {
				t.Errorf("exit 2 with a finding: %+v", got)
			}
			if got := read(0, form.none, "a warning"); !got.Ran || len(got.Findings) != 0 {
				t.Errorf("exit 0 with none: %+v", got)
			}
		})
	}
}

// TestARanCodeButZeroWithNothingToReadIsNoRun: the same holds where there is nothing the form can read: output that
// is not of the form, and an output file the run never wrote. With exit 0 each stays unreadable.
func TestARanCodeButZeroWithNothingToReadIsNoRun(t *testing.T) {
	t.Parallel()
	printed := emptyRunPlugin(t, jsonOutput)
	got, err := findingsOf(t, printed, "", runResult(1, "Oops: no config found\n"))
	if want := "the tool exited 1 and no finding was read from its output, so it did not run: Oops: no config found"; err != nil || got.Ran || got.Why != want {
		t.Errorf("output of no form: %+v, %v", got, err)
	}
	_, err = findingsOf(t, printed, "", runResult(0, "Oops"))
	unreadableAt(t, "output of no form, exit 0", err, "/have/0/stdout")
	filed := withVariant(t, "  output:\n    format: json\n", "  output:\n    format: json\n    ran_codes: [0, 1]\n")
	got, err = findingsOf(t, filed, "", runResult(1, "gave up\n"))
	if want := "the tool exited 1 and no finding was read from its output, so it did not run: gave up"; err != nil || got.Ran || got.Why != want {
		t.Errorf("no output file: %+v, %v", got, err)
	}
	_, err = findingsOf(t, filed, "", runResult(0, ""))
	unreadableAt(t, "no output file, exit 0", err, "/have/0/files")
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
