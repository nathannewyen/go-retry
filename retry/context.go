package retry

import (
	"context"
	"time"
)

// DoWithContext executes with retry and respects context cancellation
func DoWithContext(ctx context.Context, retryableFunc RetryableFunc) error {
	return DoWithContextAndOptions(ctx, retryableFunc, DefaultOptions())
}

// DoWithContextAndOptions executes with retry using custom options and context
func DoWithContextAndOptions(ctx context.Context, retryableFunc RetryableFunc, options Options) error {
	var lastError error

	for attempt := 0; attempt < options.MaxAttempts; attempt++ {
		// Check if context is cancelled before attempting
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		err := retryableFunc()
		if err == nil {
			return nil
		}

		lastError = err

		// Call OnRetry callback if set
		if options.OnRetry != nil {
			options.OnRetry(attempt, err)
		}

		// Check if error is retryable
		if options.RetryIf != nil && !options.RetryIf(err) {
			return err
		}

		// Don't sleep after the last attempt
		if attempt < options.MaxAttempts-1 {
			sleepDuration := options.Backoff.Next(attempt)

			// Use select to allow context cancellation during sleep
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(sleepDuration):
			}
		}
	}

	return lastError
}

// DoWithContextAndData executes a data-returning function with context support
func DoWithContextAndData[T any](ctx context.Context, retryableFunc func() (T, error)) (T, error) {
	return DoWithContextDataAndOptions(ctx, retryableFunc, DefaultOptions())
}

// DoWithContextDataAndOptions executes with all options
func DoWithContextDataAndOptions[T any](ctx context.Context, retryableFunc func() (T, error), options Options) (T, error) {
	var lastError error
	var zeroValue T

	for attempt := 0; attempt < options.MaxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return zeroValue, ctx.Err()
		default:
		}

		result, err := retryableFunc()
		if err == nil {
			return result, nil
		}

		lastError = err

		if options.OnRetry != nil {
			options.OnRetry(attempt, err)
		}

		if options.RetryIf != nil && !options.RetryIf(err) {
			return zeroValue, err
		}

		if attempt < options.MaxAttempts-1 {
			sleepDuration := options.Backoff.Next(attempt)

			select {
			case <-ctx.Done():
				return zeroValue, ctx.Err()
			case <-time.After(sleepDuration):
			}
		}
	}

	return zeroValue, lastError
}
