package declarative

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/birdtable/gragas-plugin-sdk/scratch"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// The most of a failed tool's stderr a message carries: its first lines, each cut at a number of bytes, so that
// the whole stays inside the contract's 2048 bytes of a message.
const (
	stderrLines = 10
	stderrLine  = 180
)

// stderrOf is the first lines of what a run wrote to stderr, to follow the words that say how it ended: a colon,
// then each line that holds something on a line of its own, its control and format characters removed, its tabs
// spaces and its bytes that are no UTF-8 a "?", cut of the scratch folder. Empty when the run wrote nothing to show.
func stderrOf(r *wire.Result, dir string) string {
	if r.Stderr == nil {
		return ""
	}
	var out strings.Builder
	kept := 0
	for line := range strings.SplitSeq(scratch.Text(strings.ToValidUTF8(string(r.Stderr.Raw()), "?"), dir), "\n") {
		if line = shownLine(line); line == "" {
			continue
		}
		if kept == 0 {
			out.WriteString("; its stderr began:")
		}
		out.WriteByte('\n')
		out.WriteString(line)
		if kept++; kept == stderrLines {
			break
		}
	}
	return out.String()
}

// noFinding is the answer for a run that exited with a ran code that is not 0 and gave no finding: it did not run.
// The reason ends with the first line that holds something of its stderr, else of its stdout, cut of the scratch folder.
func noFinding(r *wire.Result, dir string) wire.FindingsResponse {
	why := "the tool exited " + exitOf(r) + " and no finding was read from its output, so it did not run"
	for _, b := range []*wire.Bytes{r.Stderr, r.Stdout} {
		if b == nil {
			continue
		}
		if line := firstShown(scratch.Text(strings.ToValidUTF8(string(b.Raw()), "?"), dir)); line != "" {
			why += ": " + line
			break
		}
	}
	return wire.FindingsResponse{Ran: false, Why: why, Findings: []wire.Finding{}}
}

// firstShown is the first line of s that a message can carry, or "".
func firstShown(s string) string {
	for line := range strings.SplitSeq(s, "\n") {
		if line = shownLine(line); line != "" {
			return line
		}
	}
	return ""
}

// shownLine is one line of stderr as a message carries it.
func shownLine(s string) string {
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp):
			return -1
		}
		return r
	}, s))
	if len(s) <= stderrLine {
		return s
	}
	cut := stderrLine
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}
