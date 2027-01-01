// Package openapi reads the pinned contract. Go's standard library has no YAML,
// and the CLI takes no module: this reader knows the part of YAML the contract is
// written in, and stops on anything else rather than guess.
package openapi

import (
	"fmt"
	"strings"
)

// Map is a YAML mapping that keeps the order it was written in.
type Map struct {
	Keys   []string
	Values map[string]any
}

// Get returns the value of key, or nil.
func (m *Map) Get(key string) any {
	if m == nil {
		return nil
	}
	return m.Values[key]
}

func (m *Map) add(key string, value any) bool {
	if _, isTwice := m.Values[key]; isTwice {
		return false
	}
	m.Keys = append(m.Keys, key)
	m.Values[key] = value
	return true
}

type line struct {
	indent int
	text   string
	raw    string
	number int
}

type reader struct {
	lines []line
	next  int
}

// SyntaxError says which line the reader does not understand.
type SyntaxError struct {
	Line   int
	Reason string
}

func (e *SyntaxError) Error() string { return fmt.Sprintf("line %d: %s", e.Line, e.Reason) }

// ParseYAML reads one document: *Map, []any, string, json.Number, bool or nil.
func ParseYAML(source string) (any, error) {
	r := &reader{}
	for i, raw := range strings.Split(source, "\n") {
		text := strings.TrimLeft(raw, " ")
		if strings.HasPrefix(text, "\t") {
			return nil, &SyntaxError{i + 1, "a tab cannot indent"}
		}
		r.lines = append(r.lines, line{len(raw) - len(text), strings.TrimRight(text, " "), raw, i + 1})
	}
	r.skipBlank()
	value, err := r.block(0)
	if err == nil && r.current() != nil {
		err = r.fail("unexpected indentation")
	}
	return value, err
}

func (r *reader) skipBlank() {
	for r.next < len(r.lines) && r.lines[r.next].text == "" {
		r.next++
	}
}

func (r *reader) current() *line {
	if r.next >= len(r.lines) {
		return nil
	}
	return &r.lines[r.next]
}

func (r *reader) advance() {
	r.next++
	r.skipBlank()
}

func (r *reader) fail(reason string) error {
	number := len(r.lines)
	if at := r.current(); at != nil {
		number = at.number
	}
	return &SyntaxError{number, reason}
}

func isItem(text string) bool { return text == "-" || strings.HasPrefix(text, "- ") }

func (r *reader) block(indent int) (any, error) {
	if at := r.current(); at != nil && isItem(at.text) {
		return r.sequence(indent)
	}
	return r.mapping(indent)
}

func (r *reader) mapping(indent int) (any, error) {
	m := &Map{Values: map[string]any{}}
	for at := r.current(); at != nil && at.indent == indent && !isItem(at.text); at = r.current() {
		key, rest, ok := splitKey(at.text)
		if !ok {
			return nil, r.fail("a key was expected")
		}
		value, err := r.value(indent, rest)
		if err != nil {
			return nil, err
		}
		if !m.add(key, value) {
			return nil, &SyntaxError{at.number, "the key " + key + " is there twice"}
		}
	}
	return m, nil
}

func (r *reader) sequence(indent int) (any, error) {
	items := []any{}
	for at := r.current(); at != nil && at.indent == indent && isItem(at.text); at = r.current() {
		item, err := r.item(at)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// item reads what follows « - »: a mapping that starts on the same line, or one value.
func (r *reader) item(at *line) (any, error) {
	rest := strings.TrimLeft(at.text[1:], " ")
	_, _, isMapping := splitKey(rest)
	if !isMapping && !isItem(rest) {
		return r.value(at.indent, rest)
	}
	at.indent += len(at.text) - len(rest)
	at.text = rest
	return r.block(at.indent)
}

// value reads what follows a key: on its line, or in the deeper block under it.
func (r *reader) value(indent int, rest string) (any, error) {
	if rest == "|" || rest == "|-" {
		return r.literal(indent, rest == "|"), nil
	}
	if rest != "" {
		value, reason := scalar(rest)
		if reason != "" {
			return nil, r.fail(reason)
		}
		r.advance()
		return value, nil
	}
	r.advance()
	below := r.current()
	if below == nil || below.indent < indent || (below.indent == indent && !isItem(below.text)) {
		return nil, nil
	}
	return r.block(below.indent)
}
