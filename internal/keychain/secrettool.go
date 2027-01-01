package keychain

import (
	"errors"
	"os/exec"
)

// secretTool is the keychain of a Linux desktop (GNOME Keyring, KWallet), through libsecret's own program.
type secretTool struct{ run runner }

// SecretTool is the keychain of Linux.
func SecretTool() Store { return secretTool{run} }

func (secretTool) Name() string { return "the system keyring" }

func (s secretTool) ask(input string, args ...string) (result, error) {
	ended, err := s.run(input, "secret-tool", args...)
	if errors.Is(err, exec.ErrNotFound) {
		return ended, errors.New("the program secret-tool is missing (package libsecret-tools)")
	}
	if err == nil && ended.code != 0 && ended.problem != "" {
		return ended, errors.New("the system keyring answered: " + ended.problem)
	}
	return ended, err
}

func (s secretTool) Get(place string) ([]byte, error) {
	ended, err := s.ask("", "lookup", "service", service, "account", place)
	if err != nil {
		return nil, err
	}
	if ended.out == "" {
		return nil, ErrNone
	}
	return decode(ended.out, s.Name())
}

func (s secretTool) Set(place string, secret []byte) error {
	ended, err := s.ask(encode(secret), "store", "--label=komence CLI ("+place+")", "service", service, "account", place)
	if err == nil && ended.code != 0 {
		return errors.New("the system keyring refused to keep the access")
	}
	return err
}

func (s secretTool) Delete(place string) error {
	// It ends with 1 and no message when there was nothing to remove.
	_, err := s.ask("", "clear", "service", service, "account", place)
	return err
}
