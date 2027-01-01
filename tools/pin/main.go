// Command pin moves the CLI to another published contract:
//
//	go run ./tools/pin <tag> <folder of the contract repository>
//
// It takes the file from the tag, checks it against the checksum published beside
// it, writes the copy and its pin, then the client.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/komence/komence-cli/contract"
)

const source = "docs/api-v2/openapi.yaml"

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: go run ./tools/pin <tag> <folder of the contract repository>")
	}
	if err := move(os.Args[2], os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func git(folder string, args ...string) ([]byte, error) {
	out, err := exec.Command("git", append([]string{"-C", folder}, args...)...).Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return out, nil
}

func move(folder, tag string) error {
	document, err := git(folder, "show", tag+":"+source)
	if err != nil {
		return err
	}
	published, err := git(folder, "show", tag+":"+source+".sha256")
	if err != nil {
		return err
	}
	sum := sha256.Sum256(document)
	found := hex.EncodeToString(sum[:])
	if !strings.HasPrefix(string(published), found) {
		return fmt.Errorf("the contract of %s does not match its published checksum", tag)
	}
	commit, err := git(folder, "rev-parse", tag+"^{commit}")
	if err != nil {
		return err
	}
	_, version, _ := strings.Cut(tag, "/")
	return write(document, contract.Pin{Tag: tag, Version: version, Commit: strings.TrimSpace(string(commit)), SHA256: found})
}

func write(document []byte, pin contract.Pin) error {
	written, err := json.MarshalIndent(pin, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile("contract/openapi.yaml", document, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile("contract/pin.json", append(written, '\n'), 0o644); err != nil {
		return err
	}
	generate := exec.Command("go", "run", "./tools/generate")
	generate.Stdout, generate.Stderr = os.Stdout, os.Stderr
	return generate.Run()
}
