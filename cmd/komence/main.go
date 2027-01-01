// Command komence works on the data of Komence from a terminal, a script or a CI job.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/komence/komence-cli/internal/api"
	"github.com/komence/komence-cli/internal/cli"
	"github.com/komence/komence-cli/internal/keychain"
	"github.com/komence/komence-cli/internal/signin"
	"github.com/komence/komence-cli/internal/terminal"
)

// requestTimeout leaves time for a slow network.
const requestTimeout = 100 * time.Second

func browser() signin.Browser {
	if !terminal.HasBrowser(os.Getenv) {
		return signin.Browser{}
	}
	return signin.Browser{Open: terminal.OpenBrowser, Patience: signin.Patience}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Run(ctx, cli.World{
		Args: os.Args[1:], In: os.Stdin, Out: os.Stdout, Err: os.Stderr, Getenv: os.Getenv,
		IsTerminal: terminal.Is(os.Stdin), Keychain: keychain.System(),
		Browser: browser(), Sleep: api.Sleep, RequestTimeout: requestTimeout,
	})
	stop()
	os.Exit(code)
}
