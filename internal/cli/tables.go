package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/komence/komence-cli/internal/api"
)

func (a *app) listTables([]string) error {
	client, err := a.client()
	if err != nil {
		return err
	}
	return printPages(a, func(size int, cursor string) (json.RawMessage, error) {
		return rawOf(client.ListTables(a.ctx, a.flags.base, api.ListTablesOptions{PageSize: size, Cursor: cursor}))
	}, tableColumns)
}

func (a *app) getTable(arguments []string) error {
	client, err := a.client()
	if err != nil {
		return err
	}
	found, err := client.GetTable(a.ctx, arguments[0])
	if err != nil {
		return err
	}
	return a.printWithFields(found.Raw)
}

func (a *app) createTable([]string) error {
	fields, err := a.newFields()
	if err != nil {
		return err
	}
	client, err := a.writer()
	if err != nil {
		return err
	}
	request := api.CreateTableRequest{Name: a.flags.name, Fields: fields}
	made, err := client.CreateTable(a.ctx, a.flags.base, request, api.CreateTableOptions{IdempotencyKey: a.flags.key})
	if err != nil {
		return err
	}
	return a.printWithFields(made.Raw)
}

func (a *app) updateTable(arguments []string) error {
	client, err := a.writer()
	if err != nil {
		return err
	}
	changed, err := client.UpdateTable(a.ctx, arguments[0], api.UpdateTableRequest{Name: a.flags.name}, api.UpdateTableOptions{IdempotencyKey: a.flags.key})
	if err != nil {
		return err
	}
	return a.printWithFields(changed.Raw)
}

func (a *app) printWithFields(raw json.RawMessage) error {
	if err := printOne(a, raw, tableColumns); err != nil || a.flags.json {
		return err
	}
	var table struct {
		Fields []json.RawMessage `json:"fields"`
	}
	if err := json.Unmarshal(raw, &table); err != nil {
		return err
	}
	fmt.Fprintln(a.Out)
	return printTable(a, table.Fields, fieldColumns)
}

// newFields are those of a new table: from the flags first, then from the file.
func (a *app) newFields() ([]api.TableFieldCreate, error) {
	var fields []api.TableFieldCreate
	for _, written := range a.flags.fields {
		cut := strings.LastIndex(written, ":")
		if cut < 1 {
			return nil, usageError(`--field is followed by "<name>:<type>", like "Users:number"`)
		}
		field, err := marshal(newField{Name: written[:cut], Type: written[cut+1:]})
		if err != nil {
			return nil, err
		}
		fields = append(fields, field)
	}
	more, err := a.fieldsOfFile()
	return append(fields, more...), err
}

func (a *app) fieldsOfFile() (fields []api.TableFieldCreate, err error) {
	if a.flags.file == "" {
		return nil, nil
	}
	content, err := a.readFile()
	if err != nil {
		return nil, err
	}
	if json.Unmarshal(content, &fields) != nil {
		return nil, usageError("%s does not hold a JSON array of fields", a.flags.file)
	}
	return fields, nil
}
