package cli

import (
	"flag"
	"strings"
)

// flags are the values a person gave, whatever the command.
type flags struct {
	json, yes, device, typecast, fieldIDs, all bool
	limit, skip                                int
	workspace, base, table, name, kind         string
	options, file, filter, cursor, store, key  string
	sets, jsonSets, sorts, fields, matchOn     list
}

// list is a flag that can be repeated.
type list []string

func (l *list) String() string { return strings.Join(*l, ", ") }

func (l *list) Set(value string) error {
	*l = append(*l, value)
	return nil
}

// flagKind is how a flag is read and explained, the same in every command.
type flagKind struct {
	value, help string
	text        func(*flags) *string
	list        func(*flags) *list
	boolean     func(*flags) *bool
	number      func(*flags) *int
}

func (k flagKind) define(set *flag.FlagSet, name string, f *flags) {
	switch {
	case k.text != nil:
		set.StringVar(k.text(f), name, "", "")
	case k.list != nil:
		set.Var(k.list(f), name, "")
	case k.boolean != nil:
		set.BoolVar(k.boolean(f), name, false, "")
	default:
		set.IntVar(k.number(f), name, 0, "")
	}
}

var known = map[string]flagKind{
	"json": {help: "print the data of the API as JSON", boolean: func(f *flags) *bool { return &f.json }},
	"yes":  {help: "do not ask before deleting", boolean: func(f *flags) *bool { return &f.yes }},
	"device": {help: "sign in from another device, when this computer has no browser",
		boolean: func(f *flags) *bool { return &f.device }},
	"store": {value: "keychain|file", help: "where the access is kept: the keychain of the system, or a file only you can read",
		text: func(f *flags) *string { return &f.store }},
	"typecast": {help: "let the API convert texts, and create the missing choices", boolean: func(f *flags) *bool { return &f.typecast }},
	"field-ids": {help: "name the fields by their id in the output, not by their name",
		boolean: func(f *flags) *bool { return &f.fieldIDs }},
	"all":   {help: "print everything, not only the first 100", boolean: func(f *flags) *bool { return &f.all }},
	"limit": {value: "<number>", help: "print that many at most (100 by default)", number: func(f *flags) *int { return &f.limit }},
	"skip": {value: "<number>", help: "leave out the first entries of the input, already written",
		number: func(f *flags) *int { return &f.skip }},
	"cursor":    {value: "<cursor>", help: "go on from the `nextCursor` of an earlier --json output", text: func(f *flags) *string { return &f.cursor }},
	"workspace": {value: "<workspace-id>", help: "the workspace", text: func(f *flags) *string { return &f.workspace }},
	"base":      {value: "<base-id>", help: "the base", text: func(f *flags) *string { return &f.base }},
	"table":     {value: "<table-id>", help: "the table", text: func(f *flags) *string { return &f.table }},
	"name":      {value: "<name>", help: "the name to give", text: func(f *flags) *string { return &f.name }},
	"type":      {value: "<type>", help: "the type of the field, as the API names it: text, number, select…", text: func(f *flags) *string { return &f.kind }},
	"options": {value: "<json>", help: `the options of the field, as the API writes them: '{"precision":2}'`,
		text: func(f *flags) *string { return &f.options }},
	"file": {value: "<file>", help: "read from a file, or from the input with -", text: func(f *flags) *string { return &f.file }},
	"filter": {value: "<json>", help: `a filter of the API: '{"field":"Status","is":"Live"}'`,
		text: func(f *flags) *string { return &f.filter }},
	"sort": {value: "<field>[:desc]", help: "sort by a field, or by @createdTime or @updatedTime; can be repeated",
		list: func(f *flags) *list { return &f.sorts }},
	"field": {value: "<field>", help: "a field, by name or id; can be repeated", list: func(f *flags) *list { return &f.fields }},
	"set":   {value: "<field>=<text>", help: "give a text to a field; can be repeated", list: func(f *flags) *list { return &f.sets }},
	"set-json": {value: "<field>=<json>", help: "give a number, true, a list or null to a field; can be repeated",
		list: func(f *flags) *list { return &f.jsonSets }},
	"match-on": {value: "<field>", help: "the field that says which record is the same; can be repeated, 3 at most",
		list: func(f *flags) *list { return &f.matchOn }},
	"idempotency-key": {value: "<key>", help: "send the same write again without doing it twice",
		text: func(f *flags) *string { return &f.key }},
}
