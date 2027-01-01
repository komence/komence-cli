// Package standin is a small Komence for the tests. Its routes, what it accepts and what it
// answers are those of the pinned contract: a request or an answer that does not follow it
// fails the test. Nothing here goes into the program.
package standin

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/komence/komence-cli/contract"
	"github.com/komence/komence-cli/internal/openapi"
)

// BasePath is where the API is, as on the real site.
const BasePath = "/api/v2"

// Asked is one request the API received.
type Asked struct {
	Operation string
	Key       string
	Query     url.Values
	Body      map[string]any
	path      map[string]string
	// holder is who asks.
	holder string
}

// Server is the stand-in: the API, and the sign-in in front of it.
type Server struct {
	*httptest.Server
	t        testing.TB
	contract *openapi.Contract
	mutex    sync.Mutex
	asked    []Asked
	failures []Failure
	count    int
	done     map[string]kept
	running  map[string]running
	// clock is the time the CLI has waited.
	clock  time.Duration
	Data   *Data
	SignIn *SignIn
}

// New starts a stand-in that stops with the test.
func New(t testing.TB) *Server {
	read, err := openapi.Load(contract.Document)
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{t: t, contract: read, done: map[string]kept{}, running: map[string]running{}, Data: newData()}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	s.SignIn = newSignIn(s.URL)
	s.SignIn.mutex = &s.mutex
	t.Cleanup(s.Close)
	return s
}

// Address is the API address to give to the CLI.
func (s *Server) Address() string { return s.URL + BasePath }

// Hold runs a change, or a reading, between two requests: other processes may be asking.
func (s *Server) Hold(do func()) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	do()
}

// Asked lists what the API received, refused requests included.
func (s *Server) Asked() []Asked {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return append([]Asked(nil), s.asked...)
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if !strings.HasPrefix(r.URL.Path, BasePath) {
		s.SignIn.serve(w, r)
		return
	}
	s.count++
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-Id", s.requestID())
	given := s.handle(w, r)
	if given.isLost {
		panic(http.ErrAbortHandler)
	}
	w.WriteHeader(given.status)
	w.Write(given.body)
}

func (s *Server) requestID() string { return "req_" + strconv.Itoa(s.count) }

func (s *Server) handle(w http.ResponseWriter, r *http.Request) answer {
	op, path, ok := s.find(r.Method, strings.TrimPrefix(r.URL.EscapedPath(), BasePath))
	if !ok {
		return s.refuse(404, "NOT_FOUND", "No such address.")
	}
	asked := Asked{Operation: op.ID, Key: r.Header.Get("Idempotency-Key"), Query: r.URL.Query(), path: path}
	raw, _ := io.ReadAll(r.Body)
	problem := decode(raw, &asked.Body)
	s.asked = append(s.asked, asked)
	if asked.holder = s.SignIn.holder(r.Header.Get("Authorization")); asked.holder == "" {
		return s.refuse(401, "AUTHENTICATION_REQUIRED", "Missing, invalid, expired or revoked token.")
	}
	if problem == nil {
		problem = s.checkRequest(op, asked, raw)
	}
	if problem != nil {
		return s.refuse(400, "VALIDATION_ERROR", problem.Error())
	}
	return s.answerOnce(w, op, asked)
}

func decode(raw []byte, into any) error {
	if len(raw) == 0 {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	return decoder.Decode(into)
}

// find matches a path with those of the contract.
func (s *Server) find(method, path string) (openapi.Operation, map[string]string, bool) {
	parts := strings.Split(path, "/")
	for _, op := range s.contract.Operations {
		if values, ok := match(strings.Split(op.Path, "/"), parts); ok && op.Method == method {
			return op, values, true
		}
	}
	return openapi.Operation{}, nil, false
}

func match(pattern, parts []string) (map[string]string, bool) {
	values := map[string]string{}
	if len(pattern) != len(parts) {
		return nil, false
	}
	for i, part := range pattern {
		if name, isValue := strings.CutPrefix(part, "{"); isValue {
			values[strings.TrimSuffix(name, "}")], _ = url.PathUnescape(parts[i])
		} else if part != parts[i] {
			return nil, false
		}
	}
	return values, true
}
