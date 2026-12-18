// Package eventspec is the test helper that keeps a module's events (its events package, #487) and the API spec's
// EventPayloads in step: the web app's payload types are generated from the spec, so a payload that changes on the
// server without the spec would silently lie to it. Test-only: nothing in the server imports it.
package eventspec

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// Check fails the test unless, for every event: the spec has a payload schema for its type, the schema's properties
// are exactly the JSON keys of the struct filled with values, its required properties exactly the keys of the zero
// value (what has no omitempty), the property types match, and the JSON survives a round trip unchanged.
func Check(t *testing.T, events []kernel.Event) {
	t.Helper()
	doc := loadDoc(t)
	for _, e := range events {
		typ := e.EventType()
		t.Run(typ, func(t *testing.T) {
			schema, ok := payloadSchema(doc, typ)
			if !ok {
				t.Fatalf("packages/api/openapi.yaml has no EventPayloads[%q]: add the payload schema (and bump info.version)", typ)
			}
			rt := reflect.TypeOf(e)

			full := reflect.New(rt).Elem()
			fill(full)
			fullJSON := marshal(t, full.Interface())
			walk(t, doc, schema, decode(t, fullJSON), "payload", true)

			zeroJSON := marshal(t, reflect.New(rt).Elem().Interface())
			walk(t, doc, schema, decode(t, zeroJSON), "payload", false)

			back := reflect.New(rt)
			if err := json.Unmarshal(fullJSON, back.Interface()); err != nil {
				t.Fatalf("unmarshal %s: %v", typ, err)
			}
			if again := marshal(t, back.Elem().Interface()); string(again) != string(fullJSON) {
				t.Errorf("%s doesn't survive a JSON round trip:\n before %s\n after  %s", typ, fullJSON, again)
			}
		})
	}
}

// CheckSchema fails unless the schema called name in components/schemas describes v exactly as the Go struct writes it with every
// field set: the same properties, and types that match (a nested struct or list is walked the same way). It keeps a Go type that
// is not an event, such as the content of a diff artifact, in step with the schema the web's types are generated from.
func CheckSchema(t *testing.T, name string, v any) {
	t.Helper()
	doc := loadDoc(t)
	schema := dig(doc, "components", "schemas", name)
	if schema == nil {
		t.Fatalf("packages/api/openapi.yaml has no schema %q", name)
	}
	rt := reflect.TypeOf(v)
	full := reflect.New(rt).Elem()
	fill(full)
	walk(t, doc, schema, decode(t, marshal(t, full.Interface())), name, true)
}

// SpecTypes returns the event types EventPayloads describes, sorted.
func SpecTypes(t *testing.T) []string {
	t.Helper()
	props := dig(loadDoc(t), "components", "schemas", "EventPayloads", "properties")
	var out []string
	for k := range props {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// CheckComplete fails unless events lists every event type the package in domainDir implements (a method
// EventType), so an event added to the domain without being added to the events package, and the spec, fails.
func CheckComplete(t *testing.T, domainDir string, events []kernel.Event) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(domainDir, "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no Go files in %s: %v", domainDir, err)
	}
	fset := token.NewFileSet()
	declared := map[string]bool{}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Name.Name != "EventType" || fn.Recv == nil {
				continue
			}
			rt := fn.Recv.List[0].Type
			if star, ok := rt.(*ast.StarExpr); ok {
				rt = star.X
			}
			declared[rt.(*ast.Ident).Name] = true
		}
	}
	listed := map[string]bool{}
	for _, e := range events {
		listed[reflect.TypeOf(e).Name()] = true
	}
	if len(declared) != len(listed) {
		t.Fatalf("%s implements EventType on %d types but the events package lists %d: keep events.All complete", domainDir, len(declared), len(listed))
	}
	for name := range declared {
		if !listed[name] {
			t.Errorf("%s.%s is an event but is missing from events.All", domainDir, name)
		}
	}
}

