package contract_test

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// validator checks a JSON document against one subschema of the contract's manifest schema with
// jsonschema/v6, the one validator the SDK keeps: the same that declarative.ReadHarness runs.
type validator struct {
	c   *jsonschema.Compiler
	url string
}

func newValidator(schema []byte) (*validator, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schema))
	if err != nil {
		return nil, err
	}
	const url = "contract/manifest.schema.json"
	c := jsonschema.NewCompiler()
	if err := c.AddResource(url, doc); err != nil {
		return nil, err
	}
	if _, err := c.Compile(url); err != nil {
		return nil, err
	}
	return &validator{c: c, url: url}, nil
}

// Check is the faults of doc against the whole schema, each "pointer: message"; none says doc is valid.
func (v *validator) Check(doc []byte) ([]string, error) {
	return v.against("", doc)
}

// against is the faults of doc against the subschema at fragment ("" is the root).
func (v *validator) against(fragment string, doc []byte) ([]string, error) {
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(doc))
	if err != nil {
		return nil, fmt.Errorf("not JSON: %w", err)
	}
	sch, err := v.c.Compile(v.url + fragment)
	if err != nil {
		return nil, err
	}
	err = sch.Validate(inst)
	if err == nil {
		return nil, nil
	}
	verr, ok := err.(*jsonschema.ValidationError)
	if !ok {
		return nil, err
	}
	var faults []string
	out := verr.BasicOutput()
	for i := range out.Errors {
		u := &out.Errors[i]
		if u.Error == nil {
			continue
		}
		faults = append(faults, u.InstanceLocation+": "+u.Error.String())
	}
	sort.Strings(faults)
	return faults, nil
}

func joined(faults []string) string { return strings.Join(faults, "\n") }
