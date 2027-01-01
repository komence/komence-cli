package generate

import (
	"fmt"
	"go/format"

	"github.com/komence/komence-cli/internal/openapi"
)

const header = "// Code generated from contract/openapi.yaml %s by tools/generate. DO NOT EDIT.\n\npackage api\n\n"

// Files writes the generated files of internal/api, by name.
func Files(contract *openapi.Contract) (map[string][]byte, error) {
	types, operations := &writer{contract: contract}, &writer{contract: contract}
	types.printf(header+"import \"encoding/json\"\n\n", contract.Version)
	types.printf("// ContractVersion is the contract this client was written from.\nconst ContractVersion = %q\n\n", contract.Version)
	types.types()
	operations.printf(header+"import (\n\"context\"\n\"encoding/json\"\n)\n\n", contract.Version)
	operations.operations()
	files := map[string][]byte{}
	for name, w := range map[string]*writer{"types.gen.go": types, "operations.gen.go": operations} {
		formatted, err := format.Source([]byte(w.out.String()))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		files[name] = formatted
	}
	return files, nil
}
