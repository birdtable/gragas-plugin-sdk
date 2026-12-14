package contract_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"unicode/utf8"
)

// validator checks a JSON document against one of the contract's schemas. It reads only the keywords the schemas
// use (type, const, enum, $ref with its siblings, oneOf, required, properties, additionalProperties,
// minProperties, items, minItems, maxItems, uniqueItems, minLength, maxLength and pattern) and says so by refusing
// a schema that holds another: a schema that gains a keyword is read by hand here before it is trusted.
type validator struct {
	root     map[string]any
	patterns map[string]*regexp.Regexp
}

var known = map[string]bool{
	"$schema": true, "$id": true, "$defs": true, "$ref": true, "title": true, "description": true,
	"type": true, "const": true, "enum": true, "oneOf": true, "required": true, "properties": true,
	"additionalProperties": true, "minProperties": true, "items": true, "minItems": true, "maxItems": true,
	"uniqueItems": true, "minLength": true, "maxLength": true, "pattern": true,
}

func newValidator(schema []byte) (*validator, error) {
	v := &validator{patterns: map[string]*regexp.Regexp{}}
	if err := json.Unmarshal(schema, &v.root); err != nil {
		return nil, err
	}
	return v, v.audit(v.root, "")
}

// audit refuses a keyword the validator does not read, and a pattern Go does not compile.
func (v *validator) audit(n any, at string) error {
	switch n := n.(type) {
	case map[string]any:
		for k, s := range n {
			switch k {
			case "properties", "$defs":
				for name, sub := range s.(map[string]any) {
					if err := v.audit(sub, at+"/"+k+"/"+name); err != nil {
						return err
					}
				}
				continue
			case "enum", "const", "required", "description", "title", "$id", "$schema":
				continue
			}
			if !known[k] {
				return fmt.Errorf("%s: the keyword %q is not read by this validator", at, k)
			}
			if k == "pattern" {
				if _, err := regexp.Compile(s.(string)); err != nil {
					return fmt.Errorf("%s: %w", at, err)
				}
			}
			if err := v.audit(s, at+"/"+k); err != nil {
				return err
			}
		}
	case []any:
		for i, s := range n {
			if err := v.audit(s, fmt.Sprintf("%s/%d", at, i)); err != nil {
				return err
			}
		}
	}
	return nil
}

// Check is the faults of doc, each with its pointer; none says doc is valid.
func (v *validator) Check(doc []byte) ([]string, error) {
	var inst any
	if err := json.Unmarshal(doc, &inst); err != nil {
		return nil, fmt.Errorf("not JSON: %w", err)
	}
	return v.check(v.root, inst, ""), nil
}

func (v *validator) ref(s string) map[string]any {
	n := any(v.root)
	for _, step := range strings.Split(strings.TrimPrefix(s, "#/"), "/") {
		n = n.(map[string]any)[step]
	}
	return n.(map[string]any)
}

func (v *validator) check(s map[string]any, inst any, at string) []string {
	var out []string
	bad := func(f string, a ...any) { out = append(out, at+": "+fmt.Sprintf(f, a...)) }
	if r, ok := s["$ref"].(string); ok {
		out = append(out, v.check(v.ref(r), inst, at)...)
	}
	if t, ok := s["type"].(string); ok && !typeIs(t, inst) {
		bad("is not a %s", t)
		return out
	}
	if c, ok := s["const"]; ok && !reflect.DeepEqual(c, inst) {
		bad("is not %v", c)
	}
	if e, ok := s["enum"].([]any); ok {
		found := false
		for _, x := range e {
			found = found || reflect.DeepEqual(x, inst)
		}
		if !found {
			bad("is not one of %v", e)
		}
	}
	if alts, ok := s["oneOf"].([]any); ok {
		n := 0
		for _, a := range alts {
			if len(v.check(a.(map[string]any), inst, at)) == 0 {
				n++
			}
		}
		if n != 1 {
			bad("fits %d of the %d forms, and must fit one", n, len(alts))
		}
	}
	switch x := inst.(type) {
	case string:
		out = append(out, v.checkString(s, x, at)...)
	case []any:
		out = append(out, v.checkArray(s, x, at)...)
	case map[string]any:
		out = append(out, v.checkObject(s, x, at)...)
	}
	return out
}

func typeIs(t string, inst any) bool {
	switch t {
	case "string":
		_, ok := inst.(string)
		return ok
	case "boolean":
		_, ok := inst.(bool)
		return ok
	case "array":
		_, ok := inst.([]any)
		return ok
	case "object":
		_, ok := inst.(map[string]any)
		return ok
	case "integer":
		f, ok := inst.(float64)
		return ok && f == float64(int64(f))
	}
	panic("type " + t)
}

func (v *validator) checkString(s map[string]any, x, at string) []string {
	var out []string
	n := utf8.RuneCountInString(x)
	if m, ok := s["minLength"].(float64); ok && float64(n) < m {
		out = append(out, fmt.Sprintf("%s: %d characters, under %v", at, n, m))
	}
	if m, ok := s["maxLength"].(float64); ok && float64(n) > m {
		out = append(out, fmt.Sprintf("%s: %d characters, over %v", at, n, m))
	}
	if p, ok := s["pattern"].(string); ok {
		re := v.patterns[p]
		if re == nil {
			re = regexp.MustCompile(p)
			v.patterns[p] = re
		}
		if !re.MatchString(x) {
			out = append(out, fmt.Sprintf("%s: %q does not fit %s", at, x, p))
		}
	}
	return out
}

func (v *validator) checkArray(s map[string]any, x []any, at string) []string {
	var out []string
	if m, ok := s["minItems"].(float64); ok && float64(len(x)) < m {
		out = append(out, fmt.Sprintf("%s: %d items, under %v", at, len(x), m))
	}
	if m, ok := s["maxItems"].(float64); ok && float64(len(x)) > m {
		out = append(out, fmt.Sprintf("%s: %d items, over %v", at, len(x), m))
	}
	if u, _ := s["uniqueItems"].(bool); u {
		seen := map[string]bool{}
		for _, e := range x {
			b, _ := json.Marshal(e)
			if seen[string(b)] {
				out = append(out, fmt.Sprintf("%s: %s is there twice", at, b))
			}
			seen[string(b)] = true
		}
	}
	if it, ok := s["items"].(map[string]any); ok {
		for i, e := range x {
			out = append(out, v.check(it, e, fmt.Sprintf("%s/%d", at, i))...)
		}
	}
	return out
}

func (v *validator) checkObject(s map[string]any, x map[string]any, at string) []string {
	var out []string
	props, _ := s["properties"].(map[string]any)
	if req, ok := s["required"].([]any); ok {
		for _, r := range req {
			if _, there := x[r.(string)]; !there {
				out = append(out, fmt.Sprintf("%s: %q is missing", at, r))
			}
		}
	}
	if m, ok := s["minProperties"].(float64); ok && float64(len(x)) < m {
		out = append(out, fmt.Sprintf("%s: %d members, under %v", at, len(x), m))
	}
	for k, val := range x {
		sub, ok := props[k].(map[string]any)
		if !ok {
			if f, set := s["additionalProperties"].(bool); set && !f {
				out = append(out, fmt.Sprintf("%s: %q is not a member of this form", at, k))
			}
			continue
		}
		out = append(out, v.check(sub, val, at+"/"+k)...)
	}
	return out
}
