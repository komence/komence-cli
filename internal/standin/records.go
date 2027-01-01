package standin

import (
	"fmt"
	"slices"
	"strings"
)

// AddRecords puts records in the table, with a name each.
func (d *Data) AddRecords(names ...string) []string {
	ids := []string{}
	for _, name := range names {
		ids = append(ids, d.addRecord(map[string]any{"Nom": name})["id"].(string))
	}
	return ids
}

func (d *Data) addRecord(fields any) Object {
	record := Object{"id": d.newID("rec"), "createdTime": moment, "updatedTime": moment, "fields": fields}
	d.Records = append(d.Records, record)
	return record
}

func (d *Data) listRecords(a Asked) any { return d.page(d.Records, a.Query.Get("cursor")) }

func (d *Data) queryRecords(a Asked) any {
	cursor, _ := a.Body["cursor"].(string)
	return d.page(d.Records, cursor)
}

func (d *Data) createRecords(a Asked) any {
	made := []Object{}
	for _, record := range a.Body["records"].([]any) {
		made = append(made, d.addRecord(record.(map[string]any)["fields"]))
	}
	return Object{"data": made}
}

// updateRecords refuses the whole batch when one entry is wrong, as the API does.
func (d *Data) updateRecords(a Asked) any {
	upsert, _ := a.Body["upsert"].(map[string]any)
	entries := a.Body["records"].([]any)
	if refused := d.wrongEntry(entries, upsert != nil); refused != nil {
		return refused
	}
	data, created, updated := []Object{}, []any{}, []any{}
	for _, entry := range entries {
		fields := entry.(map[string]any)["fields"].(map[string]any)
		found := d.target(entry.(map[string]any)["id"], fields, upsert)
		if found == nil {
			found = d.addRecord(fields)
			created = append(created, found["id"])
		} else {
			merge(found, fields)
			updated = append(updated, found["id"])
		}
		data = append(data, found)
	}
	return Object{"data": data, "createdRecords": created, "updatedRecords": updated}
}

func (d *Data) wrongEntry(entries []any, isUpsert bool) any {
	for i, entry := range entries {
		id, hasID := entry.(map[string]any)["id"]
		if !isUpsert && !hasID {
			return refusal{"VALIDATION_ERROR", fmt.Sprintf("Entry %d has no id.", i)}
		}
		if hasID && index(d.Records, id) < 0 {
			return one(d.Records, id)
		}
	}
	return nil
}

func (d *Data) target(id any, fields, upsert map[string]any) Object {
	if i := index(d.Records, id); i >= 0 {
		return d.Records[i]
	}
	matchOn, _ := upsert["matchOn"].([]any)
	i := slices.IndexFunc(d.Records, func(record Object) bool {
		return !slices.ContainsFunc(matchOn, func(key any) bool {
			return record["fields"].(map[string]any)[key.(string)] != fields[key.(string)]
		})
	})
	if i < 0 {
		return nil
	}
	return d.Records[i]
}

func merge(record Object, fields map[string]any) {
	kept := record["fields"].(map[string]any)
	for key, value := range fields {
		kept[key] = value
		if value == nil {
			delete(kept, key)
		}
	}
}

func (d *Data) updateRecord(a Asked) any {
	found, ok := one(d.Records, a.path["recordId"]).(Object)
	if ok {
		merge(found, a.Body["fields"].(map[string]any))
	}
	return one(d.Records, a.path["recordId"])
}

func (d *Data) deleteRecords(a Asked) any {
	ids := strings.Split(a.Query.Get("ids"), ",")
	for _, id := range ids {
		if index(d.Records, id) < 0 {
			return one(d.Records, id)
		}
	}
	gone := []Object{}
	for _, id := range ids {
		gone = append(gone, d.remove(id))
	}
	return Object{"data": gone}
}

func (d *Data) remove(id string) Object {
	d.Records = slices.Delete(d.Records, index(d.Records, id), index(d.Records, id)+1)
	return Object{"id": id, "deleted": true}
}

func (d *Data) deleteRecord(a Asked) any {
	id := a.path["recordId"]
	if index(d.Records, id) < 0 {
		return one(d.Records, id)
	}
	return d.remove(id)
}
