package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const idempotencyHeader = "Idempotency-Key"

// request is one operation, before it is sent and at each time it is sent again.
type request struct {
	method, path string
	options      options
	body         any
	isWrite      bool
}

// options are the values of the query, and the headers.
type options struct {
	query   url.Values
	headers map[string]string
}

func (o *options) add(name, value string) {
	if o.query == nil {
		o.query = url.Values{}
	}
	o.query.Add(name, value)
}

func (o *options) text(name, value string) {
	if value != "" {
		o.add(name, value)
	}
}

func (o *options) json(name string, value json.RawMessage) { o.text(name, string(value)) }

func (o *options) number(name string, value int) {
	if value != 0 {
		o.add(name, strconv.Itoa(value))
	}
}

func (o *options) repeated(name string, values []string) {
	for _, value := range values {
		o.add(name, value)
	}
}

func (o *options) joined(name string, values []string) { o.text(name, strings.Join(values, ",")) }

func (o *options) header(name, value string) {
	if value == "" {
		return
	}
	if o.headers == nil {
		o.headers = map[string]string{}
	}
	o.headers[name] = value
}

// NewKey names one write, so that sending it twice does it once.
func NewKey() string { return "cli-" + strings.ToLower(rand.Text()) }

// prepared is a request ready to be sent as many times as needed, always the same.
type prepared struct {
	request
	url  string
	body []byte
}

func (c *Client) prepare(r request) (prepared, error) {
	ready := prepared{request: r, url: strings.TrimRight(c.Base.String(), "/") + r.path}
	if len(r.options.query) > 0 {
		ready.url += "?" + r.options.query.Encode()
	}
	if r.isWrite && r.options.headers[idempotencyHeader] == "" {
		ready.options.header(idempotencyHeader, NewKey())
	}
	if r.body == nil {
		return ready, nil
	}
	var written bytes.Buffer
	encoder := json.NewEncoder(&written)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(r.body)
	ready.body = written.Bytes()
	return ready, err
}

func (c *Client) build(ctx context.Context, r prepared, access string) (*http.Request, error) {
	sent, err := http.NewRequestWithContext(ctx, r.method, r.url, bytes.NewReader(r.body))
	if err != nil {
		return nil, err
	}
	sent.Header.Set("Authorization", "Bearer "+access)
	sent.Header.Set("Accept", "application/json")
	sent.Header.Set("User-Agent", c.UserAgent)
	if r.body != nil {
		sent.Header.Set("Content-Type", "application/json")
	}
	for name, value := range r.options.headers {
		sent.Header.Set(name, value)
	}
	return sent, nil
}
