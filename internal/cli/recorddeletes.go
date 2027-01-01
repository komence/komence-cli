package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/komence/komence-cli/internal/api"
)

func (a *app) deleteRecords(ids []string) error {
	ids, err := a.idsToDelete(ids)
	if err != nil {
		return err
	}
	if err := a.confirm(ids[min(max(a.flags.skip, 0), len(ids)-1):]); err != nil {
		return err
	}
	client, err := a.writer()
	if err != nil {
		return err
	}
	done, failed := a.inBatches(len(ids), func(from, to int, key string) (json.RawMessage, error) {
		if a.flags.table == "" {
			return a.deleteOne(client, ids[0], key)
		}
		return rawOf(client.DeleteRecords(a.ctx, a.flags.table, api.DeleteRecordsOptions{IDs: ids[from:to], IdempotencyKey: key}))
	})
	return a.finish(done, failed, a.countDeleted)
}

func (a *app) countDeleted(gone []json.RawMessage) error {
	a.tell(fmt.Sprintf("%d deleted.", len(gone)))
	return nil
}

func (a *app) deleteOne(client *api.Client, id, key string) (json.RawMessage, error) {
	gone, err := client.DeleteRecord(a.ctx, id, api.DeleteRecordOptions{IdempotencyKey: key})
	if err != nil {
		return nil, err
	}
	return marshal(map[string]any{"data": []json.RawMessage{gone.Raw}})
}

func (a *app) idsToDelete(ids []string) ([]string, error) {
	if a.flags.file != "" {
		content, err := a.readFile()
		if err != nil {
			return nil, err
		}
		ids = append(ids, strings.Fields(string(content))...)
	}
	if len(ids) == 0 {
		return nil, usageError("give the ids of the records, or --file")
	}
	if len(ids) > 1 && a.flags.table == "" {
		return nil, usageError("give --table to delete more than one record")
	}
	// The API refuses a batch with the same id twice; across two batches it would accept it.
	sorted := slices.Sorted(slices.Values(ids))
	if unique := slices.Compact(slices.Clone(sorted)); len(unique) != len(ids) {
		return nil, usageError("the same record is there twice")
	}
	return ids, nil
}

// confirm asks a person, and refuses to guess in a script.
func (a *app) confirm(ids []string) error {
	if a.flags.yes {
		return nil
	}
	if !a.IsTerminal || a.flags.file == "-" {
		return usageError("nothing was deleted: without a terminal to ask you, add --yes")
	}
	what := "record " + ids[0]
	if len(ids) > 1 {
		what = fmt.Sprintf("%d records of %s", len(ids), a.flags.table)
	}
	fmt.Fprintf(a.Err, "Delete %s? [y/N] ", clean(what))
	answer, _ := bufio.NewReader(a.In).ReadString('\n')
	if typed := strings.ToLower(strings.TrimSpace(answer)); typed != "y" && typed != "yes" {
		return errKept
	}
	return nil
}
