package api

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"time"
)

const (
	// maxAnswer is far over a page of 100 records; more is not the API.
	maxAnswer = 64 << 20
	// longestWait is what a command waits for without asking: over it, the person decides.
	longestWait = 60 * time.Second
	// tries are how many times a request goes out when the API does not answer well.
	tries = 4
	// rateTries is higher: a rate limit always ends.
	rateTries = 10
	// progressWait and progressTries follow a write that is still being done under the same key:
	// a little longer than the 60 s the API lets a running request hold it.
	progressWait  = 5 * time.Second
	progressTries = 14
)

// sending is one request on its way, whatever the number of times it goes out.
type sending struct {
	client *Client
	prepared
	access    string
	isRenewed bool
	// isDoubtful is set once a write may have been done without its answer.
	isDoubtful bool
	// conflicts counts the answers « this key is taken », and failures all the others: waiting for
	// a write still being done leaves the other errors their tries.
	conflicts, failures int
}

// send goes out until the API answers, the answer is final, or waiting makes no sense.
func (c *Client) send(ctx context.Context, r request) ([]byte, error) {
	ready, err := c.prepare(r)
	if err != nil {
		return nil, err
	}
	access, err := c.Credentials.Access(ctx)
	if err != nil {
		return nil, err
	}
	s := &sending{client: c, prepared: ready, access: access}
	for {
		body, err := s.attempt(ctx)
		s.isDoubtful = s.isDoubtful || IsUnknown(err)
		wait := s.pause(err)
		if wait == 0 {
			return body, s.settled(err)
		}
		if stopped := c.rest(ctx, err, wait); stopped != nil {
			return nil, errors.Join(stopped, s.settled(err))
		}
	}
}

// attempt sends once, and once more with a renewed access when the first is refused.
func (s *sending) attempt(ctx context.Context) ([]byte, error) {
	body, err := s.client.once(ctx, s.prepared, s.access)
	if !isRefusedAccess(err) || s.isRenewed {
		return body, err
	}
	s.isRenewed = true
	renewed, failure := s.client.Credentials.Renew(ctx, s.access)
	if failure != nil {
		return nil, &RenewalError{Cause: failure, Refused: err}
	}
	s.access = renewed
	return s.client.once(ctx, s.prepared, s.access)
}

// settled marks the end of a doubtful write that no final answer settles. A refusal of the content
// does: with the same key, a write already done would have been given again. One about the access
// does not: the API checks the rights before it gives an answer again.
func (s *sending) settled(err error) error {
	if err == nil || !s.isDoubtful || IsUnknown(err) {
		return err
	}
	refused, isRefusal := errors.AsType[*Refusal](err)
	leavesDoubt := !isRefusal || refused.Status == http.StatusTooManyRequests ||
		refused.Status == http.StatusUnauthorized || IsAboutRights(err)
	if !leavesDoubt {
		return err
	}
	return &UnsettledError{Cause: err}
}

func isRefusedAccess(err error) bool {
	refused, ok := errors.AsType[*Refusal](err)
	return ok && refused.Status == http.StatusUnauthorized
}

// rest waits, and says how long. It ends at once when the person has interrupted the command.
func (c *Client) rest(ctx context.Context, err error, wait time.Duration) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if wait >= 2*time.Second && c.Notice != nil {
		c.Notice("Waiting " + wait.String() + " before trying again (" + err.Error() + ")")
	}
	return c.Sleep(ctx, wait)
}

func (s *sending) pause(err error) time.Duration {
	if !IsConflict(err) {
		s.failures++
		return pause(err, s.failures)
	}
	s.conflicts++
	return allowed(0, progressWait, s.conflicts < progressTries)
}

// pause is how long to wait before the same request goes out again; 0 when the answer is final.
func pause(err error, try int) time.Duration {
	growing := time.Second << (try - 1)
	refused, isRefusal := errors.AsType[*Refusal](err)
	switch {
	case err == nil:
		return 0
	case !isRefusal:
		return pauseOfNoAnswer(err, try, growing)
	case refused.Status == http.StatusTooManyRequests:
		return allowed(refused.RetryAfter, time.Second, try < rateTries)
	case refused.Status == http.StatusInternalServerError || refused.Status == http.StatusServiceUnavailable:
		return allowed(refused.RetryAfter, growing, try < tries)
	}
	return 0
}

func pauseOfNoAnswer(err error, try int, growing time.Duration) time.Duration {
	broken, isBroken := errors.AsType[*BrokenAnswerError](err)
	isPassing := !isBroken || broken.Status >= 500
	return allowed(0, growing, isPassing && try < tries)
}

func allowed(asked, usual time.Duration, isAgain bool) time.Duration {
	if !isAgain || asked > longestWait {
		return 0
	}
	if asked > 0 {
		return asked
	}
	return usual
}

// isNeverSent tells a server that could not be reached at all from one that did not answer.
func isNeverSent(err error) bool {
	failed, ok := errors.AsType[*net.OpError](err)
	return ok && failed.Op == "dial"
}

// once sends the request one time.
func (c *Client) once(ctx context.Context, r prepared, access string) ([]byte, error) {
	sent, err := c.build(ctx, r, access)
	if err != nil {
		return nil, err
	}
	answer, err := c.HTTP.Do(sent)
	if err != nil {
		return nil, &LostError{Cause: errors.Unwrap(err), isWrite: r.isWrite && !isNeverSent(err)}
	}
	defer answer.Body.Close()
	body, err := io.ReadAll(io.LimitReader(answer.Body, maxAnswer))
	if err != nil {
		return nil, &LostError{Cause: err, isWrite: r.isWrite}
	}
	if answer.StatusCode < 200 || answer.StatusCode > 299 {
		return nil, readError(answer, body, r.isWrite)
	}
	return body, nil
}
