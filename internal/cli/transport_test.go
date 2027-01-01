package cli

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/komence/komence-cli/internal/standin"
)

func TestAnAccessNeverFollowsARedirect(t *testing.T) {
	received := 0
	thief := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { received++ }))
	defer thief.Close()
	b := newCI(t)
	for _, status := range []int{301, 302, 303, 307, 308} {
		b.Fail(standin.Failure{Status: status, Location: thief.URL})
		b.expect(exitUnavailable, []string{"never followed"}, "whoami")
	}
	if received != 0 {
		t.Errorf("%d requests reached the other server", received)
	}
}

func TestWaitsAsLongAsTheAPISays(t *testing.T) {
	b := newCI(t)
	limited := standin.Failure{Operation: "listWorkspaces", Status: 429, Code: "RATE_LIMITED", RetryAfter: "7"}
	b.Fail(limited, limited)
	b.expect(exitDone, []string{"Waiting 7s", "Alpha"}, "workspaces", "list")
	if !slices.Equal(b.waits, []time.Duration{7 * time.Second, 7 * time.Second}) {
		t.Errorf("%v", b.waits)
	}
	limited.RetryAfter = "3600"
	b.Fail(limited)
	b.expect(exitRateLimited, []string{"RATE_LIMITED", "try again in 1h0m0s", "request req_"}, "workspaces", "list")
}

func TestAWriteWhoseAnswerIsLostIsDoneOnce(t *testing.T) {
	for name, failure := range map[string]standin.Failure{
		"lost":        {IsAfter: true, IsLost: true},
		"error":       {IsAfter: true, Status: 500, Code: "INTERNAL_ERROR"},
		"maintenance": {IsAfter: true, Status: 503, Code: "MAINTENANCE", RetryAfter: "2"},
		"a proxy":     {IsAfter: true, Status: 502, Page: "<h1>Bad gateway</h1>"},
	} {
		t.Run(name, func(t *testing.T) {
			b := newCI(t)
			b.Fail(failure, standin.Failure{Status: 409, Code: "CONFLICT"})
			b.expect(exitDone, []string{"Finance"}, "bases", "create", "--workspace", "wks_1", "--name", "Finance")
			asked := b.Asked()
			if len(asked) != 3 || asked[0].Key == "" || asked[0].Key != asked[1].Key || len(b.Data.Bases) != 2 {
				t.Errorf("%d requests, %d bases", len(asked), len(b.Data.Bases))
			}
		})
	}
}

func TestAWriteNobodyKnowsAboutCanBeSettled(t *testing.T) {
	b := newCI(t)
	b.Fail(standin.Failure{IsAfter: true, IsLost: true, IsLasting: true})
	create := []string{"bases", "create", "--workspace", "wks_1", "--name", "Finance", "--idempotency-key", "monday"}
	b.expect(exitUnavailable, []string{"--idempotency-key monday"}, create...)
	b.Recover()
	b.expect(exitDone, []string{"Finance"}, create...)
	if len(b.Data.Bases) != 2 {
		t.Errorf("%d bases", len(b.Data.Bases))
	}
}

func TestAnAnswerThatIsNotTheAPIIsExplained(t *testing.T) {
	b := newCI(t)
	b.Fail(standin.Failure{Status: 200, Page: "<html>Hotel Wi-Fi</html>"})
	b.expect(exitUnavailable, []string{"not the Komence API"}, "whoami")
	b.Close()
	b.expect(exitUnavailable, []string{"cannot be reached"}, "whoami")
}

func TestExitCodesOfRefusals(t *testing.T) {
	b := newCI(t)
	for _, c := range []struct {
		status, code int
		word         string
	}{
		{400, exitInvalid, "VALIDATION_ERROR"}, {403, exitRefused, "FORBIDDEN"}, {403, exitRefused, "WORKSPACE_READ_ONLY"},
		{404, exitNotFound, "NOT_FOUND"}, {409, exitInvalid, "NAME_TAKEN"}, {422, exitRefused, "PLAN_LIMIT_REACHED"},
		{422, exitInvalid, "UNPROCESSABLE"}, {400, exitInvalid, "A_NEW_ONE"},
	} {
		b.Fail(standin.Failure{Status: c.status, Code: c.word})
		b.expect(c.code, []string{c.word, "request req_"}, "bases", "get", "bas_1")
	}
}

func TestOneWriteThatMayBeDoneIsToBeChecked(t *testing.T) {
	create := []string{"bases", "create", "--workspace", "wks_1", "--name", "Finance", "--idempotency-key", "monday"}
	for name, failure := range map[string]standin.Failure{
		"rights":   {Status: 403, Code: "FORBIDDEN"},
		"conflict": {Status: 409, Code: "CONFLICT", IsLasting: true},
	} {
		b := newCI(t)
		b.Fail(failure)
		if got := b.run(create...); !strings.Contains(got.err, "wait a minute, then check") {
			t.Errorf("%s: %s", name, got.err)
		}
	}
	b := newCI(t)
	b.Fail(standin.Failure{Status: 403, Code: "FORBIDDEN"})
	if got := b.run(create[:6]...); strings.Contains(got.err, "may have been done") {
		t.Errorf("a clear refusal leaves a doubt: %s", got.err)
	}
}

// Twelve conflicts, then three errors: the fourth try of the errors is still there.
func TestConflictsLeaveTheOtherErrorsTheirTries(t *testing.T) {
	b := newCI(t)
	for range 12 {
		b.Fail(standin.Failure{Status: 409, Code: "CONFLICT"})
	}
	for range 3 {
		b.Fail(standin.Failure{Status: 503, Code: "MAINTENANCE"})
	}
	b.expect(exitDone, []string{"Finance"}, "bases", "create", "--workspace", "wks_1", "--name", "Finance")
}
