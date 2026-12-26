package wire_test

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/contract"
	"github.com/birdtable/gragas-plugin-sdk/wire"
)

type object = map[string]any

// fieldWalk goes through the schema and the Go types side by side and notes each schema field it compared.
type fieldWalk struct {
	t    *testing.T
	defs object
	// seen holds the schema fields compared, each by the place the schema declares it.
	seen map[string]bool
}

// flat is the schema at a place with its $ref followed and its allOf merged in: the properties, each with the
// place that declares it, and the names that are required.
func (w *fieldWalk) flat(node object, at string) (object, string) {
	if ref, ok := node["$ref"].(string); ok {
		name := ref[strings.LastIndex(ref, "/")+1:]
		return w.flat(w.defs[name].(object), name)
	}
	return node, at
}

type property struct {
	node     object
	at       string
	required bool
}

func (w *fieldWalk) properties(node object, at string) map[string]property {
	node, at = w.flat(node, at)
	out := map[string]property{}
	for _, part := range anySlice(node["allOf"]) {
		maps.Copy(out, w.properties(part.(object), at+"/allOf"))
	}
	props, _ := node["properties"].(object)
	for name, p := range props {
		out[name] = property{node: p.(object), at: at + "." + name}
	}
	for _, r := range anySlice(node["required"]) {
		p := out[r.(string)]
		p.required = true
		out[r.(string)] = p
	}
	return out
}

func anySlice(v any) []any {
	s, _ := v.([]any)
	return s
}

// value holds one schema value against one Go type.
func (w *fieldWalk) value(node object, at string, typ reflect.Type) {
	node, at = w.flat(node, at)
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	switch typ {
	case reflect.TypeFor[json.RawMessage]():
		// A value of any shape, or a body its operation reads.
		return
	case reflect.TypeFor[wire.Bytes]():
		w.bytes(node, at)
		return
	case reflect.TypeFor[wire.Step]():
		w.step(node, at)
		return
	}
	want, _ := node["type"].(string)
	if want == "" {
		switch {
		case node["enum"] != nil:
			want = "string"
			if _, ok := anySlice(node["enum"])[0].(float64); ok {
				want = "integer"
			}
		case node["const"] != nil:
			want = "string"
			if _, ok := node["const"].(float64); ok {
				want = "integer"
			}
		case node["properties"] != nil || node["allOf"] != nil:
			want = "object"
		}
	}
	got := map[reflect.Kind]string{
		reflect.String: "string", reflect.Int: "integer", reflect.Bool: "boolean",
		reflect.Slice: "array", reflect.Struct: "object", reflect.Map: "object",
	}[typ.Kind()]
	if got != want {
		w.t.Errorf("%s: the schema has %q, the Go type %s", at, want, typ)
		return
	}
	switch got {
	case "array":
		items, _ := node["items"].(object)
		w.value(items, at+"[]", typ.Elem())
	case "object":
		props := w.properties(node, at)
		if typ.Kind() == reflect.Struct {
			w.object(props, at, typ)
		} else if len(props) > 0 {
			w.t.Errorf("%s: the schema names its fields, the Go type is %s", at, typ)
		}
	}
}

// object holds the fields of a schema object against a struct's JSON members, both ways.
func (w *fieldWalk) object(props map[string]property, at string, typ reflect.Type) {
	members := map[string]bool{}
	for _, f := range reflect.VisibleFields(typ) {
		if f.Anonymous || !f.IsExported() {
			continue
		}
		name, options, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" {
			w.t.Errorf("%s: %s.%s has no JSON name", at, typ, f.Name)
			continue
		}
		members[name] = true
		p, ok := props[name]
		if !ok {
			w.t.Errorf("%s: %s.%s is written %q, which the schema does not have", at, typ, f.Name, name)
			continue
		}
		omitted := strings.Contains(options, "omitempty") || strings.Contains(options, "omitzero")
		if p.required && omitted {
			w.t.Errorf("%s: the schema requires it, and %s.%s is left out when empty", p.at, typ, f.Name)
		}
		if !p.required && !omitted {
			w.t.Errorf("%s: the schema lets it be left out, and %s.%s is always written", p.at, typ, f.Name)
		}
		w.seen[p.at] = true
		w.value(p.node, p.at, f.Type)
	}
	for name, p := range props {
		if !members[name] {
			w.t.Errorf("%s: no member of %s is written %q", p.at, typ, name)
		}
	}
}

// bytes holds the two fields of a byte string against what Bytes writes and reads, which its own methods decide.
func (w *fieldWalk) bytes(node object, at string) {
	props := w.properties(node, at)
	for name, data := range map[string][]byte{"text": []byte("a"), "base64": {0xff}} {
		out, err := json.Marshal(wire.Bytes{Data: data})
		var written map[string]string
		var back wire.Bytes
		if err == nil {
			err = json.Unmarshal(out, &written)
		}
		if err == nil {
			err = json.Unmarshal(out, &back)
		}
		if err != nil || written[name] == "" || len(written) != 1 || !slices.Equal(back.Data, data) {
			w.t.Errorf("%s.%s: Bytes wrote %s and read %q back (%v)", at, name, out, back.Data, err)
		}
		w.seen[props[name].at] = true
	}
	if len(props) != 2 {
		w.t.Errorf("%s: the schema has %d fields, Bytes knows text and base64", at, len(props))
	}
}

