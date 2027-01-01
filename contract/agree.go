package contract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Features is the features of the contract this SDK is written for, sorted. Contract 4 has twenty-five:
// built-results, the prints of the plan in a compare request (results, built_results); cache-vars, a grant's
// cache_vars; compare-unseen, the files a comparison could not see whole (compare.response, unseen);
// config-at-repository, the manifest's config.at_repository; entry-checker, the checker code of an entry's rules
// (preset_entry, checker); entry-except, an entry's exceptions for some files (entries.response, except);
// files-read, the fixtures a run read (findings.response, read); go-module, the manifest's wiring.go_module;
// installed-at, installed-link and version-ends-at, the manifest's members of those names; judges, wiring.judges;
// members-add, members_add; no-program, a plugin that starts no program; off-entries, a build entry switched off
// (preset_entry, off); pair-trees, the manifest's pair_trees; placed-held, the files gragas placed and those the
// project's export holds (entries.request.placed, entries.response.held); quoted-glob, a glob in double quotes in a
// run line or a baseline command; read-names, a read step that asks for names (read, names); refusal-list, every
// refusal of a build in one error (error, refusals); root-file, the manifest's root_file; run-line-config,
// wiring.run_line_config; run-line-shown, wiring.run_line_shown; tool-baseline, the manifest's baseline; and
// waive-rule, a waive comment that names the tool's rule (waive, name_separator).
func Features() []string {
	return []string{"built-results", "cache-vars", "compare-unseen", "config-at-repository", "entry-checker", "entry-except", "files-read", "go-module", "installed-at", "installed-link", "judges", "members-add", "no-program", "off-entries", "pair-trees", "placed-held", "quoted-glob", "read-names", "refusal-list", "root-file", "run-line-config", "run-line-shown", "tool-baseline", "version-ends-at", "waive-rule"}
}

// Agree holds this SDK's contract number and features to what a gragas prints for
// `gragas plugin contract --json`: one document with the number and the sorted list of features.
// A difference is an error that names both values, so the push that finds it says what drifted.
// A gragas run with a private names list set (GRAGAS_NAMES_FILE) also puts names_hidden first in every document it
// prints; that one member is taken and not read, and every other unknown one is refused.
func Agree(doc []byte) error {
	var got struct {
		Contract *int      `json:"contract"`
		Features *[]string `json:"features"`
		Hidden   bool      `json:"names_hidden"`
	}
	dec := json.NewDecoder(bytes.NewReader(doc))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&got); err != nil {
		return fmt.Errorf("the pinned gragas's contract document is not one this check reads: %v", err)
	}
	if got.Contract == nil || got.Features == nil {
		return fmt.Errorf("the pinned gragas's contract document lacks the contract number or the features")
	}
	if *got.Contract != Version {
		return fmt.Errorf("contract number: the SDK is written for %d, the pinned gragas speaks %d", Version, *got.Contract)
	}
	if want := Features(); !slices.Equal(want, *got.Features) {
		return fmt.Errorf("contract features: the SDK has [%s], the pinned gragas has [%s]", strings.Join(want, ", "), strings.Join(*got.Features, ", "))
	}
	return nil
}
