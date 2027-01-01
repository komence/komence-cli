package standin

import (
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/komence/komence-cli/internal/openapi"
)

// kept is what the API stores under a key: the answer, and the request it was for.
type kept struct {
	answer
	request string
}

// running is a request whose work goes on after its connection was cut.
type running struct {
	until time.Duration
	end   func()
}

// Pass lets time go by: the work that was running ends, and its key is free again.
func (s *Server) Pass(wait time.Duration) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.clock += wait
	for key, work := range s.running {
		if work.until <= s.clock {
			delete(s.running, key)
			work.end()
		}
	}
}

// answerOnce gives the same answer to the same key, as the API does, and lives the failures.
func (s *Server) answerOnce(w http.ResponseWriter, op openapi.Operation, asked Asked) answer {
	key, request := "", fmt.Sprint(op.ID, asked.path, asked.Query, asked.Body)
	if asked.Key != "" {
		key = asked.holder + " " + asked.Key
	}
	stored, isKnown := s.done[key]
	if _, isHeld := s.running[key]; isHeld || isKnown && stored.request != request {
		return s.refuse(409, "CONFLICT", "This key is in use, or was used for another request.")
	}
	work := func() answer {
		if isKnown {
			return stored.answer
		}
		return s.store(key, request, s.do(op, asked))
	}
	failure := s.nextFailure(op.ID)
	if failure == nil {
		return work()
	}
	return s.goWrong(w, *failure, key, request, work)
}

func (s *Server) goWrong(w http.ResponseWriter, failure Failure, key, request string, work func() answer) answer {
	if failure.Running > 0 {
		s.running[key] = running{s.clock + failure.Running, func() { work() }}
		return answer{isLost: true}
	}
	if failure.IsAfter {
		work()
		return s.fail(w, failure)
	}
	return s.store(key, request, s.fail(w, failure))
}

// store keeps the final answers, refusals included. A key with a refusal gives it again.
func (s *Server) store(key, request string, given answer) answer {
	isFinal := !given.isLost && given.status < 500 && !slices.Contains([]int{401, 409, 429}, given.status)
	if key != "" && isFinal {
		s.done[key] = kept{given, request}
	}
	return given
}

func (s *Server) do(op openapi.Operation, asked Asked) answer {
	status, content := s.Data.answer(op, asked)
	if refusal, isRefusal := content.(refusal); isRefusal {
		return s.refuse(status, refusal.code, refusal.message)
	}
	return s.follow(op, status, content)
}
