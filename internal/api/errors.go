package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// Refusal is an error of the API, in its own words.
type Refusal struct {
	Status int
	ErrorError
	// RetryAfter is what the API asked to wait, 0 when it said nothing.
	RetryAfter time.Duration
}

func (e *Refusal) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

// LostError is a request with no answer: a write may have been done.
type LostError struct {
	Cause   error
	isWrite bool
}

func (e *LostError) Error() string {
	return fmt.Sprintf("the API cannot be reached: %v", e.Cause)
}

func (e *LostError) Unwrap() error { return e.Cause }

// BrokenAnswerError is an answer that is not the API's: another server, a proxy, a portal.
type BrokenAnswerError struct {
	Status  int
	isWrite bool
}

func (e *BrokenAnswerError) Error() string {
	if e.Status >= 300 && e.Status < 400 {
		return fmt.Sprintf("the address answered with a redirect (%d), which is never followed: check the API address", e.Status)
	}
	return fmt.Sprintf("the address answered %d with something that is not the Komence API: check the API address", e.Status)
}

// UnsettledError is a write that got no answer once, and then never got a final one.
type UnsettledError struct{ Cause error }

func (e *UnsettledError) Error() string { return e.Cause.Error() }

func (e *UnsettledError) Unwrap() error { return e.Cause }

// RenewalError is an access refused by the API that could not be renewed: the person reads why.
type RenewalError struct{ Cause, Refused error }

func (e *RenewalError) Error() string { return e.Cause.Error() }

func (e *RenewalError) Unwrap() []error { return []error{e.Cause, e.Refused} }

// IsConflict is a key already taken: by this same write, still being done, or by another request.
// Only the message of the API, made for a person, tells the two apart: the code is the same.
func IsConflict(err error) bool {
	refused, ok := errors.AsType[*Refusal](err)
	return ok && refused.Code == ErrorErrorCodeConflict
}

// IsAboutRights is a refusal given before anything else, an earlier answer of the same key included.
func IsAboutRights(err error) bool {
	refused, ok := errors.AsType[*Refusal](err)
	return ok && (refused.Status == http.StatusForbidden || refused.Status == http.StatusNotFound)
}

// IsUnknown tells whether the write that failed may have been done all the same.
func IsUnknown(err error) bool {
	if _, ok := errors.AsType[*UnsettledError](err); ok {
		return true
	}
	if lost, ok := errors.AsType[*LostError](err); ok {
		return lost.isWrite
	}
	if broken, ok := errors.AsType[*BrokenAnswerError](err); ok {
		return broken.isWrite && (broken.Status < 300 || broken.Status >= 500)
	}
	refused, ok := errors.AsType[*Refusal](err)
	return ok && (refused.Status >= 500 || refused.Code == ErrorErrorCodeConflict)
}

// IsFinal tells whether the API refused the request itself. It keeps such a refusal under the key
// of the write, and gives it again: the next try needs another key.
func IsFinal(err error) bool {
	refused, ok := errors.AsType[*Refusal](err)
	return ok && !IsUnknown(err) &&
		refused.Status != http.StatusUnauthorized && refused.Status != http.StatusTooManyRequests
}

// readError reads the envelope of the contract, or says that the answer has none.
func readError(answer *http.Response, body []byte, isWrite bool) error {
	var envelope struct {
		Error *ErrorError `json:"error"`
	}
	if json.Unmarshal(body, &envelope) != nil || envelope.Error == nil || envelope.Error.Code == "" {
		return &BrokenAnswerError{Status: answer.StatusCode, isWrite: isWrite}
	}
	seconds, _ := strconv.Atoi(answer.Header.Get("Retry-After"))
	return &Refusal{
		Status: answer.StatusCode, ErrorError: *envelope.Error, RetryAfter: time.Duration(max(seconds, 0)) * time.Second,
	}
}
