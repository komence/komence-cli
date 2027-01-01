package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/komence/komence-cli/internal/standin"
)

func TestInterruptingAWaitSaysInterrupted(t *testing.T) {
	b := newCI(t)
	ctx, stop := context.WithCancel(context.Background())
	b.world.Sleep = func(context.Context, time.Duration) error { stop(); return ctx.Err() }
	b.Fail(standin.Failure{Status: 429, Code: "RATE_LIMITED", RetryAfter: "30"})
	if got := b.runIn(ctx, "workspaces", "list"); got.code != exitInterrupted || !strings.Contains(got.err, "Interrupted") {
		t.Errorf("%+v", got)
	}
}

// What the API sends is not obeyed by the terminal, in a notice as in the JSON.
func TestControlCharactersNeverReachTheTerminal(t *testing.T) {
	b := newCI(t)
	b.Fail(standin.Failure{Status: 429, Code: "ODD\x1b[2J\u009b2J", RetryAfter: "3"})
	name := "A\u009b2J\u007fB"
	b.Data.AddRecords(name)
	got := b.expect(exitDone, []string{"Waiting 3s"}, "records", "list", "--table", "tbl_1", "--json")
	if strings.ContainsAny(got.out+got.err, "\x1b\u007f\u009b") {
		t.Errorf("%q", got.out+got.err)
	}
	var read struct {
		Data []struct{ Fields map[string]any }
	}
	if err := json.Unmarshal([]byte(got.out), &read); err != nil || read.Data[0].Fields["Nom"] != name {
		t.Errorf("the data changed: %v %q", err, got.out)
	}
}

func TestARenewalThatCannotBeDoneSaysWhy(t *testing.T) {
	b := newBench(t)
	b.run("login")
	b.Fail(standin.Failure{Status: 401, Code: "AUTHENTICATION_REQUIRED"})
	b.SignIn.IsClosed = true
	got := b.expect(exitUnavailable, nil, "whoami")
	first, _, _ := strings.Cut(got.err, "\n")
	if strings.Contains(first, "bad moment") || first == "Error: " {
		t.Errorf("the refusal hides the reason: %s", first)
	}
}

// stopping is a keychain that refuses to keep an access, while the person presses Ctrl-C.
type stopping struct {
	memory
	stop func()
}

func (s stopping) Set(place string, secret []byte) error {
	if !strings.Contains(string(secret), "kma_") {
		return s.memory.Set(place, secret)
	}
	s.stop()
	return os.ErrPermission
}

func TestAnAccessThatCannotBeKeptIsEndedDespiteCtrlC(t *testing.T) {
	b := newBench(t)
	ctx, stop := context.WithCancel(context.Background())
	b.world.Keychain = stopping{memory: memory{}, stop: stop}
	got := b.runIn(ctx, "login")
	if ctx.Err() == nil || got.code == exitDone || len(b.SignIn.Connections) != 1 || b.SignIn.Open() != 0 {
		t.Errorf("%+v, %d open of %d", got, b.SignIn.Open(), len(b.SignIn.Connections))
	}
}

func TestAFormerFileThatCannotBeReadIsTold(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no such rights")
	}
	b := newBench(t)
	b.run("login", "--store", "file")
	os.Chmod(filepath.Join(b.env["KOMENCE_CONFIG_DIR"], "credentials.json"), 0o644)
	b.expect(exitDone, []string{"connected", "former sign-in may still be in", "chmod 600"}, "login", "--store", "keychain")
	got := newBench(t).expect(exitDone, nil, "login")
	if strings.Contains(got.err, "former") {
		t.Errorf("a first sign-in speaks of a former one\n%s", got.err)
	}
}

func TestAFormerAccessThatCannotBeEndedIsNotSaidKept(t *testing.T) {
	b := newBench(t)
	b.SignIn.Metadata["revocation_endpoint"] = b.URL + "/gone"
	b.run("login", "--store", "file")
	delete(b.SignIn.Metadata, "revocation_endpoint")
	got := b.expect(exitDone, []string{"connected", "former sign-in only", "page of your account"}, "login", "--store", "keychain")
	if strings.Contains(got.err, "may still be in") {
		t.Errorf("the store is blamed\n%s", got.err)
	}
	if _, err := os.Stat(filepath.Join(b.env["KOMENCE_CONFIG_DIR"], "credentials.json")); err == nil {
		t.Error("the former access is still on this computer")
	}
}
