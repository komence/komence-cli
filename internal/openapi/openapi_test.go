package openapi

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/komence/komence-cli/contract"
)

func plain(value any) any {
	switch v := value.(type) {
	case *Map:
		read := map[string]any{}
		for key, inner := range v.Values {
			read[key] = plain(inner)
		}
		return read
	case []any:
		read := []any{}
		for _, inner := range v {
			read = append(read, plain(inner))
		}
		return read
	}
	return value
}

func TestReadsTheYAMLOfTheContract(t *testing.T) {
	read, err := ParseYAML("a: 1\n'b: c': \"x\\ty\"\nlist:\n  - one\n  - k: true\n    n: null\nsame:\n- 'it''s'\ntext: |-\n  first\n\n    second\nend: a:b\n")
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]any{
		"a": json.Number("1"), "b: c": "x\ty", "list": []any{"one", map[string]any{"k": true, "n": nil}},
		"same": []any{"it's"}, "text": "first\n\n  second", "end": "a:b",
	}
	if got := plain(read); !reflect.DeepEqual(got, expected) {
		t.Errorf("%#v", got)
	}
}

func TestRefusesTheYAMLItDoesNotKnow(t *testing.T) {
	for _, source := range []string{"a: &x 1", "a: [1, 2]", "a: >\n  b", "a: 1\na: 2", "a: 1 # note", "\ta: 1", "a: 1\n   b: 2"} {
		if _, err := ParseYAML(source); err == nil {
			t.Errorf("%q was accepted", source)
		}
	}
}

func TestValidatesAsTheContractSays(t *testing.T) {
	read, err := Load(contract.Document)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ schema, value, problem string }{
		{"CreateBaseRequest", `{"name":"A"}`, ""},
		{"CreateBaseRequest", `{"name":""}`, "at least"},
		{"CreateBaseRequest", `{}`, "missing"},
		{"CreateBaseRequest", `{"name":"A","colour":1}`, "not known"},
		{"Sort", `{"field":"A","timestamp":"createdTime"}`, "2 forms"},
		{"Filter", `{"and":[{"field":"A","is":1},{"field":"B","isEmpty":true}]}`, ""},
		{"Filter", `{"field":"A"}`, "at least"},
		{"TableId", `"bas_1"`, "does not look like"},
		{"Role", `"a new one"`, ""},
		{"WorkspacePage", `{"data":[],"hasMore":false,"nextCursor":null,"new":1}`, ""},
		{"NumberValueInput", `1e22`, "over"},
		{"FieldCreate", `{"name":"A","type":"lookup"}`, "/"},
	}
	for _, c := range cases {
		var value any
		reader := json.NewDecoder(strings.NewReader(c.value))
		reader.UseNumber()
		if err := reader.Decode(&value); err != nil {
			t.Fatal(err)
		}
		err := read.Validate(read.Schemas.Get(c.schema).(*Map), value)
		if (err == nil) != (c.problem == "") || err != nil && !strings.Contains(err.Error(), c.problem) {
			t.Errorf("%s %s: %v", c.schema, c.value, err)
		}
	}
}
