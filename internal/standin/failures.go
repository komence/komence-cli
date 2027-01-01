package standin

import (
	"net/http"
	"time"
)

// Failure is a bad moment of the API, lived once by the next request it is for.
type Failure struct {
	// Operation it is for; any when empty.
	Operation string
	// Skip lets that many requests of the operation through first.
	Skip   int
	Status int
	Code   string
	// RetryAfter is sent as such when not empty.
	RetryAfter string
	// IsAfter does the work first: the answer alone goes wrong.
	IsAfter bool
	// IsLost cuts the connection in place of an answer.
	IsLost bool
	// Running cuts the connection while the work goes on, for that long: its key is held until then.
	Running time.Duration
	// IsLasting goes on until Recover.
	IsLasting bool
	// Page is sent in place of the contract's envelope, with Location when it is set.
	Page, Location string
}

// Fail prepares the bad moments, in order.
func (s *Server) Fail(failures ...Failure) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.failures = append(s.failures, failures...)
}

// Recover ends the bad moments that are left.
func (s *Server) Recover() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.failures = nil
}

func (s *Server) nextFailure(operation string) *Failure {
	for i := range s.failures {
		failure := &s.failures[i]
		if failure.Operation != "" && failure.Operation != operation {
			continue
		}
		if failure.Skip > 0 {
			failure.Skip--
			return nil
		}
		taken := *failure
		if taken.IsLasting {
			return &taken
		}
		s.failures = append(s.failures[:i], s.failures[i+1:]...)
		return &taken
	}
	return nil
}

func (s *Server) fail(w http.ResponseWriter, failure Failure) answer {
	if failure.IsLost {
		return answer{isLost: true}
	}
	if failure.RetryAfter != "" {
		w.Header().Set("Retry-After", failure.RetryAfter)
	}
	if failure.Page != "" || failure.Location != "" {
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("Location", failure.Location)
		return answer{status: failure.Status, body: []byte(failure.Page)}
	}
	return s.refuse(failure.Status, failure.Code, "This is a bad moment.")
}
