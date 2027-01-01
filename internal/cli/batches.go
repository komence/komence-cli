package cli

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/komence/komence-cli/internal/api"
)

// batchSize is what the API writes at once, all or nothing.
const batchSize = 10

// written is what a write of several records did, as the API gave it.
type written struct {
	Data    []json.RawMessage `json:"data"`
	Created []string          `json:"createdRecords,omitempty"`
	Updated []string          `json:"updatedRecords,omitempty"`
	// Failure is there when the write stopped before the end.
	Failure *failure `json:"failure,omitempty"`
}

// failure counts the entries of the input, in its order: the first ones are written (those of
// --skip included), then come those nobody knows about, then those that were never written.
type failure struct {
	Written    int `json:"written"`
	Unknown    int `json:"unknown"`
	NotWritten int `json:"notWritten"`
	// IdempotencyKey is absent when it protects nothing any more.
	IdempotencyKey string `json:"idempotencyKey,omitempty"`
}

// batchError is an error that stopped a write of several records.
type batchError struct {
	error
	failure
}

func (b batchError) Unwrap() error { return b.error }

// writeBatch writes the entries from one to another, under a key.
type writeBatch func(from, to int, key string) (json.RawMessage, error)

// inBatches writes one batch after the other and stops at the first that fails.
func (a *app) inBatches(total int, write writeBatch) (written, error) {
	done := written{Data: []json.RawMessage{}}
	if a.flags.skip < 0 || a.flags.skip >= total {
		return done, usageError("--skip leaves nothing to write: there are %d entries", total)
	}
	for from := a.flags.skip; from < total; from += batchSize {
		to := min(from+batchSize, total)
		raw, err := write(from, to, fmt.Sprintf("%s-%d", a.flags.key, from/batchSize+1))
		if err == nil {
			err = done.add(raw)
		}
		if err != nil {
			stopped := batchError{err, a.stopped(err, from, to, total)}
			done.Failure = &stopped.failure
			return done, stopped
		}
		if total > batchSize && !a.flags.json {
			a.tell(fmt.Sprintf("%d of %d done", to, total))
		}
	}
	return done, nil
}

func (a *app) stopped(err error, from, to, total int) failure {
	stopped := failure{Written: from, NotWritten: total - from, IdempotencyKey: a.flags.key}
	if api.IsUnknown(err) {
		stopped.Unknown, stopped.NotWritten = to-from, total-to
	}
	if a.mayBeWrittenBefore(err) {
		stopped.Unknown, stopped.NotWritten = total-from, 0
	}
	if isSignedOut(err) {
		stopped.IdempotencyKey = ""
	}
	return stopped
}

func (w *written) add(raw json.RawMessage) error {
	var next written
	if err := json.Unmarshal(raw, &next); err != nil {
		return err
	}
	w.Data = append(w.Data, next.Data...)
	w.Created = append(w.Created, next.Created...)
	w.Updated = append(w.Updated, next.Updated...)
	return nil
}

// finish prints what was written, even when the rest failed: those records exist now.
func (a *app) finish(done written, failed error, table func([]json.RawMessage) error) error {
	if a.flags.json {
		return errors.Join(failed, a.printValue(done))
	}
	if len(done.Data) == 0 {
		return failed
	}
	return errors.Join(failed, table(done.Data))
}
