package cli

import (
	"encoding/json"

	"github.com/komence/komence-cli/internal/api"
)

const entriesHelp = `The file is a JSON array of records, {"records": […]}, or one record per line:

  [{"fields": {"Name": "SAP", "Users": 1200, "Editor": ["rec_…"]}}]

They go by batches of 10. If one fails the rest is not sent, and the command says what is written.`

func recordCommands() []command {
	read := []string{"filter", "sort", "field", "field-ids", "all", "limit", "cursor"}
	write := []string{"set", "set-json", "file", "skip", "typecast", "field-ids", "idempotency-key"}
	return []command{
		{path: "records list", summary: "List the records of a table", needs: []string{"table"}, takes: read, run: (*app).listRecords},
		{path: "records query", summary: "List records with a query too long for an address", needs: []string{"table"},
			takes: append([]string{"file"}, read...), run: (*app).queryRecords,
			detail: "--file holds the query of the API: {\"filter\": {…}, \"sort\": […], \"fields\": […]}.\nThe flags replace what it says."},
		{path: "records get", arguments: "<record-id>", summary: "Show a record", takes: []string{"field-ids"}, run: (*app).getRecord},
		{path: "records create", summary: "Create one record, or those of a file", needs: []string{"table"}, takes: write,
			run: (*app).createRecords, detail: entriesHelp},
		{path: "records update", arguments: "[<record-id>]", summary: "Change one record, or those of a file",
			takes: append([]string{"table"}, write...), run: (*app).updateRecords,
			detail: "One record: give its id and --set or --set-json. Several: give --table and --file, with the id\nof each one. Only the fields given change; null empties a field.\n\n" + entriesHelp},
		{path: "records upsert", summary: "Update the records that exist, create the others", needs: []string{"table", "match-on"},
			takes: write, run: (*app).upsertRecords, detail: entriesHelp},
		{path: "records delete", arguments: "[<record-id>...]", summary: "Delete records", takes: []string{"table", "file", "skip", "yes", "idempotency-key"},
			run: (*app).deleteRecords, detail: "--file holds one record id per line. For more than one record, give --table.\nWithout --yes the command asks first; in a script it needs --yes."},
	}
}

func (a *app) fieldKey() string {
	if a.flags.fieldIDs {
		return "id"
	}
	return ""
}

func (a *app) getRecord(arguments []string) error {
	client, err := a.client()
	if err != nil {
		return err
	}
	found, err := client.GetRecord(a.ctx, arguments[0], api.GetRecordOptions{FieldKey: a.fieldKey()})
	if err != nil {
		return err
	}
	return a.printRecord(found.Raw)
}

func (a *app) listRecords([]string) error {
	query, err := a.query()
	if err != nil {
		return err
	}
	options := api.ListRecordsOptions{FieldKey: query.FieldKey, Fields: query.Fields, Filter: query.Filter}
	if len(query.Sort) > 0 {
		if options.Sort, err = json.Marshal(query.Sort); err != nil {
			return err
		}
	}
	client, err := a.client()
	if err != nil {
		return err
	}
	return a.printRecordPages(func(size int, cursor string) (json.RawMessage, error) {
		options.PageSize, options.Cursor = size, cursor
		return rawOf(client.ListRecords(a.ctx, a.flags.table, options))
	})
}

func (a *app) queryRecords([]string) error {
	query, err := a.query()
	if err != nil {
		return err
	}
	client, err := a.client()
	if err != nil {
		return err
	}
	return a.printRecordPages(func(size int, cursor string) (json.RawMessage, error) {
		query.PageSize, query.Cursor = &size, cursor
		return rawOf(client.QueryRecords(a.ctx, a.flags.table, query))
	})
}

func (a *app) printRecordPages(get ask) error {
	found, err := a.collect(get)
	if err != nil {
		return err
	}
	return a.printPage(found, a.printRecords)
}
