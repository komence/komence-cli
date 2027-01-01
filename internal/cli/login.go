package cli

import (
	"bufio"
	"errors"
	"fmt"
	"strings"

	"github.com/komence/komence-cli/internal/session"
	"github.com/komence/komence-cli/internal/settings"
	"github.com/komence/komence-cli/internal/signin"
)

func (a *app) login([]string) error {
	if err := a.locate(); err != nil {
		return err
	}
	file, err := settings.Read(a.folder)
	if err != nil {
		return err
	}
	chosen, err := a.chosenStore(file.Store)
	if err != nil {
		return err
	}
	kept := a.keptIn(chosen)
	if err := a.tryStore(kept); err != nil {
		return err
	}
	return a.connect(kept, file, chosen)
}

// tryStore looks before the sign-in: nobody should allow an access that cannot be kept.
func (a *app) tryStore(kept session.Kept) error {
	if err := kept.Probe(a.ctx); err != nil {
		return fmt.Errorf("the access could not be kept on this computer, so nothing was started: %w. "+
			"Give a personal token in %s, or run `komence login --store file` to keep it in a file only you can read", err, tokenVariable)
	}
	return nil
}

func (a *app) connect(kept session.Kept, file settings.File, chosen string) error {
	access, err := a.signIn()
	if err != nil {
		return err
	}
	a.secrets = append(a.secrets, access.Token, access.Refresh)
	if err := a.keep(kept, access, file, chosen); err != nil {
		return err
	}
	return a.welcome(kept)
}

func (a *app) chosenStore(former string) (string, error) {
	switch a.flags.store {
	case "":
		return former, nil
	case "keychain":
		return "", nil
	case storeFile:
		return storeFile, nil
	}
	return "", usageError("--store is followed by keychain or file")
}

// keep stores the access, and leaves nothing behind in the store used before.
func (a *app) keep(kept session.Kept, access signin.Access, file settings.File, chosen string) error {
	if err := kept.Keep(a.ctx, access); err != nil {
		return err
	}
	if chosen == file.Store {
		return nil
	}
	former := a.keptIn(file.Store)
	file.Store = chosen
	if err := settings.Write(a.folder, file); err != nil {
		return err
	}
	switch err := former.End(a.ctx); {
	case err == nil, errors.Is(err, session.ErrNone):
	case errors.Is(err, session.ErrStillOpen):
		a.tell("Note, about your former sign-in only: " + err.Error())
	default:
		a.tell("Note: your former sign-in may still be in " + former.Store.Name() + ": " + clean(err.Error()))
	}
	return nil
}

func (a *app) signIn() (signin.Access, error) {
	service, err := signin.Discover(a.ctx, a.http, a.base)
	if err != nil {
		return signin.Access{}, err
	}
	if !a.flags.device && a.Browser.Open != nil {
		return signin.WithBrowser(a.ctx, a.http, service, a.Browser, a.show)
	}
	if !a.IsTerminal {
		return signin.Access{}, errNoTerminal
	}
	return signin.WithDevice(a.ctx, a.http, service, a.lines(), a.show)
}

// show writes what the sign-in says. Its arguments come from the service: none may drive the terminal.
func (a *app) show(format string, args ...any) {
	shown := make([]any, len(args))
	for i, arg := range args {
		shown[i] = clean(fmt.Sprint(arg))
	}
	fmt.Fprintf(a.Err, format, shown...)
}

// lines gives what the person types, line by line. The reader ends with the program.
func (a *app) lines() <-chan string {
	typed := make(chan string)
	go func() {
		defer close(typed)
		for input := bufio.NewScanner(a.In); input.Scan(); {
			typed <- strings.TrimSpace(input.Text())
		}
	}()
	return typed
}

func (a *app) welcome(kept session.Kept) error {
	a.tell("\nThe komence CLI is connected. Its access is kept in " + kept.Store.Name() + ".")
	if a.Getenv(tokenVariable) != "" {
		a.tell("Note: " + tokenVariable + " is set: the commands use that token, not this sign-in.")
	}
	return a.whoami(nil)
}
