package generate

import (
	"regexp"
	"strings"

	"github.com/komence/komence-cli/internal/openapi"
)

var placeholder = regexp.MustCompile(`\{[^}]+\}`)

// operations writes one method of Client per operation, and what it takes beside the path and the body.
func (w *writer) operations() {
	for _, op := range w.contract.Operations {
		name := exported(op.ID)
		options := w.options(name, op)
		w.printf("// %s — %s.\n", name, op.Summary)
		w.printf("func (c *Client) %s(ctx context.Context%s) (Answer[%s], error) {\n",
			name, arguments(op, options), exported(openapi.RefName(op.Answers[op.Success])))
		w.printf("return call[%s](ctx, c, request{method: %q, path: %s", exported(openapi.RefName(op.Answers[op.Success])), op.Method, goPath(op))
		if options != "" {
			w.printf(", options: options.values()")
		}
		if op.Body != nil {
			w.printf(", body: body")
		}
		w.printf(", isWrite: %t})\n}\n\n", op.Effect == "write")
	}
}

func arguments(op openapi.Operation, options string) string {
	var out strings.Builder
	for _, parameter := range op.Parameters {
		if parameter.In == "path" {
			out.WriteString(", " + local(parameter.Name) + " string")
		}
	}
	if op.Body != nil {
		out.WriteString(", body " + exported(openapi.RefName(op.Body)))
	}
	if options != "" {
		out.WriteString(", options " + options)
	}
	return out.String()
}

func goPath(op openapi.Operation) string {
	pieces := []string{`"` + placeholder.ReplaceAllString(op.Path, "%s") + `"`}
	for _, parameter := range op.Parameters {
		if parameter.In == "path" {
			pieces = append(pieces, local(parameter.Name))
		}
	}
	return "path(" + strings.Join(pieces, ", ") + ")"
}

// options writes the type of the query and header values of an operation; "" when it takes none.
func (w *writer) options(name string, op openapi.Operation) string {
	var taken []openapi.Parameter
	for _, parameter := range op.Parameters {
		if parameter.In != "path" {
			taken = append(taken, parameter)
		}
	}
	if len(taken) == 0 {
		return ""
	}
	name += "Options"
	w.printf("// %s are the values of the query and the headers. A zero one is not sent.\ntype %s struct {\n", name, name)
	for _, parameter := range taken {
		w.printf("%s %s\n", exported(parameter.Name), w.optionType(name, parameter))
	}
	w.printf("}\n\nfunc (o %s) values() options {\nsent := options{}\n", name)
	for _, parameter := range taken {
		w.printf("sent.%s(%q, o.%s)\n", setter(w, name, parameter), parameter.Name, exported(parameter.Name))
	}
	w.printf("return sent\n}\n\n")
	return name
}

func (w *writer) optionType(name string, parameter openapi.Parameter) string {
	if parameter.IsJSON {
		return raw
	}
	return w.typeOf(name+exported(parameter.Name), parameter.Schema)
}

func setter(w *writer, name string, parameter openapi.Parameter) string {
	kind := w.optionType(name, parameter)
	switch {
	case parameter.In == "header":
		return "header"
	case parameter.IsJSON:
		return "json"
	case kind == "int":
		return "number"
	case strings.HasPrefix(kind, "[]") && parameter.IsJoined:
		return "joined"
	case strings.HasPrefix(kind, "[]"):
		return "repeated"
	}
	return "text"
}
