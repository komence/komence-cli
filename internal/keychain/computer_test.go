//go:build keychain

package keychain

import "testing"

// Run by the release on macOS and Windows, or by a person: go test -tags keychain ./internal/keychain
func TestTheKeychainOfThisComputer(t *testing.T) {
	if err := Probe(System()); err != nil {
		t.Fatal(err)
	}
}
