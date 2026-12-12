package ecourier

import (
	"errors"
	"fmt"
	"net/http"
	"time"
)

// ErrInvalidArgument matches errors for arguments the SDK cannot send or read.
var ErrInvalidArgument = errors.New("ecourier: invalid argument")

func invalid(field string) error { return fmt.Errorf("%w: %s", ErrInvalidArgument, field) }

// Error describes an unsuccessful response from the API.
type Error struct {
	// Message contains the server's diagnostic, with the credential redacted.
	Message string
	// Status is the HTTP status code.
	Status int
	// ErrorCode identifies the API error when supplied.
	ErrorCode *string
	// Response retains the headers and body for the caller.
	Response *http.Response
}

// Error returns the message with the package prefix.
func (e *Error) Error() string { return "ecourier: " + e.Message }

// BadRequestError describes an HTTP 400 response.
type BadRequestError Error

// Error returns the API diagnostic.
func (e *BadRequestError) Error() string { return "ecourier: " + e.Message }

// Unwrap exposes the shared API error to errors.As.
func (e *BadRequestError) Unwrap() error { return (*Error)(e) }

// AuthenticationError describes an HTTP 401 response.
type AuthenticationError Error

// Error returns the API diagnostic.
func (e *AuthenticationError) Error() string { return "ecourier: " + e.Message }

// Unwrap exposes the shared API error to errors.As.
func (e *AuthenticationError) Unwrap() error { return (*Error)(e) }

// PaymentRequiredError describes an HTTP 402 response.
type PaymentRequiredError Error

// Error returns the API diagnostic.
func (e *PaymentRequiredError) Error() string { return "ecourier: " + e.Message }

// Unwrap exposes the shared API error to errors.As.
func (e *PaymentRequiredError) Unwrap() error { return (*Error)(e) }

// ForbiddenError describes an HTTP 403 response.
type ForbiddenError Error

// Error returns the API diagnostic.
func (e *ForbiddenError) Error() string { return "ecourier: " + e.Message }

// Unwrap exposes the shared API error to errors.As.
func (e *ForbiddenError) Unwrap() error { return (*Error)(e) }

// NotFoundError describes an HTTP 404 response.
type NotFoundError Error

// Error returns the API diagnostic.
func (e *NotFoundError) Error() string { return "ecourier: " + e.Message }

// Unwrap exposes the shared API error to errors.As.
func (e *NotFoundError) Unwrap() error { return (*Error)(e) }

// GoneError describes an HTTP 410 response.
type GoneError Error

// Error returns the API diagnostic.
func (e *GoneError) Error() string { return "ecourier: " + e.Message }

// Unwrap exposes the shared API error to errors.As.
func (e *GoneError) Unwrap() error { return (*Error)(e) }

// ValidationError describes an HTTP 422 response.
type ValidationError struct {
	// Message contains the server's diagnostic, with the credential redacted.
	Message string
	// Status is the HTTP status code.
	Status int
	// ErrorCode identifies the API error when supplied.
	ErrorCode *string
	// Response retains the headers and body for the caller.
	Response *http.Response
	// Errors maps each invalid field to its reported messages.
	Errors map[string][]string
}

// Error returns the API diagnostic.
func (e *ValidationError) Error() string { return "ecourier: " + e.Message }

// Unwrap exposes the shared API error to errors.As.
func (e *ValidationError) Unwrap() error {
	return &Error{Message: e.Message, Status: e.Status, ErrorCode: e.ErrorCode, Response: e.Response}
}

// FailedDependencyError describes an HTTP 424 response.
type FailedDependencyError Error

// Error returns the API diagnostic.
func (e *FailedDependencyError) Error() string { return "ecourier: " + e.Message }

// Unwrap exposes the shared API error to errors.As.
func (e *FailedDependencyError) Unwrap() error { return (*Error)(e) }

// RateLimitExceededError describes an HTTP 429 response.
type RateLimitExceededError struct {
	// Message contains the server's diagnostic, with the credential redacted.
	Message string
	// Status is the HTTP status code.
	Status int
	// ErrorCode identifies the API error when supplied.
	ErrorCode *string
	// Response retains the headers and body for the caller.
	Response *http.Response
	// RetryAfter counts seconds until another request is accepted.
	RetryAfter *int
	// Limit is the number of requests allowed per minute.
	Limit *int
	// Remaining counts requests left in the current minute.
	Remaining *int
	// ResetsAt is the instant the current limit resets.
	ResetsAt *time.Time
}

// Error returns the API diagnostic.
func (e *RateLimitExceededError) Error() string { return "ecourier: " + e.Message }

// Unwrap exposes the shared API error to errors.As.
func (e *RateLimitExceededError) Unwrap() error {
	return &Error{Message: e.Message, Status: e.Status, ErrorCode: e.ErrorCode, Response: e.Response}
}

// UnexpectedResponseError describes a response that could not be decoded.
type UnexpectedResponseError struct {
	// Message describes the decoding failure.
	Message string
	// Response retains the original response bytes.
	Response *http.Response
	// Err is the underlying cause, if available.
	Err error
}

// Error returns the safe diagnostic.
func (e *UnexpectedResponseError) Error() string { return "ecourier: " + e.Message }

// Unwrap makes the parser diagnostic available to errors.As.
func (e *UnexpectedResponseError) Unwrap() error { return e.Err }

// MissingResponseFieldError describes a missing field in an otherwise successful response.
type MissingResponseFieldError struct {
	// Message describes the field failure.
	Message string
	// DataClass names the model containing the field.
	DataClass string
	// Field names the field on the wire.
	Field string
	// Response retains the response bytes.
	Response *http.Response
}

// Error returns the field diagnostic.
func (e *MissingResponseFieldError) Error() string {
	if e.Message != "" {
		return "ecourier: " + e.Message
	}
	return "ecourier: missing " + e.DataClass + "." + e.Field
}

// Unwrap exposes the shared decoding failure.
func (e *MissingResponseFieldError) Unwrap() error {
	return &UnexpectedResponseError{Message: e.Message, Response: e.Response}
}

// InvalidResponseFieldError describes an invalid field in an otherwise successful response.
type InvalidResponseFieldError struct {
	// Err is the underlying cause, if available.
	Err error
	// Message describes the field failure.
	Message string
	// DataClass names the model containing the field.
	DataClass string
	// Field names the field on the wire.
	Field string
	// Response retains the response bytes.
	Response *http.Response
}

// Error returns the field diagnostic.
func (e *InvalidResponseFieldError) Error() string {
	if e.Message != "" {
		return "ecourier: " + e.Message
	}
	return "ecourier: invalid " + e.DataClass + "." + e.Field
}

// Unwrap exposes the shared decoding failure.
func (e *InvalidResponseFieldError) Unwrap() error {
	return &UnexpectedResponseError{Message: e.Message, Response: e.Response, Err: e.Err}
}

// NetworkError describes an unsuccessful attempt to exchange a complete response.
type NetworkError struct {
	// Message describes the failure without quoting request data.
	Message string
	// Err is the underlying cause, if available.
	Err error
}

// Error returns a safe description of the network failure.
func (e *NetworkError) Error() string { return "ecourier: " + e.Message }

// Unwrap returns the underlying network error.
func (e *NetworkError) Unwrap() error { return e.Err }
