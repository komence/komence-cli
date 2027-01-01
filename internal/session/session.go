// Package session gives each command its access: the token of a CI job, or the sign-in kept
// on this computer, renewed when needed by one command at a time.
package session

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/komence/komence-cli/internal/keychain"
	"github.com/komence/komence-cli/internal/signin"
)

const (
	// margin renews an access that would end while the command runs its request.
	margin = 60 * time.Second
	// renewalLimit is for the whole exchange, which Ctrl-C does not cut: a refresh is good once,
	// so an answer that nobody keeps would end the sign-in.
	renewalLimit = 40 * time.Second
	// revocationLimit is for ending an access, which Ctrl-C does not cut either: it would stay open.
	revocationLimit = 15 * time.Second
)

// SignedOutError means that the person must sign in, or give another token.
type SignedOutError struct{ Reason string }

func (e *SignedOutError) Error() string { return e.Reason }

var (
	// ErrNone means that nobody signed in here.
	ErrNone  = &SignedOutError{"you are not signed in: run `komence login`, or set KOMENCE_TOKEN"}
	errEnded = &SignedOutError{"your sign-in has ended (revoked, or not used for too long): run `komence login`"}
	errToken = &SignedOutError{"the token of KOMENCE_TOKEN was refused: it is wrong, expired or revoked"}
)

// Token is a personal token given by the environment. It is never renewed nor kept.
type Token string

// Access gives the token.
func (t Token) Access(context.Context) (string, error) { return string(t), nil }

// Renew has nothing to offer: the token is the person's to replace.
func (t Token) Renew(context.Context, string) (string, error) { return "", errToken }

// Kept is the sign-in of one place, on this computer.
type Kept struct {
	Folder, Place string
	Store         keychain.Store
	HTTP          *http.Client
}

func (k Kept) read() (signin.Access, error) {
	var access signin.Access
	secret, err := k.Store.Get(k.Place)
	if errors.Is(err, keychain.ErrNone) {
		return access, ErrNone
	}
	if err != nil {
		return access, &SignedOutError{"the sign-in of this computer cannot be read: " + err.Error()}
	}
	if json.Unmarshal(secret, &access) != nil || access.Token == "" {
		return access, ErrNone
	}
	return access, nil
}

func (k Kept) write(access signin.Access) error {
	secret, err := json.Marshal(access)
	if err != nil {
		return err
	}
	return k.Store.Set(k.Place, secret)
}

// Access gives the one kept, renewed if it is about to end.
func (k Kept) Access(ctx context.Context) (string, error) {
	access, err := k.read()
	if err != nil {
		return "", err
	}
	if time.Until(access.Expires) > margin {
		return access.Token, nil
	}
	return k.Renew(ctx, access.Token)
}

// Renew replaces an access that has ended. Two commands may ask at once: the second one waits,
// reads again, and takes what the first one kept.
func (k Kept) Renew(ctx context.Context, refused string) (string, error) {
	unlock, err := lock(ctx, k.Folder)
	if err != nil {
		return "", err
	}
	defer unlock()
	access, err := k.read()
	if err != nil {
		return "", err
	}
	if access.Token != refused {
		return access.Token, nil
	}
	return k.exchange(context.WithoutCancel(ctx), access)
}

func (k Kept) exchange(ctx context.Context, access signin.Access) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, renewalLimit)
	defer cancel()
	renewed, err := signin.Renew(ctx, k.HTTP, access)
	if signin.IsEnded(err) {
		return "", errors.Join(errEnded, k.Store.Delete(k.Place))
	}
	if err != nil {
		return "", err
	}
	if err := k.keepOrEnd(ctx, renewed); err != nil {
		return "", &SignedOutError{"your sign-in could not be kept once renewed, so it was ended: " + err.Error()}
	}
	return renewed.Token, nil
}

// revoke ends an access on the side of Komence, whatever becomes of the command.
func (k Kept) revoke(ctx context.Context, access signin.Access) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), revocationLimit)
	defer cancel()
	return signin.End(ctx, k.HTTP, access)
}

// Probe tries the store before a sign-in, while no other command changes what it holds.
func (k Kept) Probe(ctx context.Context) error {
	unlock, err := lock(ctx, k.Folder)
	if err != nil {
		return err
	}
	defer unlock()
	return keychain.Probe(k.Store)
}

// keepOrEnd keeps an access before it is used. One that cannot be kept is ended at once: it
// would stay open with nobody to close it.
func (k Kept) keepOrEnd(ctx context.Context, access signin.Access) error {
	err := k.write(access)
	if err == nil {
		return nil
	}
	return errors.Join(err, k.revoke(ctx, access))
}

// Keep replaces the sign-in of this place, and ends the one it replaces.
func (k Kept) Keep(ctx context.Context, access signin.Access) error {
	unlock, err := lock(ctx, k.Folder)
	if err != nil {
		return errors.Join(err, k.revoke(ctx, access))
	}
	defer unlock()
	former, none := k.read()
	if err := k.keepOrEnd(ctx, access); err != nil {
		return err
	}
	if none == nil {
		// The former one is already out of reach here; the account page still lists it if this fails.
		_ = k.revoke(ctx, former)
	}
	return nil
}

// ErrStillOpen means that the sign-in left this computer, and that Komence was not told.
var ErrStillOpen = errors.New("the sign-in was removed from this computer, but Komence could not be told: end it on the page of your account that lists the connected tools")

// End revokes the sign-in and removes it from this computer.
func (k Kept) End(ctx context.Context) error {
	unlock, err := lock(ctx, k.Folder)
	if err != nil {
		return err
	}
	defer unlock()
	access, err := k.read()
	if err != nil {
		return err
	}
	failure := k.revoke(ctx, access)
	if err := k.Store.Delete(k.Place); err != nil {
		return err
	}
	if failure != nil {
		return ErrStillOpen
	}
	return nil
}
