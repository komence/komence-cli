package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/komence/komence-cli/internal/api"
)

// readFile reads what --file names; « - » is the input.
func (a *app) readFile() ([]byte, error) {
	if a.flags.file == "-" {
		return io.ReadAll(a.In)
	}
	content, err := os.ReadFile(a.flags.file)
	if err != nil {
		return nil, usageError("the file cannot be read: %v", err)
	}
	return content, nil
}

// entry is one record to write.
type entry struct {
	ID     string                     `json:"id"`
	Fields map[string]json.RawMessage `json:"fields"`
}

// readEntries accepts a JSON array of records, the API's own {"records": […]}, or one record per line.
func (a *app) readEntries() ([]entry, error) {
	content, err := a.readFile()
	if err != nil {
		return nil, err
	}
	raws, err := splitEntries(content)
	if err != nil {
		return nil, usageError("%s is not JSON this command can read: %v", a.flags.file, err)
	}
	entries := make([]entry, len(raws))
	for i, raw := range raws {
		reader := json.NewDecoder(bytes.NewReader(raw))
		reader.DisallowUnknownFields()
		if err := reader.Decode(&entries[i]); err != nil {
			return nil, usageError(`record %d is not written {"fields": {…}}: %v`, i+1, err)
		}
	}
	return entries, nil
}

func splitEntries(content []byte) ([]json.RawMessage, error) {
	var found []json.RawMessage
	reader := json.NewDecoder(bytes.NewReader(content))
	for {
		var next json.RawMessage
		if err := reader.Decode(&next); errors.Is(err, io.EOF) {
			return found, nil
		} else if err != nil {
			return nil, err
		}
		entries, err := unwrap(next)
		if err != nil {
			return nil, err
		}
		found = append(found, entries...)
	}
}

func unwrap(raw json.RawMessage) ([]json.RawMessage, error) {
	var many []json.RawMessage
	if json.Unmarshal(raw, &many) == nil && many != nil {
		return many, nil
	}
	var request map[string]json.RawMessage
	if json.Unmarshal(raw, &request) != nil || request["records"] == nil {
		return []json.RawMessage{raw}, nil
	}
	// A key left aside in silence, like "typecast", would change what the person asked for.
	if len(request) > 1 {
		return nil, errors.New(`"records" must be the only key: give the rest with flags`)
	}
	if json.Unmarshal(request["records"], &many) != nil || many == nil {
		return nil, errors.New(`"records" is not an array`)
	}
	return many, nil
}

// setFields reads --set and --set-json.
func (a *app) setFields() (map[string]json.RawMessage, error) {
	fields := map[string]json.RawMessage{}
	for _, written := range a.flags.sets {
		name, text, ok := strings.Cut(written, "=")
		if !ok {
			return nil, usageError("--set is followed by <field>=<text>")
		}
		value, err := marshal(text)
		if err != nil {
			return nil, err
		}
		fields[name] = value
	}
	for _, written := range a.flags.jsonSets {
		name, value, ok := strings.Cut(written, "=")
		if !ok || !json.Valid([]byte(value)) {
			return nil, usageError(`--set-json is followed by <field>=<json>, like Users=1200 or 'Tags=["a","b"]'`)
		}
		fields[name] = json.RawMessage(value)
	}
	return fields, nil
}

// writer is a client for one or more writes, with a key to name them: a write whose answer is
// lost can be sent again by the person, and be done once.
func (a *app) writer() (*api.Client, error) {
	if len(a.flags.key) > longestKey {
		return nil, usageError("--idempotency-key takes %d characters at most", longestKey)
	}
	a.isKeyGiven = a.flags.key != ""
	if !a.isKeyGiven {
		a.flags.key = api.NewKey()
	}
	return a.client()
}

// longestKey leaves room, in the 255 of the API, for the number of a batch.
const longestKey = 240
