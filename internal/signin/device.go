package signin

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"
)

var errClosed = errors.New("the digits cannot be typed any more: nothing was connected")

const (
	deviceGrant = "urn:ietf:params:oauth:grant-type:device_code"
	// usualPause is RFC 8628's, when the service gives none. slowDown is what it asks to add.
	usualPause = 5 * time.Second
	slowDown   = 5 * time.Second
)

// deviceRequest is what Komence gives to finish on another device (RFC 8628 § 3.2).
type deviceRequest struct {
	Code     string `json:"device_code"`
	UserCode string `json:"user_code"`
	Page     string `json:"verification_uri"`
	Seconds  int    `json:"expires_in"`
	Interval int    `json:"interval"`
}

// waitingDevice is a request the person is answering somewhere else.
type waitingDevice struct {
	client  *http.Client
	service Service
	code    string
	pause   time.Duration
	tell    Teller
}

// WithDevice signs in from any device. Accepting on the page is not enough: Komence then shows
// digits that the person types here, so that nobody can be led to accept a stranger's request.
// typed gives the lines the person writes in the terminal.
func WithDevice(ctx context.Context, client *http.Client, service Service, typed <-chan string, tell Teller) (Access, error) {
	var given deviceRequest
	form := url.Values{"client_id": {ClientID}, "scope": {scope}, "resource": {service.Resource}}
	if err := post(ctx, client, service.Device, form, &given); err != nil {
		return Access{}, err
	}
	if err := service.isOwnPage(given.Page); err != nil {
		return Access{}, err
	}
	tell("On any device, open this page and type the code:\n\n  %s\n  Code: %s\n\n", given.Page, given.UserCode)
	tell("Once you have allowed it, the page shows 6 digits. Type them here.\nDigits: ")
	limit, cancel := context.WithTimeoutCause(ctx, time.Duration(given.Seconds)*time.Second, ErrLate)
	defer cancel()
	pause := time.Duration(given.Interval) * time.Second
	if pause <= 0 {
		pause = usualPause
	}
	w := waitingDevice{client, service, given.Code, pause, tell}
	return w.follow(limit, typed)
}

// follow asks from time to time, to know of a refusal, and at once when digits are typed.
func (w *waitingDevice) follow(ctx context.Context, typed <-chan string) (Access, error) {
	for {
		digits, isOpen := "", true
		select {
		case <-ctx.Done():
			return Access{}, context.Cause(ctx)
		case <-time.After(w.pause):
		case digits, isOpen = <-typed:
		}
		if !isOpen {
			return Access{}, errClosed
		}
		access, err := w.ask(ctx, digits)
		if ctx.Err() != nil && err != nil {
			return Access{}, context.Cause(ctx)
		}
		if err = w.after(err, digits); err != nil || access.Token != "" {
			return access, err
		}
	}
}

func (w *waitingDevice) ask(ctx context.Context, digits string) (Access, error) {
	form := url.Values{"grant_type": {deviceGrant}, "device_code": {w.code}}
	if digits != "" {
		form.Set("confirmation_code", digits)
	}
	return exchange(ctx, w.client, w.service, form)
}

// isPassing is a service that did not answer this time: the request is still there.
func isPassing(err error) bool {
	refused, isRefused := errors.AsType[*Refusal](err)
	_, isUnreachable := errors.AsType[*UnreachableError](err)
	return isUnreachable || isRefused && refused.Status == http.StatusTooManyRequests
}

// after turns « not yet » into nil, and an end into words.
func (w *waitingDevice) after(err error, digits string) error {
	switch {
	case isRefusal(err, "authorization_pending"):
		if digits != "" {
			w.tell("Not allowed on the page yet. Allow it there first, then type the digits it shows.\nDigits: ")
		}
	case isRefusal(err, "slow_down"), isPassing(err):
		w.pause += slowDown
		if digits != "" {
			w.tell("Komence did not take the digits this time. Allow the request on the page, then type them again.\nDigits: ")
		}
	case isRefusal(err, "invalid_confirmation"):
		w.tell("These are not the digits the page shows. Try again.\nDigits: ")
	case isRefusal(err, "access_denied"):
		return ErrRefused
	case isRefusal(err, "expired_token"):
		return ErrLate
	default:
		return err
	}
	return nil
}
