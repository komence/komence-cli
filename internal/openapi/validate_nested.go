package openapi

import (
	"slices"
	"strconv"
)

func (c *Contract) checkList(schema *Map, value any, path string) error {
	list, ok := value.([]any)
	if !ok {
		return nil
	}
	if err := checkSize(schema, "Items", len(list), path); err != nil {
		return err
	}
	items := at(schema, "items")
	if items == nil {
		return nil
	}
	for i, item := range list {
		if err := c.check(items, item, path+"/"+strconv.Itoa(i)); err != nil {
			return err
		}
	}
	return nil
}

func (c *Contract) checkObject(schema *Map, value any, path string) error {
	object, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	if err := checkSize(schema, "Properties", len(object), path); err != nil {
		return err
	}
	required, _ := schema.Get("required").([]any)
	for _, key := range required {
		if _, isThere := object[key.(string)]; !isThere {
			return wrong(path, "%q is missing", key)
		}
	}
	return c.checkProperties(schema, object, path)
}

// checkProperties goes through the keys in order: the same mistake gives the same message.
func (c *Contract) checkProperties(schema *Map, object map[string]any, path string) error {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	properties, others := at(schema, "properties"), at(schema, "additionalProperties")
	for _, key := range keys {
		rule := at(properties, key)
		if rule == nil {
			rule = others
		}
		if rule == nil && schema.Get("additionalProperties") == false {
			return wrong(path, "%q is not known", key)
		}
		if err := c.check(rule, object[key], path+"/"+key); err != nil {
			return err
		}
	}
	return nil
}
