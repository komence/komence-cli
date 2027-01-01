package standin

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/komence/komence-cli/internal/openapi"
)

// checkRequest says why a request does not follow the contract.
func (s *Server) checkRequest(op openapi.Operation, asked Asked, raw []byte) error {
	known := map[string]bool{}
	for _, parameter := range op.Parameters {
		known[parameter.Name] = parameter.In == "query"
		if err := s.checkParameter(parameter, asked); err != nil {
			return fmt.Errorf("%s: %w", parameter.Name, err)
		}
	}
	for name := range asked.Query {
		if !known[name] {
			return fmt.Errorf("the query parameter %q is not known", name)
		}
	}
	return s.checkBody(op, raw)
}

func (s *Server) checkBody(op openapi.Operation, raw []byte) error {
	if op.Body == nil && len(raw) > 0 {
		return fmt.Errorf("%s takes no body", op.ID)
	}
	if op.Body == nil {
		return nil
	}
	var body any
	if err := decode(raw, &body); err != nil {
		return err
	}
	return s.contract.Validate(op.Body, body)
}

func (s *Server) checkParameter(parameter openapi.Parameter, asked Asked) error {
	switch parameter.In {
	case "path":
		return s.contract.Validate(parameter.Schema, asked.path[parameter.Name])
	case "header":
		return s.contract.Validate(parameter.Schema, asked.Key)
	}
	values, isThere := asked.Query[parameter.Name]
	if !isThere {
		if parameter.IsRequired {
			return fmt.Errorf("it is missing")
		}
		return nil
	}
	return s.contract.Validate(parameter.Schema, s.read(parameter, values))
}

// read gives a value of the query the type its schema expects.
func (s *Server) read(parameter openapi.Parameter, values []string) any {
	kind := s.contract.Resolve(parameter.Schema).Get("type")
	switch {
	case parameter.IsJSON:
		var value any
		if decode([]byte(values[0]), &value) != nil {
			return nil
		}
		return value
	case kind == "integer":
		return json.Number(values[0])
	case kind == "array":
		return listOf(strings.Join(values, ","))
	}
	return values[0]
}

func listOf(written string) []any {
	list := []any{}
	for value := range strings.SplitSeq(written, ",") {
		list = append(list, value)
	}
	return list
}

// answer is what goes back.
type answer struct {
	status int
	body   []byte
	isLost bool
}

// follow writes an answer, and fails the test if the contract does not allow it.
func (s *Server) follow(op openapi.Operation, status int, content any) answer {
	body, err := json.Marshal(content)
	if err != nil {
		s.t.Errorf("%s: %v", op.ID, err)
	}
	var written any
	if err := decode(body, &written); err != nil {
		s.t.Errorf("%s: %v", op.ID, err)
	}
	schema, isKnown := op.Answers[fmt.Sprint(status)]
	if !isKnown {
		s.t.Errorf("the contract gives no %d to %s", status, op.ID)
	}
	if err := s.contract.Validate(schema, written); err != nil {
		s.t.Errorf("the answer of %s does not follow the contract: %v", op.ID, err)
	}
	return answer{status: status, body: body}
}

func (s *Server) refuse(status int, code, message string) answer {
	envelope := map[string]any{"error": map[string]any{"code": code, "message": message, "requestId": s.requestID()}}
	any401, _ := s.contract.Operation("getBase")
	any401.Answers = map[string]*openapi.Map{fmt.Sprint(status): any401.Answers["400"]}
	return s.follow(any401, status, envelope)
}
