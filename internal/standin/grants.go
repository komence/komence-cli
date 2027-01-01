package standin

import (
	"net/http"
	"net/url"
)

func (s *SignIn) token(w http.ResponseWriter, r *http.Request) {
	if r.PostForm.Get("client_id") != "komence-cli" {
		refuse(w, "invalid_client")
		return
	}
	switch r.PostForm.Get("grant_type") {
	case "authorization_code":
		s.fromCode(w, r.PostForm)
	case "refresh_token":
		s.fromRefresh(w, r.PostForm)
	default:
		s.fromDevice(w, r.PostForm)
	}
}

func (s *SignIn) give(w http.ResponseWriter, connection *Connection) {
	connection.Access, connection.Refresh = s.next("kma_"), s.next("kmr_")
	reply(w, 200, Object{
		"access_token": connection.Access, "refresh_token": connection.Refresh,
		"token_type": "Bearer", "expires_in": int(s.Life.Seconds()), "scope": "read write",
	})
}

func (s *SignIn) connect(w http.ResponseWriter) {
	connection := &Connection{}
	s.Connections = append(s.Connections, connection)
	s.give(w, connection)
}

func (s *SignIn) fromCode(w http.ResponseWriter, form url.Values) {
	asked, ok := s.codes[form.Get("code")]
	delete(s.codes, form.Get("code"))
	if !ok || asked.Get("redirect_uri") != form.Get("redirect_uri") || !isProof(form.Get("code_verifier"), asked.Get("code_challenge")) {
		refuse(w, "invalid_grant")
		return
	}
	s.connect(w)
}

// fromRefresh ends the connection when a refresh comes back, as Komence does.
func (s *SignIn) fromRefresh(w http.ResponseWriter, form url.Values) {
	for _, connection := range s.Connections {
		if connection.Refresh == form.Get("refresh_token") && !connection.isOver {
			s.Renewals++
			s.give(w, connection)
			return
		}
	}
	for _, connection := range s.Connections {
		connection.isOver = true
	}
	refuse(w, "invalid_grant")
}

func (s *SignIn) device(w http.ResponseWriter, _ *http.Request) {
	code := s.next("device")
	s.devices[code] = ""
	reply(w, 200, Object{
		"device_code": code, "user_code": "BCDF-GHJK", "verification_uri": s.site + "/connect/device",
		"expires_in": s.Seconds, "interval": s.Interval,
	})
}

func (s *SignIn) fromDevice(w http.ResponseWriter, form url.Values) {
	_, ok := s.devices[form.Get("device_code")]
	typed := form.Get("confirmation_code")
	switch {
	case !ok:
		refuse(w, "invalid_grant")
	case s.IsHurried:
		s.IsHurried = false
		refuse(w, "slow_down")
	case s.Person == "refuse":
		refuse(w, "access_denied")
	case s.Person != "allow" || typed == "":
		refuse(w, "authorization_pending")
	case typed != s.Digits:
		refuse(w, "invalid_confirmation")
	default:
		delete(s.devices, form.Get("device_code"))
		s.connect(w)
	}
}

func (s *SignIn) revoke(w http.ResponseWriter, r *http.Request) {
	s.end(r.PostForm.Get("token"))
	w.WriteHeader(http.StatusOK)
}

// End closes the connection of a refresh, or all of them when it is empty: the account page.
func (s *SignIn) End(refresh string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.end(refresh)
}

func (s *SignIn) end(refresh string) {
	for _, connection := range s.Connections {
		if refresh == "" || connection.Refresh == refresh {
			connection.isOver = true
		}
	}
}

// Open counts the connections that still work.
func (s *SignIn) Open() int {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	open := 0
	for _, connection := range s.Connections {
		if !connection.isOver {
			open++
		}
	}
	return open
}