func marshal(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func decode(t *testing.T, b []byte) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func loadDoc(t *testing.T) map[string]any {
	t.Helper()
	doc, err := apispec.Document()
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func dig(m map[string]any, path ...string) map[string]any {
	for _, p := range path {
		next, _ := m[p].(map[string]any)
		if next == nil {
			return nil
		}
		m = next
	}
	return m
}

func payloadSchema(doc map[string]any, eventType string) (map[string]any, bool) {
	prop := dig(doc, "components", "schemas", "EventPayloads", "properties", eventType)
	if prop == nil {
		return nil, false
	}
	return resolve(doc, prop), true
}

func resolve(doc map[string]any, schema map[string]any) map[string]any {
	for {
		ref, _ := schema["$ref"].(string)
		if ref == "" {
			return schema
		}
		schema = dig(doc, strings.Split(strings.TrimPrefix(ref, "#/"), "/")...)
		if schema == nil {
			return map[string]any{}
		}
	}
}

func typesOf(schema map[string]any) []string {
	switch v := schema["type"].(type) {
	case string:
		return []string{v}
	case []any:
		var out []string
		for _, x := range v {
			s, _ := x.(string)
			out = append(out, s)
		}
		return out
	}
	return nil
}

func has(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// walk compares a marshalled value with its schema. With full, every property is set, so the keys must equal the
// schema's properties; without, only what has no omitempty is set, so the keys must equal its required list.
func walk(t *testing.T, doc, schema map[string]any, v any, path string, full bool) {
	t.Helper()
	schema = resolve(doc, schema)
	types := typesOf(schema)
	if v == nil {
		if len(types) > 0 && !has(types, "null") {
			t.Errorf("%s: the Go value marshals as null but the spec says %v (add \"null\" to the type)", path, types)
		}
		return
	}
	if len(types) > 0 {
		ok := false
		for _, want := range types {
			switch want {
			case "string":
				_, ok2 := v.(string)
				ok = ok || ok2
			case "boolean":
				_, ok2 := v.(bool)
				ok = ok || ok2
			case "integer", "number":
				f, ok2 := v.(float64)
				ok = ok || ok2 && (want == "number" || f == float64(int64(f)))
			case "array":
				_, ok2 := v.([]any)
				ok = ok || ok2
			case "object":
				_, ok2 := v.(map[string]any)
				ok = ok || ok2
			}
		}
		if !ok {
			t.Errorf("%s: spec says %v, the Go value marshals as %T", path, types, v)
			return
		}
	}
	switch x := v.(type) {
	case []any:
		items, _ := schema["items"].(map[string]any)
		for i, el := range x {
			if items == nil {
				t.Errorf("%s: spec has no items schema", path)
				return
			}
			walk(t, doc, items, el, path+"[]", full)
			_ = i
		}
	case map[string]any:
		props, _ := schema["properties"].(map[string]any)
		if props == nil {
			if extra, ok := schema["additionalProperties"].(map[string]any); ok {
				for k, el := range x {
					walk(t, doc, extra, el, path+"."+k, full)
				}
			}
			return // free-form (a card's data, a map)
		}
		want := map[string]bool{}
		if full {
			for k := range props {
				want[k] = true
			}
		} else if req, ok := schema["required"].([]any); ok {
			for _, k := range req {
				want[k.(string)] = true
			}
		}
		for k := range x {
			if !want[k] {
				if full {
					t.Errorf("%s.%s: the spec has no such property (or it's not in the Go struct's JSON)", path, k)
				} else {
					t.Errorf("%s.%s: the Go struct always writes it, so the spec must list it in required", path, k)
				}
			}
		}
		for k := range want {
			if _, ok := x[k]; !ok {
				if full {
					t.Errorf("%s.%s: the spec lists it, the Go struct doesn't marshal it", path, k)
				} else {
					t.Errorf("%s.%s: required in the spec, but the Go zero value omits it (omitempty)", path, k)
				}
			}
		}
		for k, el := range x {
			if p, ok := props[k].(map[string]any); ok {
				walk(t, doc, p, el, path+"."+k, full)
			}
		}
	}
}

// fill sets every exported field of v to a non-zero value, so omitempty hides nothing.
func fill(v reflect.Value) {
	switch {
	case v.Type() == reflect.TypeOf(time.Time{}):
		v.Set(reflect.ValueOf(time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)))
		return
	case v.Type() == reflect.TypeOf(json.RawMessage{}):
		v.Set(reflect.ValueOf(json.RawMessage(`{"k":"v"}`)))
		return
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString("x")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(1)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(1)
	case reflect.Float32, reflect.Float64:
		v.SetFloat(1.5)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fill(v.Elem())
	case reflect.Slice:
		s := reflect.MakeSlice(v.Type(), 1, 1)
		fill(s.Index(0))
		v.Set(s)
	case reflect.Map:
		m := reflect.MakeMap(v.Type())
		el := reflect.New(v.Type().Elem()).Elem()
		fill(el)
		key := reflect.New(v.Type().Key()).Elem()
		fill(key)
		m.SetMapIndex(key, el)
		v.Set(m)
	case reflect.Interface:
		v.Set(reflect.ValueOf("x"))
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() && v.Type().Field(i).Tag.Get("json") != "-" {
				fill(v.Field(i))
			}
		}
	}
}
