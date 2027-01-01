// Package api calls the Komence public API v2. The types and the operations are
// generated from the pinned contract; this file and its neighbours carry them.
package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Credentials gives the access sent with each request.
type Credentials interface {
	// Access is the one to send now.
	Access(ctx context.Context) (string, error)
	// Renew gives another one after the API refused it. An error means there is none:
	// the person reads that error rather than the API's.
	Renew(ctx context.Context, refused string) (string, error)
}

// Client is one place of the API and one access to it.
type Client struct {
	// Base is the address of the API, `https://…/api/v2`.
	Base        *url.URL
	HTTP        *http.Client
	Credentials Credentials
	UserAgent   string
	// Notice tells the person why the command waits.
	Notice func(message string)
	// Sleep waits, or stops when the command is interrupted.
	Sleep func(ctx context.Context, wait time.Duration) error
}

// Answer is what an operation gives: the data read, and as sent, so that nothing new is lost.
type Answer[T any] struct {
	Data T
	Raw  json.RawMessage
}

// NewHTTP is a client that never follows a redirect: the access would go with it.
func NewHTTP(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// Sleep waits for real.
func Sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func path(pattern string, ids ...string) string {
	for _, id := range ids {
		pattern = strings.Replace(pattern, "%s", url.PathEscape(id), 1)
	}
	return pattern
}

func call[T any](ctx context.Context, c *Client, r request) (Answer[T], error) {
	raw, err := c.send(ctx, r)
	if err != nil {
		return Answer[T]{}, err
	}
	read := Answer[T]{Raw: raw}
	if err := json.Unmarshal(raw, &read.Data); err != nil {
		return read, &BrokenAnswerError{Status: http.StatusOK, isWrite: r.isWrite}
	}
	return read, nil
}
