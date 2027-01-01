// Package generate writes the Go client from the pinned contract.
package generate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/komence/komence-cli/internal/openapi"
)

const raw = "json.RawMessage"

type writer struct {
	contract *openapi.Contract
	out      strings.Builder
	// waiting holds the objects written inside another one: each becomes a type of its own.
	waiting []named
}

type named struct {
	name   string
	schema *openapi.Map
}

func (w *writer) printf(format string, args ...any) { fmt.Fprintf(&w.out, format, args...) }

// comment writes the first sentence of a description.
func (w *writer) comment(name string, schema *openapi.Map) {
	description, _ := schema.Get("description").(string)
	first, _, _ := strings.Cut(description, "\n")
	if end := strings.Index(first, ". "); end > 0 {
		first = first[:end+1]
	}
	if first == "" {
		first = "comes from the contract."
	}
	w.printf("// %s — %s\n", name, first)
}

func (w *writer) types() {
	for _, name := range w.contract.Schemas.Keys {
		w.waiting = append(w.waiting, named{exported(name), w.contract.Schemas.Values[name].(*openapi.Map)})
	}
	for len(w.waiting) > 0 {
		next := w.waiting[0]
		w.waiting = w.waiting[1:]
		w.comment(next.name, next.schema)
		w.declare(next.name, next.schema)
	}
}

func (w *writer) declare(name string, schema *openapi.Map) {
	switch {
	case isStruct(schema):
		w.structure(name, schema)
	case schema.Get("x-extensible-enum") != nil:
		w.printf("type %s = string\n\n", name)
		w.constants(name, schema)
	default:
		w.printf("type %s = %s\n\n", name, w.typeOf(name, schema))
	}
}

func isStruct(schema *openapi.Map) bool {
	return schema.Get("allOf") != nil || schema.Get("properties") != nil
}

func (w *writer) constants(name string, schema *openapi.Map) {
	values, _ := schema.Get("x-extensible-enum").([]any)
	if len(values) == 0 {
		return
	}
	w.printf("// The values of %s known today. New ones may come.\nconst (\n", name)
	for _, value := range values {
		w.printf("%s%s = %q\n", name, constant(value.(string)), value)
	}
	w.printf(")\n\n")
}

// attributes are the properties of an object, those of each part of an allOf included.
func (w *writer) attributes(schema *openapi.Map, visit func(key string, rule *openapi.Map, isRequired bool)) {
	schema = w.contract.Resolve(schema)
	parts, _ := schema.Get("allOf").([]any)
	for _, part := range parts {
		w.attributes(part.(*openapi.Map), visit)
	}
	properties, _ := schema.Get("properties").(*openapi.Map)
	if properties == nil {
		return
	}
	required, _ := schema.Get("required").([]any)
	for _, key := range properties.Keys {
		visit(key, properties.Values[key].(*openapi.Map), slices.Contains(required, any(key)))
	}
}

func (w *writer) structure(name string, schema *openapi.Map) {
	w.printf("type %s struct {\n", name)
	w.attributes(schema, func(key string, rule *openapi.Map, isRequired bool) {
		kind, tag := w.typeOf(name+exported(key), rule), key
		if !isRequired {
			tag += ",omitempty"
			kind = w.optional(kind, rule)
		}
		w.printf("%s %s `json:%q`\n", exported(key), kind, tag)
	})
	w.printf("}\n\n")
}

// optional tells « absent » from the zero of a type. A text, a list or raw JSON needs no
// pointer for that: empty, it is not sent.
func (w *writer) optional(kind string, rule *openapi.Map) string {
	rule = w.contract.Resolve(rule)
	isPlain := slices.Contains([]any{"boolean", "integer", "number"}, rule.Get("type"))
	if isStruct(rule) || isPlain {
		return "*" + kind
	}
	return kind
}
