package signin

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"time"
)

const (
	// Patience is how long a person has: Komence drops the request after the same time.
	Patience  = 10 * time.Minute
	readLimit = 10 * time.Second
	// goodbye lets the browser receive the last page before the port closes.
	goodbye = 2 * time.Second
)

var (
	// ErrRefused means the person said no.
	ErrRefused = errors.New("the request was refused: nothing was connected, and nothing is kept on this computer")
	// ErrLate means the person did not finish.
	ErrLate = errors.New("the sign-in was not finished within 10 minutes: nothing was connected, and nothing is kept on this computer")
)

// Browser is the one of this computer.
type Browser struct {
	Open func(address string) error
	// Patience is how long to wait for its return.
	Patience time.Duration
}

// Teller shows the person what to do.
type Teller func(format string, args ...any)

// WithBrowser signs in through a browser of this computer (authorization code with PKCE).
func WithBrowser(ctx context.Context, client *http.Client, service Service, browser Browser, tell Teller) (Access, error) {
	state, verifier := rand.Text(), rand.Text()+rand.Text()
	waiting, err := listen(state, service.Issuer)
	if err != nil {
		return Access{}, err
	}
	defer waiting.close()
	address := authorizeAddress(service, waiting.address, state, verifier)
	tell("Your browser opens to connect the komence CLI. If it does not, open this address on this computer:\n\n  %s\n\n", address)
	if browser.Open(address) != nil {
		tell("No browser could be opened. On a computer without one, stop here and run `komence login --device`.\n")
	}
	code, err := waiting.wait(ctx, browser.Patience)
	if err != nil {
		return Access{}, err
	}
	return exchange(ctx, client, service, url.Values{
		"grant_type": {"authorization_code"}, "code": {code},
		"redirect_uri": {waiting.address}, "code_verifier": {verifier},
	})
}

func authorizeAddress(service Service, back, state, verifier string) string {
	challenge := sha256.Sum256([]byte(verifier))
	query := url.Values{
		"response_type": {"code"}, "client_id": {ClientID}, "redirect_uri": {back},
		"scope": {scope}, "state": {state}, "resource": {service.Resource},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(challenge[:])},
		"code_challenge_method": {"S256"},
	}
	return service.Authorize + "?" + query.Encode()
}

func (l *loopback) wait(ctx context.Context, patience time.Duration) (string, error) {
	late := time.NewTimer(patience)
	defer late.Stop()
	select {
	case got := <-l.answers:
		return got.code, got.err
	case <-late.C:
		return "", ErrLate
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (l *loopback) close() {
	ctx, cancel := context.WithTimeout(context.Background(), goodbye)
	defer cancel()
	if l.server.Shutdown(ctx) != nil {
		l.server.Close()
	}
}
