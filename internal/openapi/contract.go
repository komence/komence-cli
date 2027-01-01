package openapi

import (
	"fmt"
	"strings"
)

// Contract is the document, with its operations found and its references followed.
type Contract struct {
	Version    string
	Server     string
	Schemas    *Map
	Operations []Operation
	root       *Map
}

// Operation is one method on one path.
type Operation struct {
	ID, Method, Path, Summary string
	// Effect is « read » or « write ».
	Effect     string
	Parameters []Parameter
	// Body is the schema of the JSON body, nil without one.
	Body *Map
	// Answers holds the schema of each status.
	Answers map[string]*Map
	// Success is the status of a request that worked.
	Success string
}

// Parameter is one value of the path, the query or the headers.
type Parameter struct {
	Name, In   string
	IsRequired bool
	// IsJSON marks a value written as JSON text in the query.
	IsJSON bool
	// IsJoined marks a list written with commas rather than repeated.
	IsJoined bool
	Schema   *Map
}

// Load reads a contract.
func Load(document []byte) (*Contract, error) {
	parsed, err := ParseYAML(string(document))
	if err != nil {
		return nil, err
	}
	root, ok := parsed.(*Map)
	if !ok {
		return nil, fmt.Errorf("the contract is not a mapping")
	}
	c := &Contract{root: root, Schemas: at(root, "components", "schemas")}
	c.Version = text(at(root, "info"), "version")
	if servers, _ := root.Get("servers").([]any); len(servers) > 0 {
		c.Server = text(servers[0], "url")
	}
	c.readOperations()
	return c, nil
}

func at(from any, keys ...string) *Map {
	m, _ := from.(*Map)
	for _, key := range keys {
		m, _ = m.Get(key).(*Map)
	}
	return m
}

func text(from any, key string) string {
	m, _ := from.(*Map)
	s, _ := m.Get(key).(string)
	return s
}

var methods = []string{"get", "post", "patch", "put", "delete"}

func (c *Contract) readOperations() {
	paths := at(c.root, "paths")
	for _, path := range paths.Keys {
		item := at(paths, path)
		for _, method := range methods {
			if found := at(item, method); found != nil {
				c.Operations = append(c.Operations, c.operation(method, path, item, found))
			}
		}
	}
}

func (c *Contract) operation(method, path string, item, found *Map) Operation {
	op := Operation{
		ID: text(found, "operationId"), Method: strings.ToUpper(method), Path: path,
		Summary: text(found, "summary"), Effect: text(found, "x-komence-effect"),
		Body:    jsonSchema(at(found, "requestBody")),
		Answers: map[string]*Map{},
	}
	for _, list := range []any{item.Get("parameters"), found.Get("parameters")} {
		op.Parameters = append(op.Parameters, c.parameters(list)...)
	}
	responses := at(found, "responses")
	for _, status := range responses.Keys {
		op.Answers[status] = jsonSchema(c.Resolve(at(responses, status)))
		if strings.HasPrefix(status, "2") {
			op.Success = status
		}
	}
	return op
}

func jsonSchema(holder *Map) *Map { return at(holder, "content", "application/json", "schema") }

func (c *Contract) parameters(list any) []Parameter {
	items, _ := list.([]any)
	read := make([]Parameter, 0, len(items))
	for _, item := range items {
		written := c.Resolve(item.(*Map))
		p := Parameter{Name: text(written, "name"), In: text(written, "in"), Schema: at(written, "schema")}
		p.IsRequired = written.Get("required") == true
		p.IsJoined = written.Get("explode") == false
		if p.Schema == nil {
			p.IsJSON, p.Schema = true, jsonSchema(written)
		}
		read = append(read, p)
	}
	return read
}

// RefName is the last part of a reference, "" when the schema is none.
func RefName(schema *Map) string {
	ref := text(schema, "$ref")
	return ref[strings.LastIndex(ref, "/")+1:]
}

// Resolve follows a reference to what it names.
func (c *Contract) Resolve(schema *Map) *Map {
	for {
		ref := text(schema, "$ref")
		if ref == "" {
			return schema
		}
		schema = at(c.root, strings.Split(strings.TrimPrefix(ref, "#/"), "/")...)
	}
}

// Operation finds one by its id.
func (c *Contract) Operation(id string) (Operation, bool) {
	for _, op := range c.Operations {
		if op.ID == id {
			return op, true
		}
	}
	return Operation{}, false
}
