package cli

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/komence/komence-cli/internal/api"
	"github.com/komence/komence-cli/internal/standin"
)

// TestMain lets this test program be the CLI itself, so that several real processes can run.
func TestMain(m *testing.M) {
	if os.Getenv("KOMENCE_TEST_AS_CLI") == "" {
		os.Exit(m.Run())
	}
	os.Exit(Run(context.Background(), World{
		Args: os.Args[1:], In: os.Stdin, Out: os.Stdout, Err: os.Stderr, Getenv: os.Getenv,
		Keychain: memory{}, Sleep: api.Sleep, RequestTimeout: 20 * time.Second,
	}))
}

// signedInWithAnOldAccess is a person who comes back after a while.
func signedInWithAnOldAccess(b *bench) {
	b.SignIn.Life = time.Second
	if got := b.run("login", "--store", "file"); got.code != exitDone {
		b.t.Fatal(got)
	}
	b.Hold(func() { b.SignIn.Life = time.Hour })
}

func TestProcessesThatRenewTogetherStaySignedIn(t *testing.T) {
	b := newBench(t)
	signedInWithAnOldAccess(b)
	before, after := 0, 0
	b.Hold(func() { before = b.SignIn.Renewals })
	var all sync.WaitGroup
	for range 8 {
		all.Go(func() {
			command := exec.Command(os.Args[0], "whoami")
			command.Env = append(os.Environ(), "KOMENCE_TEST_AS_CLI=1", "KOMENCE_TOKEN=",
				"KOMENCE_CONFIG_DIR="+b.env["KOMENCE_CONFIG_DIR"], "KOMENCE_API_URL="+b.Address())
			if out, err := command.CombinedOutput(); err != nil {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
	all.Wait()
	b.Hold(func() { after = b.SignIn.Renewals })
	if renewed := after - before; renewed != 1 || b.SignIn.Open() != 1 {
		t.Errorf("%d renewals, %d open", renewed, b.SignIn.Open())
	}
}

// The API may refuse an access that this computer believes good: its clock is wrong, for instance.
func TestAnAccessRefusedByTheAPIIsRenewedOnce(t *testing.T) {
	b := newBench(t)
	b.run("login")
	b.Fail(standin.Failure{Operation: "listWorkspaces", Status: 401, Code: "AUTHENTICATION_REQUIRED"})
	b.expect(exitDone, []string{"Alpha"}, "whoami")
	if b.SignIn.Renewals != 1 {
		t.Errorf("%d renewals", b.SignIn.Renewals)
	}
}

func TestARevokedToolIsToldToSignInAgain(t *testing.T) {
	b := newBench(t)
	b.run("login")
	b.SignIn.End("")
	b.expect(exitSignedOut, []string{"has ended", "komence login", "AUTHENTICATION_REQUIRED", "request req_"}, "whoami")
	if len(b.kept) != 0 {
		t.Error("an access that ended is still kept")
	}
	b.expect(exitSignedOut, []string{"not signed in"}, "whoami")
}

// full is a keychain that stops keeping.
type full struct{ memory }

func (full) Set(string, []byte) error { return os.ErrPermission }

func TestARenewalThatCannotBeKeptIsEnded(t *testing.T) {
	b := newBench(t)
	b.SignIn.Life = time.Second
	b.run("login")
	b.world.Keychain = full{b.kept}
	if got := b.run("whoami"); got.code == exitDone || b.SignIn.Open() != 0 {
		t.Errorf("%+v, %d open", got, b.SignIn.Open())
	}
}

func TestACIJobUsesItsTokenAndKeepsNothing(t *testing.T) {
	b := newCI(t)
	b.expect(exitDone, []string{"Camille"}, "whoami")
	if left, _ := os.ReadDir(b.env["KOMENCE_CONFIG_DIR"]); len(left) != 0 || len(b.kept) != 0 {
		t.Errorf("%v %v", left, b.kept)
	}
	b.env["KOMENCE_TOKEN"] = "kmc_wrongtoken"
	got := b.expect(exitSignedOut, []string{"KOMENCE_TOKEN was refused"}, "whoami")
	if strings.Contains(got.err, "kmc_") {
		t.Error("the token is printed")
	}
}

func TestATokenTypedInACommandIsRefusedAndNotRepeated(t *testing.T) {
	b := newCI(t)
	b.env["KOMENCE_TOKEN"] = "an-odd-token"
	for _, typed := range []string{"kmc_abcdefghijkl", "--token=kma_1_abcdefghijkl", "an-odd-token"} {
		got := b.expect(exitUsage, []string{"never be typed", "KOMENCE_TOKEN"}, "whoami", typed)
		if strings.Contains(got.err+got.out, "abcdefgh") || strings.Contains(got.err, "an-odd-token") {
			t.Errorf("repeated: %s", got.err)
		}
	}
	if len(b.Asked()) != 0 {
		t.Error("something was sent")
	}
}
