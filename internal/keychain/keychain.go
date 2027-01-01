// Package keychain keeps an access in the keychain of the system, or in a file the person asked for.
package keychain

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// ErrNone means that nothing is kept for a place.
var ErrNone = errors.New("nothing is kept")

// Store keeps one secret per place.
type Store interface {
	Get(place string) ([]byte, error)
	Set(place string, secret []byte) error
	Delete(place string) error
	// Name is how the person is told where the access is.
	Name() string
}

const (
	service = "komence-cli"
	// patience is long: the system may be asking the person to unlock the keychain.
	patience = 2 * time.Minute
)

// Probe writes, reads and deletes a value, to know before a sign-in that the access can be kept.
func Probe(store Store) error {
	const place = "komence-cli-test"
	tried := []byte(rand.Text())
	if err := store.Set(place, tried); err != nil {
		return err
	}
	read, err := store.Get(place)
	if err = errors.Join(err, store.Delete(place)); err != nil {
		return err
	}
	if !bytes.Equal(read, tried) {
		return errors.New(store.Name() + " did not give back what was written")
	}
	return nil
}

// result is how a program of the system ended.
type result struct {
	out, problem string
	code         int
}

// runner starts a program of the system. A secret goes through its input, never its arguments,
// which every user of the computer can read.
type runner func(input, name string, args ...string) (result, error)

func run(input, name string, args ...string) (result, error) {
	ctx, cancel := context.WithTimeout(context.Background(), patience)
	defer cancel()
	command := exec.CommandContext(ctx, name, args...)
	command.SysProcAttr = apart()
	var out, problem bytes.Buffer
	command.Stdin, command.Stdout, command.Stderr = strings.NewReader(input), &out, &problem
	err := command.Run()
	ended := result{out: strings.TrimSpace(out.String()), problem: strings.TrimSpace(problem.String())}
	if exit, ok := errors.AsType[*exec.ExitError](err); ok && ctx.Err() == nil {
		ended.code = exit.ExitCode()
		return ended, nil
	}
	return ended, err
}

func encode(secret []byte) string { return base64.StdEncoding.EncodeToString(secret) }

func decode(kept, name string) ([]byte, error) {
	secret, err := base64.StdEncoding.DecodeString(kept)
	if err != nil {
		return nil, fmt.Errorf("%s holds something this program did not write", name)
	}
	return secret, nil
}
