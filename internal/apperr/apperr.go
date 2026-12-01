// Package apperr defines errors that are safe to show to users.
//
// An Error carries a stable code the frontend can act on, a message
// written for users, and the underlying error, which is only logged.
package apperr

import (
	"errors"
	"fmt"
	"time"

	"github.com/sentivanac/kisetsu/internal/i18n"
)

// Code identifies a kind of failure. Codes are part of the contract with
// the frontend: add new ones when needed, but do not rename existing ones.
type Code string

const (
	// Internal is an unexpected failure, usually a bug.
	Internal Code = "internal"
	// Unavailable means a required local resource, such as the database,
	// cannot be used right now.
	Unavailable Code = "unavailable"
	// InvalidInput means the request from the UI was not valid.
	InvalidInput Code = "invalid_input"
	// RateLimited means an external service received too many requests.
	// Error.RetryAfter says when to try again.
	RateLimited Code = "rate_limited"
	// ProviderUnavailable means an external image provider could not be
	// reached or did not respond correctly.
	ProviderUnavailable Code = "provider_unavailable"
	// Canceled means the operation was stopped on purpose, for example
	// because the user started a new search. The UI does not show it.
	Canceled Code = "canceled"
)

const internalMessage = "Something went wrong. Details were written to the log file."

// Error is an error with a user-facing message.
type Error struct {
	Code Code
	// Message is in English, and a format when Args are set. It is
	// translated when it is sent to the window (ADR 0059).
	Message    string
	Args       []any
	RetryAfter time.Duration // only for RateLimited; 0 when unknown
	Err        error
}

// New returns an Error. err may be nil.
func New(code Code, message string, err error) *Error {
	return &Error{Code: code, Message: message, Err: err}
}

// Newf returns an Error whose message is format with args, as by
// fmt.Sprintf. err may be nil.
func Newf(code Code, err error, format string, args ...any) *Error {
	return &Error{Code: code, Message: format, Args: args, Err: err}
}

// Text returns the message in lang.
func (e *Error) Text(lang string) string {
	return i18n.T(lang, e.Message, e.Args...)
}

func (e *Error) Error() string {
	msg := e.Message
	if len(e.Args) > 0 {
		msg = fmt.Sprintf(msg, e.Args...)
	}
	if e.Err == nil {
		return string(e.Code) + ": " + msg
	}
	return string(e.Code) + ": " + msg + ": " + e.Err.Error()
}

func (e *Error) Unwrap() error {
	return e.Err
}

// PublicError is the form of an error sent to the frontend. It never
// contains the underlying error.
type PublicError struct {
	Code              Code   `json:"code"`
	Message           string `json:"message"`
	RetryAfterSeconds int    `json:"retryAfterSeconds,omitempty"`
}

// ToPublic converts any error into its frontend form, with the message
// in lang. Errors that are not an *Error anywhere in their chain become a
// generic internal error, so unexpected details never reach the UI.
func ToPublic(err error, lang string) PublicError {
	if e, ok := errors.AsType[*Error](err); ok {
		return PublicError{
			Code:              e.Code,
			Message:           e.Text(lang),
			RetryAfterSeconds: int((e.RetryAfter + time.Second - 1) / time.Second), // round up
		}
	}
	return PublicError{Code: Internal, Message: i18n.T(lang, internalMessage)}
}

// InternalError wraps err as an unexpected failure.
func InternalError(err error) *Error {
	return New(Internal, internalMessage, err)
}
