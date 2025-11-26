package retry

import (
	"fmt"
	"strings"
)

// RetryError wraps the last error with retry attempt information
type RetryError struct {
	LastError   error
	Attempts    int
	TotalErrors []error
}

// Error returns the error message
func (retryError *RetryError) Error() string {
	return fmt.Sprintf("retry failed after %d attempts: %v", retryError.Attempts, retryError.LastError)
}

// Unwrap returns the underlying error
func (retryError *RetryError) Unwrap() error {
	return retryError.LastError
}

// AllErrors returns a formatted string of all errors encountered
func (retryError *RetryError) AllErrors() string {
	errorMessages := make([]string, len(retryError.TotalErrors))
	for i, err := range retryError.TotalErrors {
		errorMessages[i] = fmt.Sprintf("attempt %d: %v", i+1, err)
	}
	return strings.Join(errorMessages, "; ")
}

// PermanentError indicates an error that should not be retried
type PermanentError struct {
	Err error
}

// NewPermanentError creates a permanent error wrapper
func NewPermanentError(err error) *PermanentError {
	return &PermanentError{Err: err}
}

// Error returns the error message
func (permanentError *PermanentError) Error() string {
	return permanentError.Err.Error()
}

// Unwrap returns the underlying error
func (permanentError *PermanentError) Unwrap() error {
	return permanentError.Err
}

// IsPermanent checks if an error is a PermanentError
func IsPermanent(err error) bool {
	_, ok := err.(*PermanentError)
	return ok
}

// RetryIfNotPermanent is a helper function for RetryIf option
func RetryIfNotPermanent(err error) bool {
	return !IsPermanent(err)
}