// step holds the two kinds of step against Run and Read; "kind" is what Step's own methods write.
func (w *fieldWalk) step(node object, at string) {
	for _, branch := range anySlice(node["oneOf"]) {
		props := w.properties(branch.(object), at)
		kind, _ := props["kind"].node["const"].(string)
		var s wire.Step
		var typ reflect.Type
		switch wire.Kind(kind) {
		case wire.KindRun:
			s.Run, typ = &wire.Run{}, reflect.TypeFor[wire.Run]()
		case wire.KindRead:
			s.Read, typ = &wire.Read{}, reflect.TypeFor[wire.Read]()
		default:
			w.t.Errorf("%s: a step of kind %q", at, kind)
			continue
		}
		out, err := json.Marshal(s)
		var written object
		if err == nil {
			err = json.Unmarshal(out, &written)
		}
		if err != nil || written["kind"] != kind {
			w.t.Errorf("%s: a %s step is written %s (%v)", at, kind, out, err)
		}
		w.seen[props["kind"].at] = true
		delete(props, "kind")
		w.object(props, at, typ)
	}
}

// declared adds to out the place of every field the schema declares below node. A condition ("if", "then") names
// fields declared elsewhere, so it is passed over.
func declared(node any, at string, out map[string]bool) {
	switch n := node.(type) {
	case object:
		for key, v := range n {
			switch key {
			case "if", "then", "else":
			case "properties":
				for name, p := range v.(object) {
					out[at+"."+name] = true
					declared(p, at+"."+name, out)
				}
			case "items":
				declared(v, at+"[]", out)
			case "allOf":
				for _, part := range anySlice(v) {
					declared(part, at+"/allOf", out)
				}
			case "oneOf":
				for _, part := range anySlice(v) {
					declared(part, at, out)
				}
			}
		}
	}
}

// TestEveryFieldHereIsTheSchemasOwn: each field of the pinned wire schema has a Go member of the same JSON name and
// a fitting kind, each member is in the schema, a required field is always written and an optional one can be left
// out.
// Risk: a name mistyped here is lost in silence, as a reader of JSON passes over a field it does not know.
func TestEveryFieldHereIsTheSchemasOwn(t *testing.T) {
	t.Parallel()
	var doc object
	if err := json.Unmarshal(contract.Wire(), &doc); err != nil {
		t.Fatalf("the pinned wire schema does not read: %v", err)
	}
	defs := doc["$defs"].(object)
	w := &fieldWalk{t: t, defs: defs, seen: map[string]bool{}}
	for name, typ := range map[string]reflect.Type{
		"request":           reflect.TypeFor[wire.Request](),
		"response":          reflect.TypeFor[wire.Response](),
		"error":             reflect.TypeFor[wire.Error](),
		"preset_entry":      reflect.TypeFor[wire.PresetEntry](),
		"plan.request":      reflect.TypeFor[wire.PlanRequest](),
		"plan.response":     reflect.TypeFor[wire.PlanResponse](),
		"entries.request":   reflect.TypeFor[wire.EntriesRequest](),
		"entries.response":  reflect.TypeFor[wire.EntriesResponse](),
		"findings.request":  reflect.TypeFor[wire.FindingsRequest](),
		"findings.response": reflect.TypeFor[wire.FindingsResponse](),
		"rank.request":      reflect.TypeFor[wire.RankRequest](),
		"rank.response":     reflect.TypeFor[wire.RankResponse](),
		"build.request":     reflect.TypeFor[wire.BuildRequest](),
		"build.response":    reflect.TypeFor[wire.BuildResponse](),
		"compare.request":   reflect.TypeFor[wire.CompareRequest](),
		"compare.response":  reflect.TypeFor[wire.CompareResponse](),
		"report.request":    reflect.TypeFor[wire.ReportRequest](),
		"report.response":   reflect.TypeFor[wire.ReportResponse](),
		"comments.request":  reflect.TypeFor[wire.CommentsRequest](),
		"comments.response": reflect.TypeFor[wire.CommentsResponse](),
	} {
		w.value(object{"$ref": "#/$defs/" + name}, name, typ)
	}
	all := map[string]bool{}
	for name, def := range defs {
		declared(def, name, all)
	}
	if len(w.seen) < len(all) {
		var missed []string
		for at := range all {
			if !w.seen[at] {
				missed = append(missed, at)
			}
		}
		slices.Sort(missed)
		t.Errorf("%d fields compared, the schema declares %d; not compared: %s", len(w.seen), len(all), strings.Join(missed, " "))
	}
	t.Logf("%d fields compared, %d declared", len(w.seen), len(all))
}
