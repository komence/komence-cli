package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/komence/komence-cli/internal/keychain"
	"github.com/komence/komence-cli/internal/signin"
)

func TestSignsInWithABrowser(t *testing.T) {
	b := newBench(t)
	b.expect(exitDone, []string{"connected", "Camille Martin", "read and write", "Alpha", "Bêta", "the test keychain"}, "login")
	if b.SignIn.Open() != 1 || len(b.kept) != 1 {
		t.Errorf("%d connections, %d kept", b.SignIn.Open(), len(b.kept))
	}
	b.expect(exitDone, []string{"Camille Martin"}, "whoami")
}

func (b *bench) expectNothingLeft() {
	b.t.Helper()
	if len(b.kept) != 0 || b.SignIn.Open() != 0 {
		b.t.Errorf("%d kept, %d connections", len(b.kept), b.SignIn.Open())
	}
	left, _ := os.ReadDir(b.env["KOMENCE_CONFIG_DIR"])
	// The lock between two commands is an empty file.
	left = slices.DeleteFunc(left, func(f os.DirEntry) bool { return f.Name() == "lock" })
	if len(left) != 0 {
		b.t.Errorf("files are left: %v", left)
	}
}

func TestRefusingInTheBrowserLeavesNothing(t *testing.T) {
	b := newBench(t)
	b.SignIn.Person = "refuse"
	b.expect(exitRefused, []string{"refused", "nothing is kept"}, "login")
	b.expectNothingLeft()
}

func TestAPageThatIsClosedEndsTheWait(t *testing.T) {
	b := newBench(t)
	b.SignIn.Person = ""
	b.world.Browser.Patience = 50 * time.Millisecond
	b.expect(exitSignedOut, []string{"10 minutes", "nothing is kept"}, "login")
	b.expectNothingLeft()
}

func TestSignsInFromAnotherDevice(t *testing.T) {
	b := newBench(t)
	b.world.Browser = signin.Browser{}
	b.typing("000000\n\n" + b.SignIn.Digits + "\n")
	b.expect(exitDone, []string{"/connect/device", "BCDF-GHJK", "not the digits", "connected"}, "login")
}

func TestDigitsThatAreNotTakenAreAskedAgain(t *testing.T) {
	b := newBench(t)
	b.SignIn.IsHurried = true
	b.typing(b.SignIn.Digits + "\n" + b.SignIn.Digits + "\n")
	b.expect(exitDone, []string{"did not take the digits", "connected"}, "login", "--device")
}

func TestDigitsTypedTooEarlyAreAskedAgain(t *testing.T) {
	b := newBench(t)
	b.SignIn.Person = ""
	b.typing(b.SignIn.Digits + "\n")
	b.expect(exitOther, []string{"Allow it there first", "nothing was connected"}, "login", "--device")
	b.expectNothingLeft()
}

func TestRefusingOnAnotherDevice(t *testing.T) {
	b := newBench(t)
	b.SignIn.Person = "refuse"
	b.sitting()
	b.expect(exitRefused, []string{"refused"}, "login", "--device")
	b.expectNothingLeft()
}

func TestADeviceRequestThatEndsIsOver(t *testing.T) {
	b := newBench(t)
	b.SignIn.Person, b.SignIn.Seconds = "", 1
	b.sitting()
	b.expect(exitSignedOut, []string{"10 minutes"}, "login", "--device")
	b.expectNothingLeft()
}

func TestWithoutATerminalNorABrowserATokenIsNeeded(t *testing.T) {
	b := newBench(t)
	b.expect(exitOther, []string{"KOMENCE_TOKEN"}, "login", "--device")
	b.expectNothingLeft()
}

func TestInterruptingLeavesNothing(t *testing.T) {
	b := newBench(t)
	b.SignIn.Person = ""
	ctx, cancel := context.WithTimeoutCause(context.Background(), time.Second/5, context.Canceled)
	defer cancel()
	stopping, stop := context.WithCancel(ctx)
	time.AfterFunc(time.Second/10, stop)
	if got := b.runIn(stopping, "login"); got.code != exitInterrupted {
		t.Errorf("%+v", got)
	}
	b.expectNothingLeft()
}

func TestAddressesOfASignInElsewhereAreRefused(t *testing.T) {
	received := 0
	thief := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { received++ }))
	defer thief.Close()
	for _, name := range []string{"token_endpoint", "authorization_endpoint", "revocation_endpoint", "device_authorization_endpoint", "issuer"} {
		b := newBench(t)
		b.SignIn.Metadata[name] = thief.URL + "/x"
		got := b.run("login")
		if got.code != exitOther || received != 0 {
			t.Errorf("%s: %+v, %d received", name, got, received)
		}
		b.expectNothingLeft()
	}
}

