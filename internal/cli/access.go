package cli

import (
	"errors"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/komence/komence-cli/internal/api"
	"github.com/komence/komence-cli/internal/keychain"
	"github.com/komence/komence-cli/internal/session"
	"github.com/komence/komence-cli/internal/settings"
)

const (
	tokenVariable   = "KOMENCE_TOKEN"
	addressVariable = "KOMENCE_API_URL"
	storeFile       = "file"
)

// aSecret is the shape of every access Komence gives: personal tokens and connected tools.
var aSecret = regexp.MustCompile(`km[acr]_[A-Za-z0-9_-]{8,}`)

// refuseSecrets stops before anything else when an access is on the command line: other users of
// the computer read it there, and the terminal keeps it. It is not repeated.
func (a *app) refuseSecrets() error {
	for _, argument := range a.Args {
		token := a.Getenv(tokenVariable)
		if aSecret.MatchString(argument) || token != "" && strings.Contains(argument, token) {
			return usageError("a token must never be typed in a command: others can read it there. Revoke this one, and give the new one in " + tokenVariable)
		}
	}
	return nil
}

// hide removes the accesses from a text, wherever it comes from.
func (a *app) hide(text string) string {
	for _, secret := range append(a.secrets, a.Getenv(tokenVariable)) {
		if secret != "" {
			text = strings.ReplaceAll(text, secret, "[hidden]")
		}
	}
	return aSecret.ReplaceAllString(text, "[hidden]")
}

// locate finds the folder of the settings and the address of the API: the environment, then the
// settings, then production.
func (a *app) locate() error {
	var err error
	if a.folder, err = settings.Folder(a.Getenv); err != nil {
		return err
	}
	file, err := settings.Read(a.folder)
	if err != nil {
		return err
	}
	written := a.Getenv(addressVariable)
	if written == "" {
		written = file.APIURL
	}
	if written == "" {
		written = settings.DefaultAddress
	}
	if a.base, err = settings.ParseAddress(written); err != nil {
		return usageError("%v", err)
	}
	return nil
}

func (a *app) credentials() (api.Credentials, error) {
	if token := strings.TrimSpace(a.Getenv(tokenVariable)); token != "" {
		return session.Token(token), nil
	}
	return a.kept()
}

// kept is the sign-in of this computer for the address in use.
func (a *app) kept() (session.Kept, error) {
	file, err := settings.Read(a.folder)
	if err != nil {
		return session.Kept{}, err
	}
	return a.keptIn(file.Store), nil
}

func (a *app) keptIn(store string) session.Kept {
	kept := session.Kept{Folder: a.folder, Place: settings.Place(a.base), Store: a.Keychain, HTTP: a.http}
	if store == storeFile {
		kept.Store = keychain.File(filepath.Join(a.folder, "credentials.json"))
	}
	return kept
}

var errNoTerminal = errors.New("this needs a terminal: in a script, give a personal token in " + tokenVariable)
