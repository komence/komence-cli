package keychain

import (
	"bytes"
	"errors"
	"fmt"
)

const (
	securityProgram = "/usr/bin/security"
	// securityNone is how it ends when the keychain has no such entry.
	securityNone = 44
)

// macOS is the login keychain, through the system's own program.
type macOS struct{ run runner }

// MacOS is the keychain of macOS.
func MacOS() Store { return macOS{run} }

func (macOS) Name() string { return "the macOS keychain" }

func (m macOS) Get(place string) ([]byte, error) {
	ended, err := m.run("", securityProgram, "find-generic-password", "-s", service, "-a", place, "-w")
	if err != nil {
		return nil, err
	}
	if ended.code == securityNone {
		return nil, ErrNone
	}
	if ended.code != 0 {
		return nil, errors.New("the macOS keychain answered: " + ended.problem)
	}
	return decode(ended.out, m.Name())
}

// Set writes the command itself on the input: `security` has no other way to receive a secret
// without showing it in the list of processes. Its own result says nothing in this mode, so the
// entry is read again.
func (m macOS) Set(place string, secret []byte) error {
	command := fmt.Sprintf("add-generic-password -U -s %q -a %q -l %q -w %q\n", service, place, "komence CLI", encode(secret))
	if _, err := m.run(command, securityProgram, "-i"); err != nil {
		return err
	}
	kept, err := m.Get(place)
	if err != nil && !errors.Is(err, ErrNone) {
		return err
	}
	if !bytes.Equal(kept, secret) {
		return errors.New("the macOS keychain refused to keep the access")
	}
	return nil
}

func (m macOS) Delete(place string) error {
	ended, err := m.run("", securityProgram, "delete-generic-password", "-s", service, "-a", place)
	if err == nil && ended.code != 0 && ended.code != securityNone {
		return errors.New("the macOS keychain answered: " + ended.problem)
	}
	return err
}
