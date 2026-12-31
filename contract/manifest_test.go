package contract_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/contract"
)

func manifestValidator(t *testing.T) *validator {
	t.Helper()
	v, err := newValidator(contract.Manifest())
	if err != nil {
		t.Fatalf("the manifest schema is not read by the test validator: %v", err)
	}
	return v
}

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "manifests", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// mutate is the fixture with edit applied to its members.
func mutate(t *testing.T, name string, edit func(m map[string]any)) []byte {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(fixture(t, name), &m); err != nil {
		t.Fatal(err)
	}
	edit(m)
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// faultsOf is what the tool form of the schema says of doc: the oneOf at the root hides which member a fault is of.
func faultsOf(t *testing.T, v *validator, doc []byte) []string {
	t.Helper()
	faults, err := v.against("#/$defs/tool", doc)
	if err != nil {
		t.Fatal(err)
	}
	return faults
}

func wantRefused(t *testing.T, v *validator, doc []byte, fragment string) {
	t.Helper()
	got := faultsOf(t, v, doc)
	if len(got) == 0 {
		t.Fatalf("the manifest is valid, and must be refused for %q", fragment)
	}
	if !strings.Contains(strings.Join(got, "\n"), fragment) {
		t.Fatalf("refused, but not for %q: %v", fragment, got)
	}
}

// TestAV4JSONManifestValidatesAndAYAMLOrContract2OneIsRefused: each fixture manifest is valid by the whole schema,
// and the line of contract 2 and the YAML text are each refused. Planted failure: the schema's contract const
// moved back to 2, or the fixture holding a member the schema lacks.
func TestAV4JSONManifestValidatesAndAYAMLOrContract2OneIsRefused(t *testing.T) {
	t.Parallel()
	v := manifestValidator(t)
	for _, name := range []string{"golangci-lint", "ast-grep", "gitleaks", "go-tool", "go-vet", "go-tool-located", "eslint"} {
		faults, err := v.Check(fixture(t, name+".json"))
		if err != nil || len(faults) != 0 {
			t.Errorf("%s.json is refused: %v %v", name, faults, err)
		}
	}
	if _, err := v.Check(fixture(t, "plugin.yaml")); err == nil || !strings.Contains(err.Error(), "not JSON") {
		t.Errorf("a YAML manifest is read as JSON: %v", err)
	}
	if faults, _ := v.Check(fixture(t, "contract-2.json")); len(faults) == 0 {
		t.Error("a manifest of contract 2 is valid")
	}
	wantRefused(t, v, fixture(t, "contract-2.json"), "/contract: value must be 4")
	wantRefused(t, v, mutate(t, "go-vet.json", func(m map[string]any) { m["plugins"] = true }), "additional properties 'plugins' not allowed")
}

// TestAManifestMayNameTheConfigFilesItsToolRunsAsCode: code_configs, a list of file names alone, is taken, empty
// too, and go-vet.json without it is read as before; a path, a repeated name and a string are each refused.
func TestAManifestMayNameTheConfigFilesItsToolRunsAsCode(t *testing.T) {
	t.Parallel()
	v := manifestValidator(t)
	named := func(names any) []byte {
		return mutate(t, "go-vet.json", func(m map[string]any) { m["code_configs"] = names })
	}
	for name, doc := range map[string][]byte{
		"left out": fixture(t, "go-vet.json"),
		"empty":    named([]any{}),
		"named":    named([]any{"lint.config.js", ".lintrc"}),
	} {
		if faults, err := v.Check(doc); err != nil || len(faults) != 0 {
			t.Errorf("%s is refused: %v %v", name, faults, err)
		}
	}
	wantRefused(t, v, named([]any{"sub/lint.config.js"}), "/code_configs/0")
	wantRefused(t, v, named([]any{"lint.config.js", "lint.config.js"}), "/code_configs")
	wantRefused(t, v, named("lint.config.js"), "/code_configs")
}

// TestDeliveryIsChosenByAProjectsFile: ast-grep's placed file is named by a key of the project's own config, a
// pointer, and the form says whether it is a string or a list; a setting with both forms' keys is refused.
func TestDeliveryIsChosenByAProjectsFile(t *testing.T) {
	t.Parallel()
	v := manifestValidator(t)
	wantRefused(t, v, mutate(t, "ast-grep.json", func(m map[string]any) {
		m["setting"] = map[string]any{"file": "rules.yml", "at": "/ruleDirs", "form": "tuple"}
	}), "/setting")
	wantRefused(t, v, mutate(t, "ast-grep.json", func(m map[string]any) {
		m["setting"] = map[string]any{"file": "rules.yml", "at": "/ruleDirs", "form": "list", "argv": []any{"-c", "{file}"}}
	}), "/setting: 'oneOf' failed")
	wantRefused(t, v, mutate(t, "ast-grep.json", func(m map[string]any) { m["delivery"] = "somewhere" }), "/delivery")
}

// TestPlaceDrawsOnABuildOp: gitleaks provides build, and its placed file is one build may answer; an empty
// place is refused, since a plugin with nothing to place leaves the key out.
func TestPlaceDrawsOnABuildOp(t *testing.T) {
	t.Parallel()
	v := manifestValidator(t)
	wantRefused(t, v, mutate(t, "gitleaks.json", func(m map[string]any) { m["place"] = []any{} }), "/place: minItems: got 0")
	wantRefused(t, v, mutate(t, "gitleaks.json", func(m map[string]any) { m["place"] = []any{"../gitleaks.toml"} }), "/place/0")
	wantRefused(t, v, mutate(t, "gitleaks.json", func(m map[string]any) { m["provides"] = []any{"plan", "polish"} }), "/provides/1")
}

// TestAPrintedRunLineMayHoldOneCommandSubstitution: $(go tool {tool}) is a run line; a backtick, a semicolon and
// a bare $ are each refused.
func TestAPrintedRunLineMayHoldOneCommandSubstitution(t *testing.T) {
	t.Parallel()
	v := manifestValidator(t)
	for _, line := range []string{"`go tool {tool}`", "go tool {tool}; rm x", "echo $HOME", "$(go tool {tool}"} {
		wantRefused(t, v, mutate(t, "go-tool.json", func(m map[string]any) {
			m["wiring"].(map[string]any)["run_line"] = line
		}), "/wiring/run_line")
	}
}

// TestTheInstallRaisesGoSentenceIsAFactAndNothingElse: install_raises takes go alone, once.
func TestTheInstallRaisesGoSentenceIsAFactAndNothingElse(t *testing.T) {
	t.Parallel()
	v := manifestValidator(t)
	for _, raises := range [][]any{{"node"}, {"go", "go"}, {}} {
		wantRefused(t, v, mutate(t, "go-tool.json", func(m map[string]any) {
			m["wiring"].(map[string]any)["install_raises"] = raises
		}), "/wiring/install_raises")
	}
}

// TestNothingToPlaceNothingToExtendIsDeliveryNone: go vet's manifest says delivery none and holds no place;
// the schema refuses a delivery outside extend, place and none, and an empty place.
func TestNothingToPlaceNothingToExtendIsDeliveryNone(t *testing.T) {
	t.Parallel()
	v := manifestValidator(t)
	var m map[string]any
	if err := json.Unmarshal(fixture(t, "go-vet.json"), &m); err != nil {
		t.Fatal(err)
	}
	if m["delivery"] != "none" || m["extends"] != false || m["place"] != nil {
		t.Errorf("go-vet.json is not the nothing-to-place form: %v", m)
	}
	wantRefused(t, v, mutate(t, "go-vet.json", func(m map[string]any) { delete(m, "delivery") }), "missing property 'delivery'")
	wantRefused(t, v, mutate(t, "go-vet.json", func(m map[string]any) { m["place"] = []any{} }), "/place: minItems: got 0")
}

// TestALocatorIsInToolsGoModAndGoSum: a Go tool's locator names a modfile and a module, and gragas reads the hash
// from the go.sum beside it; a locator with a key of the other form, or no module, is refused.
func TestALocatorIsInToolsGoModAndGoSum(t *testing.T) {
	t.Parallel()
	v := manifestValidator(t)
	var m map[string]any
	if err := json.Unmarshal(fixture(t, "go-tool-located.json"), &m); err != nil {
		t.Fatal(err)
	}
	if loc := m["locate"].(map[string]any); loc["modfile"] != "tools/go.mod" {
		t.Errorf("the locator is not in tools/go.mod: %v", loc)
	}
	wantRefused(t, v, mutate(t, "go-tool-located.json", func(m map[string]any) {
		m["locate"] = map[string]any{"modfile": "tools/go.mod"}
	}), "/locate: 'oneOf' failed")
	wantRefused(t, v, mutate(t, "go-tool-located.json", func(m map[string]any) {
		m["locate"] = map[string]any{"modfile": "/tools/go.mod", "module": "example.com/go-tool"}
	}), "/locate: 'oneOf' failed")
	wantRefused(t, v, mutate(t, "go-tool-located.json", func(m map[string]any) {
		m["locate"] = map[string]any{"modfile": "tools/go.mod", "module": "example.com/go-tool", "name": "/name", "version": "/version", "manifest": "package.json"}
	}), "/locate: 'oneOf' failed")
}

// TestAnEslintManifestNamesWhereItsConfigResolvesFrom: eslint's manifest holds the package locator and the folder its
// config resolves from; a folder outside the project is refused, and so is contract 3's wiring.import, since the line
// a project adds is one build answers.
func TestAnEslintManifestNamesWhereItsConfigResolvesFrom(t *testing.T) {
	t.Parallel()
	v := manifestValidator(t)
	wantRefused(t, v, mutate(t, "eslint.json", func(m map[string]any) {
		m["wiring"] = map[string]any{"import": map[string]any{"at": "/extends", "form": "list", "target": "{build}"}}
	}), "/wiring")
	wantRefused(t, v, mutate(t, "eslint.json", func(m map[string]any) { m["resolve_from"] = "../node_modules" }), "/resolve_from")
}

// TestAManifestMayNameWhereAPackageManagerPutsItsTool: installed_at, paths that hold {version} once, is taken; an
// empty list, a repeat, a 17th path and a path that leaves the project or has no {version} are each refused. Planted
// failure: the member left out of the schema, or its pattern loosened.
func TestAManifestMayNameWhereAPackageManagerPutsItsTool(t *testing.T) {
	t.Parallel()
	v := manifestValidator(t)
	at := func(paths ...any) []byte {
		return mutate(t, "eslint.json", func(m map[string]any) { m["installed_at"] = append([]any{}, paths...) })
	}
	if faults, err := v.Check(at(".venv/lib/python3.13/site-packages/tool-{version}.dist-info", "node_modules/.pnpm/eslint@{version}/node_modules/eslint")); err != nil || len(faults) != 0 {
		t.Errorf("installed_at is refused: %v %v", faults, err)
	}
	wantRefused(t, v, at(), "/installed_at")
	wantRefused(t, v, at("a/{version}", "a/{version}"), "/installed_at")
	var many []any
	for i := range 17 {
		many = append(many, strings.Repeat("a", i+1)+"-{version}")
	}
	wantRefused(t, v, at(many...), "/installed_at")
	for _, path := range []string{"a/b", "../{version}", "/a/{version}", "a/{version}/{version}", "a/*/{version}", "a/{version}" + strings.Repeat("a", 256)} {
		wantRefused(t, v, at(path), "/installed_at/0")
	}
}

// TestAPluginThatStartsNoProgramHoldsAnEmptyListOfGrants: a manifest that needs no-program holds programs as an
// empty list, and no manifest may leave the key out. Which plugins may hold it empty is the opener's to say.
func TestAPluginThatStartsNoProgramHoldsAnEmptyListOfGrants(t *testing.T) {
	t.Parallel()
	v := manifestValidator(t)
	none := mutate(t, "eslint.json", func(m map[string]any) {
		needs, _ := m["needs"].([]any)
		m["needs"], m["programs"] = append(needs, "no-program"), []any{}
	})
	if faults := faultsOf(t, v, none); len(faults) != 0 {
		t.Errorf("a manifest with no grant is refused: %v", faults)
	}
	wantRefused(t, v, mutate(t, "eslint.json", func(m map[string]any) { delete(m, "programs") }), "missing property 'programs'")
}