// The address the browser comes back to accepts only the answer it waits for.
func TestAForgedReturnDoesNotEndTheWait(t *testing.T) {
	b := newBench(t)
	b.world.Browser.Open = func(address string) error {
		back := regexp.MustCompile(`redirect_uri=([^&]+)`).FindStringSubmatch(address)[1]
		back = strings.NewReplacer("%3A", ":", "%2F", "/").Replace(back)
		for _, forged := range []string{"?code=stolen", "?code=stolen&state=guess&iss=" + b.URL, "?error=access_denied"} {
			answer, err := http.Get(back + forged)
			if err != nil || answer.StatusCode != http.StatusBadRequest {
				t.Errorf("%s: %v %v", forged, answer, err)
			}
		}
		return visit(address)
	}
	b.expect(exitDone, []string{"connected"}, "login")
}

func TestAnAddressWithoutSignInSaysSo(t *testing.T) {
	b := newBench(t)
	b.SignIn.IsClosed = true
	b.expect(exitOther, []string{"does not offer the sign-in yet", "KOMENCE_TOKEN"}, "login")
}

type broken struct{ memory }

func (broken) Set(string, []byte) error { return os.ErrPermission }

func TestWithoutAKeychainNothingIsStartedNorKept(t *testing.T) {
	b := newBench(t)
	b.world.Keychain = broken{memory{}}
	b.expect(exitOther, []string{"could not be kept", "KOMENCE_TOKEN", "--store file"}, "login")
	b.expectNothingLeft()
	got := b.expect(exitDone, []string{"credentials.json"}, "login", "--store", "file")
	about, err := os.Stat(filepath.Join(b.env["KOMENCE_CONFIG_DIR"], "credentials.json"))
	if err != nil || runtime.GOOS != "windows" && about.Mode().Perm() != 0o600 {
		t.Errorf("%v %v %+v", about, err, got)
	}
	b.expect(exitDone, []string{"Camille"}, "whoami")
	b.expect(exitDone, []string{"Signed out"}, "logout")
	if _, err := os.Stat(filepath.Join(b.env["KOMENCE_CONFIG_DIR"], "credentials.json")); err == nil {
		t.Error("the file is still there")
	}
}

func TestSigningInAgainEndsTheFormerAccess(t *testing.T) {
	b := newBench(t)
	b.run("login")
	b.run("login")
	b.run("login", "--store", "file")
	if b.SignIn.Open() != 1 || len(b.SignIn.Connections) != 3 || len(b.kept) != 0 {
		t.Errorf("%d open of %d, %d in the keychain", b.SignIn.Open(), len(b.SignIn.Connections), len(b.kept))
	}
	b.expect(exitDone, nil, "whoami")
}

func TestSigningOutEndsTheAccessAndRemovesIt(t *testing.T) {
	b := newBench(t)
	b.run("login")
	b.expect(exitDone, []string{"Signed out"}, "logout")
	if len(b.kept) != 0 || b.SignIn.Open() != 0 {
		t.Errorf("%d kept, %d open", len(b.kept), b.SignIn.Open())
	}
	b.expect(exitSignedOut, []string{"not signed in", "komence login"}, "whoami")
	b.expect(exitDone, []string{"was not signed in"}, "logout")
}

func TestSigningOutWithoutANetworkSaysWhatRemains(t *testing.T) {
	b := newBench(t)
	b.run("login")
	b.Close()
	b.expect(exitOther, []string{"removed from this computer", "page of your account"}, "logout")
	if len(b.kept) != 0 {
		t.Error("the access is still kept")
	}
}

// The place is what a move of the site keeps: one entry, whatever the host.
func TestTheAccessIsKeptUnderItsPlace(t *testing.T) {
	b := newBench(t)
	b.run("login")
	for place, secret := range b.kept {
		var access signin.Access
		if place != strings.TrimPrefix(b.URL, "http://") || json.Unmarshal(secret, &access) != nil {
			t.Errorf("kept under %s", place)
		}
	}
	b.env["KOMENCE_API_URL"] = "https://elsewhere.example/api/v2"
	b.expect(exitSignedOut, []string{"not signed in"}, "whoami")
}

var _ keychain.Store = memory{}
