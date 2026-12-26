package declarative_test

import (
	"errors"
	"strings"

	"github.com/birdtable/gragas-plugin-sdk/declarative"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

// The writer's rows are of entries in and files out. These are that view of build: one package at the root, its
// entries held to no files, what is not done read back as "<rule>: <why>", and a refusal's pointer into the
// package read as one into the entries.

type presetRequest struct {
	ToolVersion, Mark string
	Inputs            []wire.File
	Entries           []wire.PresetEntry
}

type presetFile struct{ Path, Text string }

type presetResponse struct {
	Files []presetFile
	Notes []string
}

func rootBuild(r presetRequest) wire.BuildRequest {
	entries := []wire.BuildEntry{}
	for _, e := range r.Entries {
		entries = append(entries, wire.BuildEntry{PresetEntry: e, Files: []string{}, Exempt: []string{}})
	}
	return wire.BuildRequest{ToolVersion: r.ToolVersion, VersionFrom: wire.VersionManifest, Mark: r.Mark, Inputs: r.Inputs,
		Packages: []wire.BuildPackage{{Tags: []string{}, Entries: entries}}}
}

func built(p *declarative.Plugin, r presetRequest) (presetResponse, error) {
	resp, err := p.Build(rootBuild(r))
	if err != nil {
		var e *wire.Error
		if errors.As(err, &e) {
			e.Path = strings.TrimPrefix(e.Path, "/packages/0")
		}
		return presetResponse{}, err
	}
	var out presetResponse
	for _, f := range resp.Files {
		out.Files = append(out.Files, presetFile{f.Path, f.Text})
	}
	for _, n := range resp.NotDone {
		out.Notes = append(out.Notes, n.Rule+": "+n.Why)
	}
	return out, nil
}
