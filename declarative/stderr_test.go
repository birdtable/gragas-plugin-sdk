package declarative_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// TestAFailedRunsStderrIsCutOfTheScratchFolder: the lines a failed run's message carries name a file under the scratch
// folder by its path in it, for entries and for findings.
// Risk: a message holds a folder of one machine and one run, and two runs of the same fault read as different.
func TestAFailedRunsStderrIsCutOfTheScratchFolder(t *testing.T) {
	t.Parallel()
	p := newPlugin(t, "testdata/clean.yaml")
	r := runResult(13, "")
	r.Stderr = &wire.Bytes{Data: []byte("cannot read /tmp/s1/src/a.js\n")}
	const want = "; its stderr began:\ncannot read src/a.js"
	_, err := p.Entries(wire.EntriesRequest{Gathered: wire.Gathered{ToolVersion: "2.3.0", Scratch: "/tmp/s1", Config: []wire.Config{}, Have: []wire.Result{r}}, Target: "source"})
	var we *wire.Error
	if !errors.As(err, &we) || !strings.HasSuffix(we.Message, want) {
		t.Errorf("entries: %v, want it to end %q", err, want)
	}
	found, err := findingsOf(t, p, "/tmp/s1", r)
	if err != nil || found.Ran || !strings.HasSuffix(found.Why, want) {
		t.Errorf("findings: %+v, %v, want it to end %q", found, err, want)
	}
}

// TestAFailedRunSaysItsStderr: a run that failed is answered with its exit code and the first lines of its stderr,
// one line each, with no control character, each line and their number held, by entries and by findings; one that
// wrote nothing is answered with the code alone.
// Risk: a tool that fails on another machine says only a number, and nobody can tell why.
func TestAFailedRunSaysItsStderr(t *testing.T) {
	t.Parallel()
	p := newPlugin(t, "testdata/clean.yaml")
	said := func(stderr string) string {
		t.Helper()
		r := runResult(13, "")
		r.Stderr = &wire.Bytes{Data: []byte(stderr)}
		_, err := entriesOf(t, p, r)
		unreadableAt(t, "a failed run", err, "/have/0/stdout")
		var we *wire.Error
		if !errors.As(err, &we) {
			t.Fatalf("%v is no wire error", err)
		}
		return we.Message
	}
	const head = "the tool exited 13 printing its config"
	if got := said(" \r\n\n"); got != head {
		t.Errorf("no stderr: %q", got)
	}
	const want = head + "; its stderr began:\nWarning: unsettled\n[31mat x\n? y"
	if got := said("Warning:\tunsettled\r\n\n\x1b[31mat x\x00\u202e\n\xff y\n"); got != want {
		t.Errorf("message = %q, want %q", got, want)
	}
	var long strings.Builder
	for i := range 40 {
		long.WriteString(strconv.Itoa(i) + " " + strings.Repeat("é", 500) + "\n")
	}
	got := said(long.String())
	lines := strings.Split(got, "\n")
	if len(lines) != 11 || len(got) > 2048 || !strings.HasPrefix(lines[10], "9 é") {
		t.Errorf("%d lines, %d bytes", len(lines), len(got))
	}
	for _, l := range lines[1:] {
		if len(l) > 180 || !strings.HasSuffix(l, "é") {
			t.Errorf("a line of %d bytes ends %q", len(l), l[max(0, len(l)-4):])
		}
	}
	r := runResult(13, "")
	r.Stderr = &wire.Bytes{Data: []byte("no such module\n")}
	found, err := p.Findings(wire.FindingsRequest{Gathered: wire.Gathered{ToolVersion: "2.3.0", Config: []wire.Config{}, Have: []wire.Result{r}}})
	if err != nil || found.Ran || !strings.HasSuffix(found.Why, "codes that mean it ran; its stderr began:\nno such module") {
		t.Errorf("findings: %+v, %v", found, err)
	}
}
