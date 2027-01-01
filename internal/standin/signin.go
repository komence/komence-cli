package standin

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const oauthPath = "/api/auth/oauth2/"

// Connection is an access that was given.
type Connection struct {
	Access, Refresh string
	isOver          bool
}

// SignIn stands for the sign-in of Komence. It is not in the contract: it answers
// as that sign-in does.
type SignIn struct {
	site string
	// mutex is the one of the server, which holds it during a request.
	mutex       *sync.Mutex
	PersonalKey string
	Connections []*Connection
	// Person answers the consent page: "allow", "refuse", or nothing.
	Person string
	// Digits is what the device page shows once allowed.
	Digits string
	// IsHurried asks the next device request to slow down.
	IsHurried bool
	// Life is how long an access lasts.
	Life time.Duration
	// Seconds and Interval are those of a device request.
	Seconds, Interval int
	// Renewals counts the refreshes that worked.
	Renewals int
	// Metadata replaces values of the description, to lie.
	Metadata map[string]string
	IsClosed bool
	codes    map[string]url.Values
	devices  map[string]string
	made     int
}

func newSignIn(site string) *SignIn {
	return &SignIn{
		site: site, PersonalKey: "kmc_personaltest", Person: "allow", Digits: "481502", Life: time.Hour,
		Seconds: 600, Interval: 1, Metadata: map[string]string{}, codes: map[string]url.Values{}, devices: map[string]string{},
	}
}

func (s *SignIn) next(prefix string) string {
	s.made++
	return prefix + strconv.Itoa(s.made) + "_secret"
}

// holder names who an access belongs to, the same through its renewals; "" for nobody. The keys of
// the writes are theirs alone: a new connection starts without any.
func (s *SignIn) holder(header string) string {
	token := strings.TrimPrefix(header, "Bearer ")
	for i, connection := range s.Connections {
		if connection.Access == token && !connection.isOver {
			return "connection " + strconv.Itoa(i)
		}
	}
	if token == s.PersonalKey {
		return token
	}
	return ""
}

func (s *SignIn) serve(w http.ResponseWriter, r *http.Request) {
	routes := map[string]http.HandlerFunc{
		"/.well-known/oauth-protected-resource" + BasePath: s.describeAPI,
		"/.well-known/oauth-authorization-server":          s.describe,
		oauthPath + "authorize":                            s.authorize,
		oauthPath + "token":                                s.token,
		oauthPath + "revoke":                               s.revoke,
		oauthPath + "device_authorization":                 s.device,
	}
	route, ok := routes[r.URL.Path]
	if !ok || s.IsClosed {
		http.NotFound(w, r)
		return
	}
	r.ParseForm()
	route(w, r)
}

func reply(w http.ResponseWriter, status int, content any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(content)
}

func refuse(w http.ResponseWriter, code string) {
	reply(w, http.StatusBadRequest, Object{"error": code, "error_description": "Refused by the stand-in."})
}

func (s *SignIn) describeAPI(w http.ResponseWriter, _ *http.Request) {
	reply(w, 200, Object{"resource": s.site + BasePath, "authorization_servers": []string{s.site}})
}

func (s *SignIn) describe(w http.ResponseWriter, _ *http.Request) {
	about := map[string]string{"issuer": s.site, "authorization_endpoint": s.site + oauthPath + "authorize"}
	for name, path := range map[string]string{"token": "token", "revocation": "revoke", "device_authorization": "device_authorization"} {
		about[name+"_endpoint"] = s.site + oauthPath + path
	}
	for name, value := range s.Metadata {
		about[name] = value
	}
	reply(w, 200, about)
}

// authorize is the consent page with somebody in front of it.
func (s *SignIn) authorize(w http.ResponseWriter, r *http.Request) {
	asked := r.URL.Query()
	back, err := url.Parse(asked.Get("redirect_uri"))
	isGood := err == nil && back.Hostname() == "127.0.0.1" && back.Path == "/callback" && asked.Get("client_id") == "komence-cli" &&
		asked.Get("code_challenge_method") == "S256" && asked.Get("resource") == s.site+BasePath && asked.Get("state") != ""
	if !isGood {
		refuse(w, "invalid_request")
		return
	}
	if s.Person == "" {
		return
	}
	answer := url.Values{"state": {asked.Get("state")}, "iss": {s.site}}
	if s.Person == "refuse" {
		answer.Set("error", "access_denied")
	} else {
		code := s.next("code")
		s.codes[code] = asked
		answer.Set("code", code)
	}
	http.Redirect(w, r, back.String()+"?"+answer.Encode(), http.StatusFound)
}

func isProof(verifier, challenge string) bool {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:]) == challenge
}
