package openapi

import (
	"encoding/json"
	"regexp"
	"strings"
)

// literal reads a `|` block: the lines deeper than its key, without their common indent.
func (r *reader) literal(indent int, keepsEnd bool) string {
	r.next++
	var kept []string
	margin := -1
	for ; r.next < len(r.lines); r.next++ {
		at := r.lines[r.next]
		if at.text != "" && at.indent <= indent {
			break
		}
		if margin < 0 && at.text != "" {
			margin = at.indent
		}
		kept = append(kept, at.raw[min(max(margin, 0), len(at.raw)):])
	}
	text := strings.TrimRight(strings.Join(kept, "\n"), "\n")
	if keepsEnd {
		text += "\n"
	}
	return text
}

// quotedEnd is where the quoted text at the start of s closes, or -1.
func quotedEnd(s string) int {
	quote := s[0]
	for i := 1; i < len(s); i++ {
		switch {
		case s[i] == '\\' && quote == '"':
			i++
		case s[i] == quote && quote == '\'' && i+1 < len(s) && s[i+1] == quote:
			i++
		case s[i] == quote:
			return i
		}
	}
	return -1
}

func isQuoted(s string) bool { return s != "" && (s[0] == '\'' || s[0] == '"') }

// splitKey splits « key: rest ». A quoted key may hold a colon.
func splitKey(text string) (key, rest string, ok bool) {
	end := 0
	if isQuoted(text) {
		if end = quotedEnd(text) + 1; end == 0 {
			return "", "", false
		}
	}
	after := text[end:]
	colon := strings.Index(after+" ", ": ")
	if colon < 0 || (end > 0 && colon != 0) {
		return "", "", false
	}
	written, _ := scalarText(text[:end+colon])
	return written, strings.TrimSpace(after[min(colon+1, len(after)):]), true
}

func scalarText(s string) (text, reason string) {
	if !isQuoted(s) {
		return s, ""
	}
	if quotedEnd(s) != len(s)-1 {
		return "", "a quoted text does not end on its line"
	}
	if s[0] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'"), ""
	}
	if json.Unmarshal([]byte(s), &text) != nil {
		return "", "an escape is not known"
	}
	return text, ""
}

var (
	number = regexp.MustCompile(`^-?(0|[1-9]\d*)(\.\d+)?([eE][+-]?\d+)?$`)
	words  = map[string]any{"true": true, "false": false, "null": nil, "~": nil}
)

// scalar reads one value on one line; reason is why it cannot.
func scalar(s string) (value any, reason string) {
	if isQuoted(s) {
		return first(scalarText(s))
	}
	if s == "[]" {
		return []any{}, ""
	}
	if s == "{}" {
		return &Map{Values: map[string]any{}}, ""
	}
	if known, isWord := words[s]; isWord {
		return known, ""
	}
	if number.MatchString(s) {
		return json.Number(s), ""
	}
	if strings.ContainsRune("[]{}&*!|>%@`,?#", rune(s[0])) || strings.Contains(s, " #") {
		return nil, "this form of YAML is not read here"
	}
	return s, ""
}

func first(text, reason string) (any, string) { return text, reason }
