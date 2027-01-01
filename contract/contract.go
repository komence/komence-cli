// Package contract holds the pinned copy of the Komence API v2 contract. Nobody
// edits it: `go run ./tools/pin <tag>` replaces the file, the pin and the client.
package contract

import (
	_ "embed"
	"encoding/json"
)

// Document is openapi.yaml, as published.
//
//go:embed openapi.yaml
var Document []byte

//go:embed pin.json
var pin []byte

// Pin says which published contract Document is.
type Pin struct {
	Tag     string `json:"tag"`
	Version string `json:"version"`
	Commit  string `json:"commit"`
	SHA256  string `json:"sha256"`
}

// ReadPin reads pin.json.
func ReadPin() (Pin, error) {
	var read Pin
	err := json.Unmarshal(pin, &read)
	return read, err
}
