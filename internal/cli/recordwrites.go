package cli

import (
	"encoding/json"
	"fmt"

	"github.com/komence/komence-cli/internal/api"
)

// entries are the records to write: the one of --set and --set-json, or those of --file.
func (a *app) entries(isIDNeeded, isIDAllowed bool) ([]entry, error) {
	fields, err := a.setFields()
	if err != nil {
		return nil, err
	}
	if (len(fields) > 0) == (a.flags.file != "") {
		return nil, usageError("give the content with --set and --set-json, or with --file")
	}
	if len(fields) > 0 {
		return []entry{{Fields: fields}}, nil
	}
	entries, err := a.readEntries()
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, usageError("%s holds no record", a.flags.file)
	}
	return entries, checkEntries(entries, isIDNeeded, isIDAllowed)
}

// checkEntries looks at all of them before the first is sent: a mistake at the end must not
// leave half a file written.
func checkEntries(entries []entry, isIDNeeded, isIDAllowed bool) error {
	for i, e := range entries {
		switch {
		case e.Fields == nil:
			return usageError(`record %d has no "fields"`, i+1)
		case isIDNeeded && e.ID == "":
			return usageError(`record %d has no "id"`, i+1)
		case !isIDAllowed && e.ID != "":
			return usageError(`record %d has an "id": use records update or records upsert`, i+1)
		}
	}
	return nil
}

func (a *app) typecast() *api.Typecast {
	if a.flags.typecast {
		return &a.flags.typecast
	}
	return nil
}

func (a *app) createRecords([]string) error {
	entries, err := a.entries(false, false)
	if err != nil {
		return err
	}
	client, err := a.writer()
	if err != nil {
		return err
	}
	done, failed := a.inBatches(len(entries), func(from, to int, key string) (json.RawMessage, error) {
		request := api.CreateRecordsRequest{Typecast: a.typecast()}
		for _, e := range entries[from:to] {
			request.Records = append(request.Records, api.CreateRecordsRequestRecordsItem{Fields: e.Fields})
		}
		options := api.CreateRecordsOptions{IdempotencyKey: key, FieldKey: a.fieldKey()}
		return rawOf(client.CreateRecords(a.ctx, a.flags.table, request, options))
	})
	return a.finish(done, failed, a.printRecords)
}

func (a *app) updateRecords(arguments []string) error {
	if len(arguments) == 1 {
		return a.updateRecord(arguments[0])
	}
	if a.flags.table == "" || a.flags.file == "" {
		return usageError("give a record id with --set or --set-json, or --table with --file")
	}
	entries, err := a.entries(true, true)
	if err != nil {
		return err
	}
	return a.change(entries, nil)
}

func (a *app) updateRecord(id string) error {
	fields, err := a.setFields()
	if err != nil {
		return err
	}
	if len(fields) == 0 || a.flags.file != "" {
		return usageError("one record is changed with --set and --set-json")
	}
	client, err := a.writer()
	if err != nil {
		return err
	}
	request := api.UpdateRecordRequest{Fields: fields, Typecast: a.typecast()}
	changed, err := client.UpdateRecord(a.ctx, id, request, api.UpdateRecordOptions{IdempotencyKey: a.flags.key, FieldKey: a.fieldKey()})
	if err != nil {
		return err
	}
	return a.printRecord(changed.Raw)
}

func (a *app) upsertRecords([]string) error {
	entries, err := a.entries(false, true)
	if err != nil {
		return err
	}
	return a.change(entries, &api.UpdateRecordsRequestUpsert{MatchOn: a.flags.matchOn})
}

func (a *app) change(entries []entry, upsert *api.UpdateRecordsRequestUpsert) error {
	client, err := a.writer()
	if err != nil {
		return err
	}
	done, failed := a.inBatches(len(entries), func(from, to int, key string) (json.RawMessage, error) {
		request := api.UpdateRecordsRequest{Upsert: upsert, Typecast: a.typecast()}
		for _, e := range entries[from:to] {
			request.Records = append(request.Records, api.UpdateRecordsRequestRecordsItem{ID: e.ID, Fields: e.Fields})
		}
		options := api.UpdateRecordsOptions{IdempotencyKey: key, FieldKey: a.fieldKey()}
		return rawOf(client.UpdateRecords(a.ctx, a.flags.table, request, options))
	})
	if upsert != nil && !a.flags.json {
		a.tell(fmt.Sprintf("%d created, %d updated.", len(done.Created), len(done.Updated)))
	}
	return a.finish(done, failed, a.printRecords)
}
