package contract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Features is the features of the contract this SDK is written for, sorted. Contract 4 has fifteen:
// built-results, the prints of the plan in a compare request (results, built_results), cache-vars, a grant's cache_vars in the manifest, compare-unseen, the files a comparison
// could not see whole (compare.response, unseen), entry-except, an entry's exceptions for some files (wire.schema.json,
// entries.response, except), files-read, the fixtures a run read (findings.response, read), members-add, the manifest's members_add, installed-at, the manifest's installed_at, off-entries, a build
// entry switched off (preset_entry, off), pair-trees, the manifest's pair_trees, read-names, a read step that asks
// for names (read, names), refusal-list, every refusal of a build in one error (error, refusals), tool-baseline,
// the manifest's baseline, waive-rule, a waive comment that names the tool's rule (waive, name_separator), judges,
// the manifest's wiring.judges, and quoted-glob, a glob in double quotes in a run line or a baseline command.
func Features() []string {
	return []string{"built-results", "cache-vars", "compare-unseen", "entry-except", "files-read", "installed-at", "judges", "members-add", "off-entries", "pair-trees", "quoted-glob", "read-names", "refusal-list", "tool-baseline", "waive-rule"}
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
