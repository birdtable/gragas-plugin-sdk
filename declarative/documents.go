package declarative

import (
	"fmt"
	"strings"

	"github.com/birdtable/gragas-plugin-sdk/declarative/internal/model"
	"github.com/birdtable/gragas-plugin-sdk/declarative/internal/ordered"
	"github.com/birdtable/gragas-plugin-sdk/plugin"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// This file is the read of a file of documents (a config read whose files name documents: true): a tool that keeps all its entries in
// one YAML file, each entry a document of it, opened by a --- line. The one file is read through the Tree port by the caller, as the
// project config of a files read is, and each document is read as an entry file is: one mapping, by the read's entry map.
//
//	round 0, the file not in the request's config set:  read it, not final.
//	round 1, it has been read, or round 0, in the set:  no steps, final.
//
// A project with no such file is a fact about the project: no steps, and Entries then answers no entries.

// splitDocuments is the documents of a YAML file, as the text of each, in order. A document is opened by a line that is exactly ---
// (a comment or blanks after it may follow); the text before the first such line is the first document where it holds more than
// comments and blanks. A document of only comments and blanks holds no entry and is passed over. A --- line that carries text after it
// (a document opened with content on its own line) and a ... line, which ends a document, are refused, never guessed.
func splitDocuments(data []byte) ([]string, error) {
	var docs []string
	var cur []string
	flush := func() {
		blank := true
		for _, l := range cur {
			if t := strings.TrimSpace(l); t != "" && !strings.HasPrefix(t, "#") {
				blank = false
				break
			}
		}
		if !blank {
			docs = append(docs, strings.Join(cur, "\n")+"\n")
		}
		cur = nil
	}
	for i, l := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		switch {
		case strings.TrimRight(l, " \t") == "---" || strings.HasPrefix(l, "--- #") || strings.HasPrefix(l, "---\t#"):
			flush()
		case strings.HasPrefix(l, "---") && (len(l) == 3 || l[3] == ' ' || l[3] == '\t'):
			return nil, fmt.Errorf("line %d opens a document with text after the ---, which this reader does not read: the document starts on the next line", i+1)
		case strings.HasPrefix(l, "...") && (len(l) == 3 || l[3] == ' ' || l[3] == '\t'):
			return nil, fmt.Errorf("line %d is a ... document end, which this reader does not read: a document ends where the next --- opens", i+1)
		default:
			cur = append(cur, l)
		}
	}
	flush()
	return docs, nil
}

// readDocumentEntries reads the entries of a file of documents, each document one mapping read by the read's entry map, in the order of
// the file. A document that is not one mapping, more than MaxEntryFiles documents, more than MaxPrinted bytes and more than MaxFindings
// entries are refused, never read as no entry.
func readDocumentEntries(c model.ConfigRead, name string, data []byte) ([]entry, error) {
	if len(data) > MaxPrinted {
		return nil, fmt.Errorf("%s holds more than the %d bytes read", name, MaxPrinted)
	}
	docs, err := splitDocuments(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if len(docs) > MaxEntryFiles {
		return nil, fmt.Errorf("%s holds %d documents, over the %d read", name, len(docs), MaxEntryFiles)
	}
	var out []entry
	for i, text := range docs {
		v, err := configDocument(c.Format, []byte(text))
		if err != nil {
			return nil, fmt.Errorf("%s, document %d: %w", name, i+1, err)
		}
		if _, ok := v.(*ordered.Map); !ok {
			return nil, fmt.Errorf("%s, document %d is not one mapping, so it holds no entry the read can name", name, i+1)
		}
		typed, err := entriesOf(c, []any{v})
		if err != nil {
			return nil, fmt.Errorf("%s, document %d: %w", name, i+1, err)
		}
		if len(out)+len(typed) > MaxFindings {
			return nil, fmt.Errorf("%s holds more than %d entries", name, MaxFindings)
		}
		out = append(out, typed...)
	}
	return out, nil
}

// planDocuments is Plan for a config read of a file of documents, in the rounds above.
func (p *Plugin) planDocuments(c model.ConfigRead, req wire.PlanRequest) (wire.PlanResponse, error) {
	if req.Round > 1 {
		return wire.PlanResponse{}, plugin.Unsupportedf("a plan has rounds 0 and 1, and round %d was asked", req.Round)
	}
	name, data, at, found := projectConfig(c, req.Config, req.Have)
	if found {
		// A file that does not read is refused where it was given (round 0, the config in the request) and unreadable where it was asked
		// for (round 1), as a files read treats its config; a plan that is final over a file no entry can be read from would only move the fault.
		if _, err := readDocumentEntries(c, name, data); err != nil {
			if req.Round == 0 {
				return wire.PlanResponse{}, plugin.Refusedf(at, "%v", err)
			}
			return wire.PlanResponse{}, plugin.Unreadablef(at, "%v", err)
		}
		return wire.PlanResponse{Steps: []wire.Step{}, Final: true}, nil
	}
	if req.Round == 1 {
		return wire.PlanResponse{Steps: []wire.Step{}, Final: true}, nil
	}
	if bad := strings.IndexAny(name, globChars); bad >= 0 {
		return wire.PlanResponse{}, plugin.Refusedf("", "%s holds the glob character %q: a file is read by its name", name, name[bad])
	}
	return wire.PlanResponse{Steps: []wire.Step{{Read: &wire.Read{Glob: name}}}, Final: false}, nil
}

// entriesFromDocuments is Entries for a config read of a file of documents: each document one entry, its key the document's own. A document
// that is not one mapping, an entry that names no severity where the adapter has no default, a severity that is no level and one key
// in two documents are each unreadable. No such file in the request is no entries.
func (p *Plugin) entriesFromDocuments(c model.ConfigRead, req wire.EntriesRequest) (wire.EntriesResponse, error) {
	out := wire.EntriesResponse{Entries: []wire.Entry{}}
	name, data, at, found := projectConfig(c, req.Config, req.Have)
	if !found {
		return out, nil
	}
	typed, err := readDocumentEntries(c, name, data)
	if err != nil {
		return wire.EntriesResponse{}, plugin.Unreadablef(at, "%v", err)
	}
	seen := map[string]bool{}
	for _, e := range typed {
		if seen[e.Key] {
			return wire.EntriesResponse{}, plugin.Unreadablef(at, "the key %q is in two documents of %s: each key stands once", e.Key, name)
		}
		seen[e.Key] = true
		if e.Severity == "" && p.ad.Severities.Default == "" {
			return wire.EntriesResponse{}, plugin.Unreadablef(at, "the document of %q names no severity, and the adapter has no default for one that names none", e.Key)
		}
		w, err := p.wireEntry(e, at, p.ad.Severities.Default)
		if err != nil {
			return wire.EntriesResponse{}, err
		}
		out.Entries = append(out.Entries, w)
	}
	return out, nil
}
