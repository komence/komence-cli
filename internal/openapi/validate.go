package openapi

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"unicode/utf8"
)

// known are the words the validator checks or may ignore. Any other one in a
// schema is an error: a rule nobody checks must not look checked.
var known = map[string]bool{
	"$ref": true, "type": true, "enum": true, "const": true, "properties": true, "required": true,
	"additionalProperties": true, "items": true, "anyOf": true, "oneOf": true, "allOf": true,
	"minimum": true, "maximum": true, "minLength": true, "maxLength": true, "pattern": true,
	"minItems": true, "maxItems": true, "minProperties": true, "maxProperties": true,
	"description": true, "example": true, "examples": true, "default": true, "format": true,
	"readOnly": true, "title": true, "x-extensible-enum": true, "x-komence-value-schemas": true,
}

// Validate says why value, decoded with json.Number, does not follow schema.
func (c *Contract) Validate(schema *Map, value any) error { return c.check(schema, value, "") }

func (c *Contract) check(schema *Map, value any, path string) error {
	schema = c.Resolve(schema)
	if schema == nil {
		return nil
	}
	for _, key := range schema.Keys {
		if !known[key] {
			return fmt.Errorf("%s: the word %q of the contract is not checked here", path, key)
		}
	}
	checks := []func(*Map, any, string) error{c.checkKind, c.checkUnion, c.checkObject, c.checkList, checkText, checkNumber}
	for _, check := range checks {
		if err := check(schema, value, path); err != nil {
			return err
		}
	}
	return nil
}

func wrong(path, format string, args ...any) error {
	return fmt.Errorf("%s: %s", path+"/", fmt.Sprintf(format, args...))
}

// kinds of a JSON value; an integer is a number too.
func kinds(value any) []string {
	switch v := value.(type) {
	case nil:
		return []string{"null"}
	case string:
		return []string{"string"}
	case bool:
		return []string{"boolean"}
	case []any:
		return []string{"array"}
	case json.Number:
		if _, err := v.Int64(); err == nil {
			return []string{"number", "integer"}
		}
		return []string{"number"}
	}
	return []string{"object"}
}

func (c *Contract) checkKind(schema *Map, value any, path string) error {
	allowed, isList := schema.Get("type").([]any)
	if one := schema.Get("type"); one != nil && !isList {
		allowed = []any{one}
	}
	isKind := func(kind any) bool { return slices.Contains(kinds(value), kind.(string)) }
	if len(allowed) > 0 && !slices.ContainsFunc(allowed, isKind) {
		return wrong(path, "%v expected, %s found", allowed, kinds(value)[0])
	}
	isEqual := func(other any) bool { return reflect.DeepEqual(other, value) }
	if values, ok := schema.Get("enum").([]any); ok && !slices.ContainsFunc(values, isEqual) {
		return wrong(path, "%v is not one of %v", value, values)
	}
	if constant := schema.Get("const"); constant != nil && !isEqual(constant) {
		return wrong(path, "%v expected", constant)
	}
	return nil
}

// checkUnion counts the branches a value follows: all of allOf, one or more of anyOf, one of oneOf.
func (c *Contract) checkUnion(schema *Map, value any, path string) error {
	for _, word := range []string{"allOf", "anyOf", "oneOf"} {
		branches, _ := schema.Get(word).([]any)
		if len(branches) == 0 {
			continue
		}
		followed, last := c.follow(branches, value, path)
		if word == "allOf" && last != nil || followed == 0 {
			return last
		}
		if word == "oneOf" && followed != 1 {
			return wrong(path, "%d forms fit where one is expected", followed)
		}
	}
	return nil
}

func (c *Contract) follow(branches []any, value any, path string) (followed int, last error) {
	for _, branch := range branches {
		if err := c.check(branch.(*Map), value, path); err != nil {
			last = err
		} else {
			followed++
		}
	}
	return followed, last
}

func checkText(schema *Map, value any, path string) error {
	written, ok := value.(string)
	if !ok {
		return nil
	}
	if err := checkSize(schema, "Length", utf8.RuneCountInString(written), path); err != nil {
		return err
	}
	if pattern := text(schema, "pattern"); pattern != "" && !regexp.MustCompile(pattern).MatchString(written) {
		return wrong(path, "%q does not look like %s", written, pattern)
	}
	return nil
}

func checkNumber(schema *Map, value any, path string) error {
	written, ok := value.(json.Number)
	if !ok {
		return nil
	}
	number, _ := written.Float64()
	if low, ok := limit(schema, "minimum"); ok && number < low {
		return wrong(path, "%v is under %v", written, low)
	}
	if high, ok := limit(schema, "maximum"); ok && number > high {
		return wrong(path, "%v is over %v", written, high)
	}
	return nil
}

func limit(schema *Map, key string) (float64, bool) {
	written, ok := schema.Get(key).(json.Number)
	if !ok {
		return 0, false
	}
	value, err := strconv.ParseFloat(string(written), 64)
	return value, err == nil
}

func checkSize(schema *Map, unit string, size int, path string) error {
	if low, ok := limit(schema, "min"+unit); ok && float64(size) < low {
		return wrong(path, "a size of %d, %v at least", size, low)
	}
	if high, ok := limit(schema, "max"+unit); ok && float64(size) > high {
		return wrong(path, "a size of %d, %v at most", size, high)
	}
	return nil
}
