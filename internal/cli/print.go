package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"text/tabwriter"
	"unicode"
)

// longestCell keeps a table readable; --json gives everything.
const longestCell = 60

// clean makes a text of the API safe for a terminal: a name must not move the cursor or change colours.
func clean(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, text)
}

func cell(text string) string {
	runes := []rune(clean(text))
	if len(runes) > longestCell {
		return string(runes[:longestCell-1]) + "…"
	}
	return string(runes)
}

// printJSON writes the data as the API sent it, what this program does not know included.
func (a *app) printJSON(raw json.RawMessage) error {
	var laid bytes.Buffer
	if err := json.Indent(&laid, raw, "", "  "); err != nil {
		return err
	}
	_, err := fmt.Fprintln(a.Out, escapeControls(laid.String()))
	return err
}

// escapeControls writes U+007F to U+009F as JSON escapes: JSON lets them through, and a terminal
// may obey them. The others are already escaped. The data stays the same.
func escapeControls(laid string) string {
	var out strings.Builder
	for _, r := range laid {
		if r >= 0x7f && r <= 0x9f {
			fmt.Fprintf(&out, `\u%04x`, r)
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

func (a *app) printValue(value any) error {
	raw, err := marshal(value)
	if err != nil {
		return err
	}
	return a.printJSON(raw)
}

func marshal(value any) (json.RawMessage, error) {
	var written bytes.Buffer
	encoder := json.NewEncoder(&written)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(value)
	return written.Bytes(), err
}

// column is one value of an object, in a table or on a line of its own.
type column[T any] struct {
	title string
	value func(T) string
}

func (a *app) printRows(titles []string, rows [][]string) error {
	table := tabwriter.NewWriter(a.Out, 0, 0, 2, ' ', 0)
	for _, row := range append([][]string{titles}, rows...) {
		cells := make([]string, len(row))
		for i, text := range row {
			cells[i] = cell(text)
		}
		fmt.Fprintln(table, strings.TrimRight(strings.Join(cells, "\t"), "\t"))
	}
	return table.Flush()
}

func printTable[T any](a *app, items []json.RawMessage, columns []column[T]) error {
	titles := make([]string, len(columns))
	for i, c := range columns {
		titles[i] = c.title
	}
	rows := make([][]string, len(items))
	for i, item := range items {
		var read T
		if err := json.Unmarshal(item, &read); err != nil {
			return err
		}
		for _, c := range columns {
			rows[i] = append(rows[i], c.value(read))
		}
	}
	return a.printRows(titles, rows)
}

// printOne writes one object, a value per line.
func printOne[T any](a *app, raw json.RawMessage, columns []column[T]) error {
	if a.flags.json {
		return a.printJSON(raw)
	}
	var read T
	if err := json.Unmarshal(raw, &read); err != nil {
		return err
	}
	table := tabwriter.NewWriter(a.Out, 0, 0, 2, ' ', 0)
	for _, c := range columns {
		fmt.Fprintf(table, "%s\t%s\n", c.title, clean(c.value(read)))
	}
	return table.Flush()
}
