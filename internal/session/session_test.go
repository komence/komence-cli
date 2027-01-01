package session

import (
	"context"
	"testing"
	"time"

	"github.com/komence/komence-cli/internal/keychain"
)

// Two sign-ins at once would take the trial of the other for a keychain that does not work.
func TestTheTrialOfTheStoreWaitsForTheOtherCommand(t *testing.T) {
	folder := t.TempDir()
	kept := Kept{Folder: folder, Store: keychain.File(folder + "/credentials.json")}
	unlock, err := lock(t.Context(), folder)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second/5)
	defer cancel()
	if kept.Probe(ctx) == nil {
		t.Error("the store was tried while another command held it")
	}
	unlock()
	if err := kept.Probe(t.Context()); err != nil {
		t.Error(err)
	}
}
