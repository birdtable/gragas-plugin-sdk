package contract_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/contract"
)

func TestAgree(t *testing.T) {
	const (
		all   = `"built-results","cache-vars","compare-unseen","config-at-repository","entry-checker","entry-except","files-read","go-module","installed-at","installed-link","judges","members-add","no-program","off-entries","pair-trees","placed-held","quoted-glob","read-names","refusal-list","root-file","run-line-config","run-line-shown","tool-baseline","version-ends-at","waive-rule"`
		more  = `"built-results","cache-vars","compare-unseen","config-at-repository","entry-checker","entry-except","files-read","go-module","installed-at","installed-link","judges","members-add","no-program","off-entries","pair-trees","placed-held","quoted-glob","read-names","refusal-list","root-file","run-line-config","run-line-shown","streams","tool-baseline","version-ends-at","waive-rule"`
		named = "built-results, cache-vars, compare-unseen, config-at-repository, entry-checker, entry-except, files-read, go-module, installed-at, installed-link, judges, members-add, no-program, off-entries, pair-trees, placed-held, quoted-glob, read-names, refusal-list, root-file, run-line-config, run-line-shown, tool-baseline, version-ends-at, waive-rule"
	)
	for _, c := range []struct{ name, doc, want string }{
		{"the same", `{"contract":4,"features":[` + all + `]}`, ""},
		{"the number off by one", `{"contract":1,"features":[` + all + `]}`, "the SDK is written for 4, the pinned gragas speaks 1"},
		{"a feature the SDK lacks", `{"contract":4,"features":[` + more + `]}`, "the SDK has [" + named + "], the pinned gragas has [built-results, cache-vars, compare-unseen, config-at-repository, entry-checker, entry-except, files-read, go-module, installed-at, installed-link, judges, members-add, no-program, off-entries, pair-trees, placed-held, quoted-glob, read-names, refusal-list, root-file, run-line-config, run-line-shown, streams, tool-baseline, version-ends-at, waive-rule]"},
		{"a feature the gragas lacks", `{"contract":4,"features":[]}`, "the SDK has [" + named + "], the pinned gragas has []"},
		{"a gragas without run-line-config", `{"contract":4,"features":[` + strings.Replace(all, `"run-line-config",`, "", 1) + `]}`, "the pinned gragas has [built-results, cache-vars, compare-unseen, config-at-repository, entry-checker, entry-except, files-read, go-module, installed-at, installed-link, judges, members-add, no-program, off-entries, pair-trees, placed-held, quoted-glob, read-names, refusal-list, root-file, run-line-shown, tool-baseline, version-ends-at, waive-rule]"},
		{"no features key", `{"contract":4}`, "lacks"},
		{"not a document", `x`, "not one this check reads"},
		{"names hidden", `{"names_hidden":true,"contract":4,"features":[` + all + `]}`, ""},
		{"names hidden and a feature off", `{"names_hidden":true,"contract":4,"features":[]}`, "the pinned gragas has []"},
		{"names hidden that is no bool", `{"names_hidden":"yes","contract":4,"features":[` + all + `]}`, "not one this check reads"},
		{"an unknown key beside names hidden", `{"names_hidden":true,"contract":4,"features":[` + all + `],"more":1}`, "not one this check reads"},
		{"an unknown key", `{"contract":4,"features":[` + all + `],"more":1}`, "not one this check reads"},
	} {
		err := contract.Agree([]byte(c.doc))
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: %v", c.name, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s: err = %v, want it to hold %q", c.name, err, c.want)
		}
	}
}

// TestTheFeaturesAreSortedAndEachOnce: Agree compares the lists in order, so Features must be the sorted set
// gragas prints.
func TestTheFeaturesAreSortedAndEachOnce(t *testing.T) {
	t.Parallel()
	f := contract.Features()
	if !slices.IsSorted(f) || len(slices.Compact(slices.Clone(f))) != len(f) {
		t.Errorf("Features() = %v, want sorted and each once", f)
	}
}

// TestCacheVarsIsAGrantFieldOfTheManifestCopy: the feature cache-vars is a grant's cache_vars, so the manifest
// schema this SDK holds defines cacheVars and every grant shape refers to it.
func TestCacheVarsIsAGrantFieldOfTheManifestCopy(t *testing.T) {
	t.Parallel()
	if !slices.Contains(contract.Features(), "cache-vars") {
		t.Fatalf("Features() = %v, want cache-vars", contract.Features())
	}
	var doc struct {
		Defs map[string]struct {
			Type     string `json:"type"`
			MinItems int    `json:"minItems"`
			MaxItems int    `json:"maxItems"`
			Items    struct {
				Pattern string `json:"pattern"`
			} `json:"items"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(contract.Manifest(), &doc); err != nil {
		t.Fatal(err)
	}
	cv, ok := doc.Defs["cacheVars"]
	if !ok {
		t.Fatal("the manifest copy has no $defs cacheVars")
	}
	if cv.Type != "array" || cv.MinItems != 1 || cv.MaxItems != 8 || !strings.Contains(cv.Items.Pattern, "CACHE") {
		t.Errorf("cacheVars = %+v, want an array of 1 to 8 names that hold CACHE", cv)
	}
	if n := strings.Count(string(contract.Manifest()), `"$ref": "#/$defs/cacheVars"`); n == 0 {
		t.Error("no grant of the manifest copy refers to cacheVars")
	}
}
