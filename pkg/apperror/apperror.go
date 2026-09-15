// Package apperror defines the application error type that usecases return and
// the HTTP layer maps to status codes.
package apperror

import (
	"errors"
	"fmt"
	"net/http"
)

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"-"`
	Details any    `json:"details,omitempty"`
	cause   error
}

func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.cause }

// WithCause attaches the underlying error (for logs; never sent to clients).
func (e *Error) WithCause(err error) *Error {
	c := *e
	c.cause = err
	return &c
}

// WithDetails attaches structured details safe to expose to clients.
func (e *Error) WithDetails(d any) *Error {
	c := *e
	c.Details = d
	return &c
}

func New(status int, code, msg string) *Error {
	return &Error{Code: code, Message: msg, Status: status}
}

func BadRequest(msg string) *Error { return New(http.StatusBadRequest, "bad_request", msg) }
func Validation(msg string) *Error {
	return New(http.StatusUnprocessableEntity, "validation_error", msg)
}
func Unauthorized(msg string) *Error { return New(http.StatusUnauthorized, "unauthorized", msg) }
func Forbidden(msg string) *Error    { return New(http.StatusForbidden, "forbidden", msg) }
func NotFound(msg string) *Error     { return New(http.StatusNotFound, "not_found", msg) }
func Conflict(msg string) *Error     { return New(http.StatusConflict, "conflict", msg) }
func TooMany(msg string) *Error      { return New(http.StatusTooManyRequests, "quota_exceeded", msg) }
func Internal(err error) *Error {
	return New(http.StatusInternalServerError, "internal_error", "something went wrong").WithCause(err)
}

// From converts any error into *Error (wrapping unknown errors as Internal).
func From(err error) *Error {
	if err == nil {
		return nil
	}
	var ae *Error
	if errors.As(err, &ae) {
		return ae
	}
	return Internal(err)
}
