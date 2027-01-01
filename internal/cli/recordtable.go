package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/komence/komence-cli/internal/api"
)

// shown is a record ready to print, its fields in the order the API gave them.
type shown struct {
	id     string
	names  []string
	values map[string]string
}

func show(raw json.RawMessage) (shown, error) {
	var record struct {
		ID     string          `json:"id"`
		Fields json.RawMessage `json:"fields"`
	}
	if err := json.Unmarshal(raw, &record); err != nil {
		return shown{}, err
	}
	read := shown{id: record.ID, values: map[string]string{}}
	return read, read.fill(json.NewDecoder(bytes.NewReader(record.Fields)))
}

// fill goes through the fields one by one: a map would lose their order.
func (s *shown) fill(reader *json.Decoder) error {
	if _, err := reader.Token(); err != nil {
		return err
	}
	for reader.More() {
		token, err := reader.Token()
		if err != nil {
			return err
		}
		var value json.RawMessage
		if err := reader.Decode(&value); err != nil {
			return err
		}
		name := fmt.Sprint(token)
		s.names = append(s.names, name)
		s.values[name] = plain(value)
	}
	return nil
}

// plain writes a value as a person reads it; what it does not know stays JSON.
func plain(value json.RawMessage) string {
	var text string
	if json.Unmarshal(value, &text) == nil {
		return text
	}
	var file api.Attachment
	if json.Unmarshal(value, &file) == nil && file.Filename != "" {
		return file.Filename
	}
	var many []json.RawMessage
	if json.Unmarshal(value, &many) != nil {
		return string(value)
	}
	parts := make([]string, len(many))
	for i, one := range many {
		parts[i] = plain(one)
	}
	return strings.Join(parts, ", ")
}

// printRecords writes a table with a column for each field that has a value somewhere.
func (a *app) printRecords(items []json.RawMessage) error {
	records := make([]shown, len(items))
	var names []string
	for i, item := range items {
		record, err := show(item)
		if err != nil {
			return err
		}
		names = append(names, missingIn(names, record.names)...)
		records[i] = record
	}
	rows := make([][]string, len(records))
	for i, record := range records {
		rows[i] = []string{record.id}
		for _, name := range names {
			rows[i] = append(rows[i], record.values[name])
		}
	}
	return a.printRows(append([]string{"ID"}, names...), rows)
}

func missingIn(known, names []string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool { return slices.Contains(known, name) })
}

func (a *app) printRecord(raw json.RawMessage) error {
	record, err := show(raw)
	if err != nil {
		return err
	}
	columns := []column[api.Record]{
		{"ID", func(r api.Record) string { return r.ID }},
		{"Created", func(r api.Record) string { return r.CreatedTime }},
		{"Updated", func(r api.Record) string { return r.UpdatedTime }},
	}
	for _, name := range record.names {
		columns = append(columns, column[api.Record]{clean(name), func(api.Record) string { return record.values[name] }})
	}
	return printOne(a, raw, columns)
}
