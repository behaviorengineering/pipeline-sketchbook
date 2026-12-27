// Package errs holds the one error type that leaves a package.
package errs

import "fmt"

// Code says what kind of failure happened.
type Code string

// The kinds of failure pipeline-sketchbook reports.
const (
	CodeInvalid     Code = "invalid"     // A file says something that cannot be right.
	CodeUnavailable Code = "unavailable" // A file or port could not be used.
	CodeInternal    Code = "internal"    // A fault in pipeline-sketchbook itself.
)

// Error carries where a failure happened and why.
type Error struct {
	Code    Code
	Op      string
	Message string
	Cause   error
}

// New makes an error with no cause.
func New(code Code, op, message string) *Error {
	return &Error{Code: code, Op: op, Message: message}
}

// Wrap makes an error that keeps its cause.
func Wrap(cause error, code Code, op, message string) *Error {
	return &Error{Code: code, Op: op, Message: message, Cause: cause}
}

func (e *Error) Error() string {
	if e.Cause == nil {
		return e.Message
	}
	return fmt.Sprintf("%s: %v", e.Message, e.Cause)
}

// Unwrap gives errors.Is and errors.As the cause.
func (e *Error) Unwrap() error { return e.Cause }
