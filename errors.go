// Package tmsx provides a Go SDK for the Tourmind TMSX hotel API.
//
// The TMSX API signals failures via an Error envelope inside an HTTP 200 response,
// not via HTTP status codes. This package translates that envelope into typed
// Go errors so callers can use errors.As / errors.Is in idiomatic style.
package tmsx

import (
	"errors"
	"fmt"
)

// Error is the base TMSX SDK error. Use errors.As to inspect Code / TransactionID.
type Error struct {
	Code          string // Application-level code from Error.ErrorCode, or empty for transport-level failures.
	Message       string
	TransactionID string // Echoed from ResponseHeader.TransactionID when available.
}

func (e *Error) Error() string {
	switch {
	case e.Code != "" && e.TransactionID != "":
		return fmt.Sprintf("tmsx: [ErrorCode=%s] %s (TransactionID=%s)", e.Code, e.Message, e.TransactionID)
	case e.Code != "":
		return fmt.Sprintf("tmsx: [ErrorCode=%s] %s", e.Code, e.Message)
	default:
		return "tmsx: " + e.Message
	}
}

// ErrAuth, ErrValidation, ErrClient are sentinel errors. Wrap them with %w when
// constructing a *Error so callers can do `errors.Is(err, tmsx.ErrAuth)`.
var (
	ErrAuth       = errors.New("tmsx: authentication failed")
	ErrValidation = errors.New("tmsx: request validation failed")
	ErrClient     = errors.New("tmsx: transport or parse error")
)

// AuthError, ValidationError, ClientError each wrap a *Error and add a sentinel
// so callers can use errors.Is(err, tmsx.ErrAuth) etc.
//
// Anonymous embedding would collide with the Error() method name, so we use a
// named field `Err` and forward the Error() / Unwrap() implementations.

type AuthError struct{ Err *Error }

func (e *AuthError) Error() string  { return e.Err.Error() }
func (e *AuthError) Unwrap() error  { return ErrAuth }

type ValidationError struct{ Err *Error }

func (e *ValidationError) Error() string  { return e.Err.Error() }
func (e *ValidationError) Unwrap() error  { return ErrValidation }

type ClientError struct{ Err *Error }

func (e *ClientError) Error() string  { return e.Err.Error() }
func (e *ClientError) Unwrap() error  { return ErrClient }

// FromErrorCode constructs the most specific error type for an Error.ErrorCode.
// See https://github.com/tourmind-com/tmsx-platform/blob/main/AUTH.md for the error-code table.
func FromErrorCode(code, message, transactionID string) error {
	base := &Error{Code: code, Message: message, TransactionID: transactionID}
	switch code {
	case "101", "102", "103":
		return &ValidationError{Err: base}
	case "105":
		return &AuthError{Err: base}
	default:
		return base
	}
}
