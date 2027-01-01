package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/komence/komence-cli/internal/api"
	"github.com/komence/komence-cli/internal/session"
)

// isSignedOut tells whether the access has ended, or the token was refused. The API forgets the
// keys of an access with it: under the next one, the same key would write again.
func isSignedOut(err error) bool {
	if is[*session.SignedOutError](err) {
		return true
	}
	refused, ok := errors.AsType[*api.Refusal](err)
	return ok && refused.Status == http.StatusUnauthorized && !is[*api.RenewalError](err)
}

// mayBeWrittenBefore tells whether an earlier command may have written what this one did not reach,
// under the same key. Only a refusal of the content says no: an earlier answer would come first.
func (a *app) mayBeWrittenBefore(err error) bool {
	return a.isKeyGiven && (!api.IsFinal(err) || api.IsAboutRights(err))
}

// afterFailure says what a failed write left behind, and how to go on without writing twice.
func (a *app) afterFailure(err error) {
	if a.flags.key == "" {
		return
	}
	batch, isBatch := errors.AsType[batchError](err)
	if isBatch {
		a.tell("  " + batch.describe())
		a.tell("  " + a.adviceOfBatch(err, batch.failure))
		return
	}
	if a.mayBeWrittenBefore(err) || api.IsUnknown(err) {
		a.tell("  " + a.adviceOfOne(err))
	}
}

// isWaitedFor is a conflict that outlived any request still running.
func isWaitedFor(err error) bool {
	return api.IsConflict(err) && !errors.Is(err, context.Canceled)
}

const otherRequest = "The key belongs to a different request, unless another command is still sending this one. "

func (a *app) adviceOfOne(err error) string {
	const check = "This write may have been done: wait a minute, then check before you run the command again, without --idempotency-key."
	switch {
	case isWaitedFor(err):
		return otherRequest + check
	case isSignedOut(err), api.IsAboutRights(err):
		return check
	}
	return a.sameAgain()
}

func (a *app) sameAgain() string {
	return "Run the same command again, with the same content and --idempotency-key " + a.flags.key +
		", within 24 hours and without signing in again: what is already written is not written twice."
}

func (a *app) adviceOfBatch(err error, left failure) string {
	isRestarting := left.Written == 0 && left.Unknown == 0
	switch {
	case isSignedOut(err) && isRestarting:
		return "Nothing was written: once signed in, run the command again, without --idempotency-key."
	case isSignedOut(err):
		return left.goOn("once signed in, ")
	case isWaitedFor(err):
		return otherRequest + left.goOn("")
	case api.IsAboutRights(err) && left.Unknown > 0:
		return left.goOn("once you have access, ")
	case !api.IsFinal(err):
		return a.sameAgain()
	case isRestarting:
		return "Nothing was written: correct the input and run the command again, without --idempotency-key."
	}
	return fmt.Sprintf("Correct the input, keep its first %d entries, and run the command again with --skip %d and no --idempotency-key.",
		left.Written, left.Written)
}

// goOn leaves the key aside. What nobody knows is looked at first, once no request can be running.
// The entries are written in order: the last one written is where to go on from.
func (f failure) goOn(when string) string {
	if f.Unknown == 0 {
		return fmt.Sprintf("To go on, %srun the command again with --skip %d and no --idempotency-key.", when, f.Written)
	}
	return fmt.Sprintf("Wait a minute, then check which of the entries %d to %d are written. To go on, %srun the command again "+
		"with --skip and the number of the last one that is written (%d if none is), and no --idempotency-key.",
		f.Written+1, f.Written+f.Unknown, when, f.Written)
}

func (f failure) describe() string {
	text := ""
	add := func(from, count int, state string) {
		if count > 0 {
			text += fmt.Sprintf("Entries %d to %d: %s. ", from+1, from+count, state)
		}
	}
	add(0, f.Written, "written")
	add(f.Written, f.Unknown, "UNKNOWN, the API gave no final answer")
	add(f.Written+f.Unknown, f.NotWritten, "not written")
	return text
}
