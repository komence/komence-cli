// Command generate writes the client of internal/api from the pinned contract.
package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/komence/komence-cli/internal/generate"
	"github.com/komence/komence-cli/internal/openapi"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	document, err := os.ReadFile("contract/openapi.yaml")
	if err != nil {
		return err
	}
	contract, err := openapi.Load(document)
	if err != nil {
		return err
	}
	files, err := generate.Files(contract)
	if err != nil {
		return err
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join("internal", "api", name), content, 0o644); err != nil {
			return err
		}
	}
	return nil
}
