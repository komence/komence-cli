package signin

import (
	"crypto/subtle"
	"fmt"
	"net"
	"net/http"
	"net/url"
)

// returned is what the browser brings back.
type returned struct {
	code string
	err  error
}

// loopback waits for the browser on this computer only (RFC 8252 § 7.3).
type loopback struct {
	address string
	state   string
	issuer  string
	answers chan returned
	server  *http.Server
}

const returnPath = "/callback"

func listen(state, issuer string) (*loopback, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("no port could be opened on this computer (try `komence login --device`): %w", err)
	}
	host := listener.Addr().String()
	l := &loopback{address: "http://" + host + returnPath, state: state, issuer: issuer, answers: make(chan returned, 1)}
	l.server = &http.Server{Handler: http.HandlerFunc(l.receive), ReadHeaderTimeout: readLimit}
	go l.server.Serve(listener)
	return l, nil
}

func (l *loopback) isOurs(asked *http.Request, query url.Values) bool {
	isSameState := subtle.ConstantTimeCompare([]byte(query.Get("state")), []byte(l.state)) == 1
	return asked.Method == http.MethodGet && asked.URL.Path == returnPath &&
		"http://"+asked.Host+returnPath == l.address && isSameState && query.Get("iss") == l.issuer
}

// receive takes one good answer. Any other request, from a page or a program that guesses,
// is refused and the wait goes on.
func (l *loopback) receive(answer http.ResponseWriter, asked *http.Request) {
	query := asked.URL.Query()
	if !l.isOurs(asked, query) {
		http.Error(answer, "This is not the sign-in this computer is waiting for.", http.StatusBadRequest)
		return
	}
	got := returned{code: query.Get("code"), err: returnedError(query)}
	select {
	case l.answers <- got:
	default:
	}
	writePage(answer, got.err)
}

func returnedError(query url.Values) error {
	switch {
	case query.Get("error") == "access_denied":
		return ErrRefused
	case query.Get("error") != "" || query.Get("code") == "":
		return &Refusal{Status: http.StatusBadRequest, Code: query.Get("error"), Description: "The sign-in did not finish."}
	}
	return nil
}

func writePage(answer http.ResponseWriter, err error) {
	title, text := "The komence CLI is connected", "You can close this page and go back to your terminal."
	if err != nil {
		title = "The komence CLI is not connected"
	}
	head := answer.Header()
	head.Set("Content-Type", "text/html; charset=utf-8")
	head.Set("Cache-Control", "no-store")
	head.Set("Referrer-Policy", "no-referrer")
	head.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	head.Set("Connection", "close")
	fmt.Fprintf(answer, page, title, title, text)
}

const page = `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>%s</title><style>body{font:16px/1.5 system-ui,sans-serif;max-width:32rem;margin:20vh auto;padding:0 1.5rem}</style>
<h1>%s</h1><p>%s</p></html>
`
