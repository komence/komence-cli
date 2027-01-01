// Package cli is what a person types: the commands, what they print, and how they end.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/komence/komence-cli/internal/api"
	"github.com/komence/komence-cli/internal/keychain"
	"github.com/komence/komence-cli/internal/signin"
)

// Version is written by the release.
var Version = "dev"

// World is all that a command touches outside itself. The tests bring their own.
type World struct {
	Args       []string
	In         io.Reader
	Out, Err   io.Writer
	Getenv     func(string) string
	IsTerminal bool
	Keychain   keychain.Store
	// Browser opens nothing on a computer that has none.
	Browser        signin.Browser
	Sleep          func(context.Context, time.Duration) error
	RequestTimeout time.Duration
}

// app is one command being run.
type app struct {
	World
	ctx    context.Context
	folder string
	base   *url.URL
	http   *http.Client
	// secrets are never printed, wherever they come back from.
	secrets []string
	flags   flags
	// isKeyGiven is set when the person chose the key: an earlier command may have used it.
	isKeyGiven bool
}

// Run runs one command and gives its exit code.
func Run(ctx context.Context, world World) int {
	a := &app{World: world, ctx: ctx, http: api.NewHTTP(world.RequestTimeout)}
	err := a.run()
	if err == nil {
		return exitDone
	}
	if ctx.Err() != nil && errors.Is(err, context.Canceled) {
		a.tell("Interrupted.")
		a.afterFailure(err)
		return exitInterrupted
	}
	a.explain(err)
	return codeOf(err)
}

func (a *app) run() error {
	if err := a.refuseSecrets(); err != nil {
		return err
	}
	found, rest, err := find(a.Args)
	if err != nil {
		return err
	}
	if a.isHelp(found, rest) {
		return a.help(found)
	}
	positionals, err := a.parse(found, rest)
	if err != nil {
		return err
	}
	return found.run(a, positionals)
}

// client is the API with the access of this person, or of this CI job.
func (a *app) client() (*api.Client, error) {
	if err := a.locate(); err != nil {
		return nil, err
	}
	credentials, err := a.credentials()
	if err != nil {
		return nil, err
	}
	return &api.Client{
		Base: a.base, HTTP: a.http, Credentials: credentials, UserAgent: "komence-cli/" + Version,
		Notice: func(message string) { a.tell(clean(message)) }, Sleep: a.Sleep,
	}, nil
}

// tell speaks to the person, beside the output that a script reads.
func (a *app) tell(message string) { fmt.Fprintln(a.Err, a.hide(message)) }
