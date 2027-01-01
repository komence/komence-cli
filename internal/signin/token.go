package signin

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Access is what a sign-in gives, with what is needed to renew it and to end it.
type Access struct {
	Token   string    `json:"access"`
	Refresh string    `json:"refresh"`
	Expires time.Time `json:"expires"`
	Service Service   `json:"service"`
}

// Refusal is the error of the sign-in service (RFC 6749 § 5.2).
type Refusal struct {
	Status      int    `json:"-"`
	Code        string `json:"error"`
	Description string `json:"error_description"`
}

func (r *Refusal) Error() string {
	return "the sign-in service answered: " + strings.TrimSpace(r.Description+" ("+r.Code+")")
}

func isRefusal(err error, code string) bool {
	refused, ok := errors.AsType[*Refusal](err)
	return ok && refused.Code == code
}

// post sends a form and reads the answer. An error never repeats what was sent.
func post(ctx context.Context, client *http.Client, address string, form url.Values, into any) error {
	sent, err := http.NewRequestWithContext(ctx, http.MethodPost, address, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	sent.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	sent.Header.Set("Accept", "application/json")
	answer, err := client.Do(sent)
	if err != nil {
		return unreachable(err)
	}
	return readPost(answer, into)
}

func readPost(answer *http.Response, into any) error {
	defer answer.Body.Close()
	body, err := io.ReadAll(io.LimitReader(answer.Body, maxMessage))
	if err != nil {
		return unreachable(err)
	}
	if answer.StatusCode == http.StatusOK {
		return readAnswer(body, into)
	}
	refused := &Refusal{Status: answer.StatusCode}
	if json.Unmarshal(body, refused) != nil || refused.Code == "" {
		return unreachable(errors.New("it answered " + answer.Status))
	}
	return refused
}

func readAnswer(body []byte, into any) error {
	if into != nil && json.Unmarshal(body, into) != nil {
		return unreachable(errors.New("its answer cannot be read"))
	}
	return nil
}

// exchange trades a code, a refresh or a device code for an access.
func exchange(ctx context.Context, client *http.Client, service Service, form url.Values) (Access, error) {
	var given struct {
		Access  string `json:"access_token"`
		Refresh string `json:"refresh_token"`
		Seconds int    `json:"expires_in"`
	}
	form.Set("client_id", ClientID)
	form.Set("resource", service.Resource)
	if err := post(ctx, client, service.Token, form, &given); err != nil {
		return Access{}, err
	}
	if given.Access == "" || given.Refresh == "" || given.Seconds <= 0 {
		return Access{}, unreachable(errors.New("its answer holds no access"))
	}
	expires := time.Now().Add(time.Duration(given.Seconds) * time.Second)
	return Access{Token: given.Access, Refresh: given.Refresh, Expires: expires, Service: service}, nil
}

// Renew trades the refresh for a new access. It works once per refresh: the caller holds the lock.
func Renew(ctx context.Context, client *http.Client, old Access) (Access, error) {
	return exchange(ctx, client, old.Service, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {old.Refresh}})
}

// IsEnded tells whether the service says that a sign-in is over, for good.
func IsEnded(err error) bool { return isRefusal(err, "invalid_grant") }

// End revokes a sign-in: the access and its renewal stop working at once.
func End(ctx context.Context, client *http.Client, access Access) error {
	form := url.Values{"token": {access.Refresh}, "client_id": {ClientID}}
	return post(ctx, client, access.Service.Revoke, form, nil)
}
