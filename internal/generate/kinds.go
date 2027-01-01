package generate

import (
	"slices"

	"github.com/komence/komence-cli/internal/openapi"
)

var simple = map[string]string{
	"string": "string", "integer": "int", "number": "json.Number", "boolean": "bool", "object": raw, "null": raw,
}

// typeOf is the Go type of a schema; name is the one it takes if it must be declared.
func (w *writer) typeOf(name string, schema *openapi.Map) string {
	if ref := openapi.RefName(schema); ref != "" {
		return exported(ref)
	}
	if schema.Get("x-extensible-enum") != nil {
		w.waiting = append(w.waiting, named{name, schema})
		return name
	}
	if union, ok := schema.Get("anyOf").([]any); ok && !isStruct(schema) {
		return w.union(name, union)
	}
	if isStruct(schema) {
		w.waiting = append(w.waiting, named{name, schema})
		return name
	}
	return w.typed(name, schema)
}

func (w *writer) typed(name string, schema *openapi.Map) string {
	switch kind := schema.Get("type").(type) {
	case []any:
		return severalKinds(kind)
	case string:
		return w.oneKind(name, kind, schema)
	}
	return raw
}

// union has a type of its own only when it says « this, or nothing ».
func (w *writer) union(name string, branches []any) string {
	if len(branches) != 2 {
		return raw
	}
	last := branches[1].(*openapi.Map)
	if last.Get("type") != "null" {
		return raw
	}
	return "*" + w.typeOf(name, branches[0].(*openapi.Map))
}

func severalKinds(kinds []any) string {
	if len(kinds) == 2 && slices.Contains(kinds, any("null")) {
		return "*" + simple[kinds[0].(string)]
	}
	return raw
}

func (w *writer) oneKind(name, kind string, schema *openapi.Map) string {
	if kind == "array" {
		return "[]" + w.typeOf(name+"Item", schema.Get("items").(*openapi.Map))
	}
	if values, ok := schema.Get("additionalProperties").(*openapi.Map); ok {
		return "map[string]" + w.typeOf(name+"Value", values)
	}
	return simple[kind]
}
