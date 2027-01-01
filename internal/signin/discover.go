// Package signin gets an access to Komence: with a browser on this computer, or with a
// code typed on another device. It keeps nothing itself.
package signin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/komence/komence-cli/internal/settings"
)

const (
	// ClientID is the name Komence knows this program by.
	ClientID = "komence-cli"
	// scope is the widest one: the person narrows it on the page.
	scope      = "read write"
	maxMessage = 1 << 20
)

// ErrNotOpen means that this address offers no sign-in.
var ErrNotOpen = errors.New("this address does not offer the sign-in yet: use a personal token in KOMENCE_TOKEN")

// Service is where the sign-in of an API address happens.
type Service struct {
	Resource  string `json:"resource"`
	Issuer    string `json:"issuer"`
	Authorize string `json:"authorization_endpoint"`
	Token     string `json:"token_endpoint"`
	Revoke    string `json:"revocation_endpoint"`
	Device    string `json:"device_authorization_endpoint"`
}

// Discover asks the API who gives access to it (RFC 9728), then asks that one how (RFC 8414).
func Discover(ctx context.Context, client *http.Client, base *url.URL) (Service, error) {
	var found Service
	issuer, resource, err := issuerOf(ctx, client, base)
	if err != nil {
		return found, err
	}
	if err := getJSON(ctx, client, issuer+"/.well-known/oauth-authorization-server", &found); err != nil {
		return found, err
	}
	if found.Issuer != issuer {
		return found, errors.New("the sign-in does not give the name it was announced with")
	}
	found.Resource = resource
	return found, isAtHome(base, found.Authorize, found.Token, found.Revoke, found.Device)
}

// isOwnPage refuses a page to open that is not on the Komence that gives the access.
func (s Service) isOwnPage(page string) error {
	home, err := url.Parse(s.Issuer)
	if err != nil {
		return err
	}
	return isAtHome(home, page)
}

func issuerOf(ctx context.Context, client *http.Client, base *url.URL) (issuer, resource string, err error) {
	var described struct {
		Resource string   `json:"resource"`
		Servers  []string `json:"authorization_servers"`
	}
	address := *base
	address.Path = "/.well-known/oauth-protected-resource" + base.Path
	if err := getJSON(ctx, client, address.String(), &described); err != nil {
		return "", "", err
	}
	if len(described.Servers) == 0 {
		return "", "", ErrNotOpen
	}
	issuer, resource = described.Servers[0], described.Resource
	return issuer, resource, isAtHome(base, issuer, resource)
}

// isAtHome refuses any address that is not the Komence of the API address: whatever a
// description says, an access or a code never goes elsewhere.
func isAtHome(base *url.URL, addresses ...string) error {
	for _, written := range addresses {
		address, err := url.Parse(written)
		if err != nil || !settings.IsSafe(address) || settings.Place(address) != settings.Place(base) {
			return fmt.Errorf("the sign-in of %s points to another place, which is refused", base.Host)
		}
	}
	return nil
}

func getJSON(ctx context.Context, client *http.Client, address string, into any) error {
	asked, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	asked.Header.Set("Accept", "application/json")
	answer, err := client.Do(asked)
	if err != nil {
		return unreachable(err)
	}
	defer answer.Body.Close()
	if answer.StatusCode != http.StatusOK {
		return ErrNotOpen
	}
	if json.NewDecoder(io.LimitReader(answer.Body, maxMessage)).Decode(into) != nil {
		return ErrNotOpen
	}
	return nil
}

// UnreachableError is a sign-in service that did not answer.
type UnreachableError struct{ Cause error }

func (e *UnreachableError) Error() string {
	return fmt.Sprintf("the sign-in service cannot be reached: %v", e.Cause)
}

func (e *UnreachableError) Unwrap() error { return e.Cause }

// unreachable drops the address from the error: it can hold a code.
func unreachable(err error) error {
	if failed, ok := errors.AsType[*url.Error](err); ok {
		err = failed.Err
	}
	return &UnreachableError{Cause: err}
}
