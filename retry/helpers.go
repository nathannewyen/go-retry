package retry

import (
	"net"
	"strings"
)

// IsNetworkError checks if an error is a network-related error
func IsNetworkError(err error) bool {
	if err == nil {
		return false
	}

	// Check for net.Error interface
	if _, ok := err.(net.Error); ok {
		return true
	}

	// Check common network error strings
	errorMessage := err.Error()
	networkErrorKeywords := []string{
		"connection refused",
		"connection reset",
		"no such host",
		"network is unreachable",
		"timeout",
		"temporary failure",
		"i/o timeout",
	}

	for _, keyword := range networkErrorKeywords {
		if strings.Contains(strings.ToLower(errorMessage), keyword) {
			return true
		}
	}

	return false
}

// IsTemporaryError checks if an error implements the Temporary interface
func IsTemporaryError(err error) bool {
	type temporary interface {
		Temporary() bool
	}

	tempErr, ok := err.(temporary)
	return ok && tempErr.Temporary()
}

// IsTimeoutError checks if an error is a timeout error
func IsTimeoutError(err error) bool {
	type timeout interface {
		Timeout() bool
	}

	timeoutErr, ok := err.(timeout)
	return ok && timeoutErr.Timeout()
}

// RetryIfNetwork is a helper that only retries network errors
func RetryIfNetwork(err error) bool {
	return IsNetworkError(err)
}

// RetryIfTemporary is a helper that only retries temporary errors
func RetryIfTemporary(err error) bool {
	return IsTemporaryError(err)
}

// RetryIfTimeout is a helper that only retries timeout errors
func RetryIfTimeout(err error) bool {
	return IsTimeoutError(err)
}
