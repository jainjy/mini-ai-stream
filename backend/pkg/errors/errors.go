package errors

import "errors"

var (
	// ErrConversationNotFound is returned when a conversation is not found.
	ErrConversationNotFound = errors.New("conversation not found")

	// ErrInvalidRequest is returned when the request body is invalid.
	ErrInvalidRequest = errors.New("invalid request")

	// ErrMessageTooLong is returned when the message exceeds the maximum length.
	ErrMessageTooLong = errors.New("message too long")

	// ErrEmptyMessage is returned when the message is empty.
	ErrEmptyMessage = errors.New("message cannot be empty")

	// ErrInvalidPersonality is returned when an invalid personality is provided.
	ErrInvalidPersonality = errors.New("invalid personality")

	// ErrStreamClosed is returned when the stream is closed unexpectedly.
	ErrStreamClosed = errors.New("stream closed")

	// ErrInternalServer is a generic internal server error.
	ErrInternalServer = errors.New("internal server error")
)

// AppError represents an application-level error with an HTTP status code.
type AppError struct {
	Err        error
	StatusCode int
	Message    string
}

// NewAppError creates a new AppError.
func NewAppError(err error, statusCode int, message string) *AppError {
	return &AppError{
		Err:        err,
		StatusCode: statusCode,
		Message:    message,
	}
}

// Error returns the error message.
func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Err.Error()
}

// Unwrap returns the wrapped error.
func (e *AppError) Unwrap() error {
	return e.Err
}
