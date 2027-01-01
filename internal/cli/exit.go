package cli

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/komence/komence-cli/internal/api"
	"github.com/komence/komence-cli/internal/session"
	"github.com/komence/komence-cli/internal/signin"
)

// The exit codes are part of what scripts rely on: a number never changes its meaning.
const (
	exitDone        = 0
	exitOther       = 1
	exitUsage       = 2
	exitSignedOut   = 3
	exitRefused     = 4
	exitNotFound    = 5
	exitRateLimited = 6
	exitInvalid     = 7
	exitUnavailable = 8
	exitInterrupted = 130
)

const exitHelp = `Exit codes:
  0    done
  1    another error
  2    wrong usage of the command
  3    not signed in
  4    refused: your role, a read-only access, or the limits of the plan
  5    not found, or not visible to you
  6    too many requests
  7    the API refused the request: its content, or a key already used for a different one
  8    the API is unavailable or cannot be reached
  130  interrupted
`

// errKept is the person changing their mind: nothing was done, and a script must not read it as done.
var errKept = errors.New("nothing was deleted")

// wrongUsage is a command typed wrong: nothing was sent.
type wrongUsage struct{ reason string }

func (w wrongUsage) Error() string { return w.reason }

func usageError(format string, args ...any) error {
	return wrongUsage{fmt.Sprintf(format, args...)}
}

func is[E error](err error) bool {
	_, ok := errors.AsType[E](err)
	return ok
}

func codeOf(err error) int {
	refused, isRefusal := errors.AsType[*api.Refusal](err)
	switch {
	case is[wrongUsage](err):
		return exitUsage
	case is[*session.SignedOutError](err), errors.Is(err, signin.ErrLate):
		return exitSignedOut
	case errors.Is(err, signin.ErrRefused):
		return exitRefused
	case is[*signin.UnreachableError](err), is[*api.LostError](err), is[*api.BrokenAnswerError](err):
		return exitUnavailable
	case is[notFound](err):
		return exitNotFound
	case isRefusal:
		return codeOfRefusal(refused)
	}
	return exitOther
}

func codeOfRefusal(refused *api.Refusal) int {
	switch refused.Status {
	case http.StatusUnauthorized:
		return exitSignedOut
	case http.StatusForbidden:
		return exitRefused
	case http.StatusNotFound:
		return exitNotFound
	case http.StatusTooManyRequests:
		return exitRateLimited
	}
	if refused.Code == api.ErrorErrorCodePlanLimitReached {
		return exitRefused
	}
	if refused.Status >= http.StatusInternalServerError {
		return exitUnavailable
	}
	return exitInvalid
}

// explain writes an error for a person: what happened first, then what the support needs.
func (a *app) explain(err error) {
	message, _, _ := strings.Cut(err.Error(), "\n")
	refused, isRefusal := errors.AsType[*api.Refusal](err)
	if isRefusal && !is[*api.RenewalError](err) {
		message = refused.Message
	}
	a.tell("Error: " + clean(message))
	if isRefusal {
		a.tell("  " + clean(detailsOf(refused)))
	}
	a.afterFailure(err)
	if is[wrongUsage](err) {
		a.tell("Run `komence help` to see the commands.")
	}
}

func detailsOf(refused *api.Refusal) string {
	details := []string{"code " + refused.Code}
	if refused.Field != "" {
		details = append(details, "at "+refused.Field)
	}
	if refused.Limit != "" {
		details = append(details, "limit "+refused.Limit)
	}
	if refused.RetryAfter > 0 {
		details = append(details, "try again in "+refused.RetryAfter.String())
	}
	return strings.Join(append(details, "request "+refused.RequestID), ", ")
}
