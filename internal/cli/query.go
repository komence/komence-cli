package cli

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/komence/komence-cli/internal/api"
)

// query is the one of --file, if there is one, with the flags on top.
func (a *app) query() (api.RecordQuery, error) {
	query, err := a.queryOfFile()
	if err != nil {
		return query, err
	}
	if a.flags.filter != "" {
		query.Filter = api.Filter(a.flags.filter)
		if !json.Valid(query.Filter) {
			return query, usageError("--filter is not JSON")
		}
	}
	if len(a.flags.sorts) > 0 {
		query.Sort = sorts(a.flags.sorts)
	}
	if len(a.flags.fields) > 0 {
		query.Fields = a.flags.fields
	}
	if a.flags.fieldIDs {
		query.FieldKey = a.fieldKey()
	}
	return query, nil
}

func (a *app) queryOfFile() (api.RecordQuery, error) {
	var query api.RecordQuery
	if a.flags.file == "" {
		return query, nil
	}
	content, err := a.readFile()
	if err != nil {
		return query, err
	}
	reader := json.NewDecoder(bytes.NewReader(content))
	reader.DisallowUnknownFields()
	if err := reader.Decode(&query); err != nil {
		return query, usageError("%s does not hold a query of the API: %v", a.flags.file, err)
	}
	return query, nil
}

func sorts(written []string) []api.Sort {
	read := make([]api.Sort, len(written))
	for i, text := range written {
		if name, ok := strings.CutSuffix(text, ":desc"); ok {
			text, read[i].Direction = name, "desc"
		}
		text = strings.TrimSuffix(text, ":asc")
		if time, ok := strings.CutPrefix(text, "@"); ok {
			read[i].Timestamp = time
		} else {
			read[i].Field = text
		}
	}
	return read
}
