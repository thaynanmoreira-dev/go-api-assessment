// Package apperr defines the application-level sentinel errors that the HTTP
// layer maps to status codes. Keeping them in the domain lets use cases signal
// failure semantics without depending on the transport layer.
package apperr

import "errors"

var (
	// ErrValidation signals an invalid request payload. Maps to HTTP 400.
	ErrValidation = errors.New("validation failed")
	// ErrNotFound signals a missing resource. Maps to HTTP 404.
	ErrNotFound = errors.New("resource not found")
	// ErrConflict signals a uniqueness/idempotency violation. Maps to HTTP 409.
	ErrConflict = errors.New("conflict")
)
