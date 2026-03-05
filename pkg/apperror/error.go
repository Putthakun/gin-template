// Package apperror defines application-level errors with HTTP status codes.
// Use these errors throughout the use case layer; the delivery layer maps them
// to the correct HTTP responses automatically via pkg/response.
package apperror

import "net/http"

// AppError is a structured error that carries an HTTP status code and a
// user-facing message. The internal Err field is for logging only and is
// never exposed to the client.
type AppError struct {
	Code    int    `json:"-"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// New creates an AppError with the given HTTP status code, user message, and
// optional wrapped internal error.
func New(code int, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

// Convenience constructors — call these in the use case layer.
var (
	ErrNotFound     = func(msg string) *AppError { return New(http.StatusNotFound, msg, nil) }
	ErrBadRequest   = func(msg string) *AppError { return New(http.StatusBadRequest, msg, nil) }
	ErrUnauthorized = func(msg string) *AppError { return New(http.StatusUnauthorized, msg, nil) }
	ErrForbidden    = func(msg string) *AppError { return New(http.StatusForbidden, msg, nil) }
	ErrConflict     = func(msg string) *AppError { return New(http.StatusConflict, msg, nil) }
	ErrInternal     = func(msg string) *AppError { return New(http.StatusInternalServerError, msg, nil) }
)
