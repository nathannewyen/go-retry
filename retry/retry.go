package retry

import (
	"time"
)

// RetryableFunc is a function that can be retried
type RetryableFunc func() error

// Do executes the function with retries using default options
func Do(retryableFunc RetryableFunc) error {
	return DoWithOptions(retryableFunc, DefaultOptions())
}

// DoWithOptions executes the function with retries using custom options
func DoWithOptions(retryableFunc RetryableFunc, options Options) error {
	var lastError error

	for attempt := 0; attempt < options.MaxAttempts; attempt++ {
		err := retryableFunc()
		if err == nil {
			return nil
		}

		lastError = err

		// Check if error is retryable
		if options.RetryIf != nil && !options.RetryIf(err) {
			return err
		}

		// Don't sleep after the last attempt
		if attempt < options.MaxAttempts-1 {
			sleepDuration := options.Backoff.Next(attempt)
			time.Sleep(sleepDuration)
		}
	}

	return lastError
}

// DoWithData executes a function that returns data with retries
func DoWithData[T any](retryableFunc func() (T, error)) (T, error) {
	return DoWithDataAndOptions(retryableFunc, DefaultOptions())
}

// DoWithDataAndOptions executes a function that returns data with custom options
func DoWithDataAndOptions[T any](retryableFunc func() (T, error), options Options) (T, error) {
	var lastError error
	var zeroValue T

	for attempt := 0; attempt < options.MaxAttempts; attempt++ {
		result, err := retryableFunc()
		if err == nil {
			return result, nil
		}

		lastError = err

		if options.RetryIf != nil && !options.RetryIf(err) {
			return zeroValue, err
		}

		if attempt < options.MaxAttempts-1 {
			sleepDuration := options.Backoff.Next(attempt)
			time.Sleep(sleepDuration)
		}
	}

	return zeroValue, lastError
}
