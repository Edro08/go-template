package errs

import "errors"

var (
	// ErrMissingValue indicates a required dependency or configuration value is missing.
	ErrMissingValue = errors.New("missing required value")

	// ErrNotConnection indicates an outbound transport or network connectivity failure.
	ErrNotConnection = errors.New("connection failed")

	// ErrBadRequest indicates an invalid client request payload or parameter (maps to HTTP 400).
	ErrBadRequest = errors.New("bad request")

	// ErrExternalBadRequest indicates an upstream dependency rejected our outbound request with 4xx (maps to HTTP 502).
	ErrExternalBadRequest = errors.New("external service rejected request")

	// ErrUnexpectedStatus indicates an upstream dependency returned an unexpected HTTP status code.
	ErrUnexpectedStatus = errors.New("unexpected status code")
)
