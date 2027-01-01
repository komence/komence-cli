package cli

import (
	"encoding/json"
	"strings"

	"github.com/komence/komence-cli/internal/api"
)

func fieldCommands() []command {
	return []command{
		{path: "fields list", summary: "List the fields of a table", needs: []string{"table"}, run: (*app).listFields},
		{path: "fields get", arguments: "<field-id-or-name>", summary: "Show a field and its options", needs: []string{"table"}, run: (*app).getField},
		{path: "fields create", summary: "Add a field to a table", needs: []string{"table", "name", "type"},
			takes: []string{"options", "idempotency-key"}, run: (*app).createField},
		{path: "fields update", arguments: "<field-id>", summary: "Rename a field, or change its options",
			takes: []string{"name", "options", "idempotency-key"}, run: (*app).updateField},
	}
}

var fieldColumns = []column[api.Field]{
	{"ID", func(f api.Field) string { return f.ID }},
	{"NAME", func(f api.Field) string { return f.Name }},
	{"TYPE", func(f api.Field) string { return f.Type }},
	{"READ ONLY", func(f api.Field) string { return yesOrNo(f.ReadOnly) }},
	{"OPTIONS", func(f api.Field) string {
		return string(f.Options)
	}},
}

func (a *app) fieldsOf(table string) (page, error) {
	client, err := a.client()
	if err != nil {
		return page{}, err
	}
	answer, err := client.ListFields(a.ctx, table)
	if err != nil {
		return page{}, err
	}
	var found page
	return found, json.Unmarshal(answer.Raw, &found)
}

func (a *app) listFields([]string) error {
	found, err := a.fieldsOf(a.flags.table)
	if err != nil {
		return err
	}
	if a.flags.json {
		return a.printValue(map[string]any{"data": found.Data})
	}
	return printTable(a, found.Data, fieldColumns)
}

// getField reads the list of the table: the API has no address for one field alone.
func (a *app) getField(arguments []string) error {
	found, err := a.fieldsOf(a.flags.table)
	if err != nil {
		return err
	}
	for _, raw := range found.Data {
		var field api.Field
		if err := json.Unmarshal(raw, &field); err != nil {
			return err
		}
		if field.ID == arguments[0] || strings.EqualFold(field.Name, arguments[0]) {
			return printOne(a, raw, fieldColumns)
		}
	}
	return notFound{"the table has no field " + arguments[0]}
}

// notFound is an object this program looked for itself.
type notFound struct{ reason string }

func (n notFound) Error() string { return n.reason }

func (a *app) fieldOptions() (json.RawMessage, error) {
	if a.flags.options == "" {
		return nil, nil
	}
	options := json.RawMessage(a.flags.options)
	if !json.Valid(options) {
		return nil, usageError("--options is not JSON")
	}
	return options, nil
}

type newField struct {
	Name    string          `json:"name"`
	Type    string          `json:"type"`
	Options json.RawMessage `json:"options,omitempty"`
}

func (a *app) createField([]string) error {
	options, err := a.fieldOptions()
	if err != nil {
		return err
	}
	field, err := marshal(newField{a.flags.name, a.flags.kind, options})
	if err != nil {
		return err
	}
	client, err := a.writer()
	if err != nil {
		return err
	}
	made, err := client.CreateField(a.ctx, a.flags.table, field, api.CreateFieldOptions{IdempotencyKey: a.flags.key})
	if err != nil {
		return err
	}
	return printOne(a, made.Raw, fieldColumns)
}

func (a *app) updateField(arguments []string) error {
	options, err := a.fieldOptions()
	if err != nil {
		return err
	}
	if a.flags.name == "" && options == nil {
		return usageError("give --name, --options or both")
	}
	client, err := a.writer()
	if err != nil {
		return err
	}
	request := api.UpdateFieldRequest{Name: a.flags.name, Options: options}
	changed, err := client.UpdateField(a.ctx, arguments[0], request, api.UpdateFieldOptions{IdempotencyKey: a.flags.key})
	if err != nil {
		return err
	}
	return printOne(a, changed.Raw, fieldColumns)
}
