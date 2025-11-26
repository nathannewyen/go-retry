package retry

import "time"

// Options configures retry behavior
type Options struct {
	MaxAttempts int
	Backoff     BackoffStrategy
	RetryIf     func(error) bool
	OnRetry     func(attempt int, err error)
}

// DefaultOptions returns sensible default retry options
func DefaultOptions() Options {
	return Options{
		MaxAttempts: 3,
		Backoff:     NewConstantBackoff(1 * time.Second),
		RetryIf:     nil,
		OnRetry:     nil,
	}
}

// WithMaxAttempts sets the maximum number of attempts
func WithMaxAttempts(maxAttempts int) func(*Options) {
	return func(options *Options) {
		options.MaxAttempts = maxAttempts
	}
}

// WithBackoff sets the backoff strategy
func WithBackoff(backoff BackoffStrategy) func(*Options) {
	return func(options *Options) {
		options.Backoff = backoff
	}
}

// WithRetryIf sets a function to determine if an error should be retried
func WithRetryIf(retryIf func(error) bool) func(*Options) {
	return func(options *Options) {
		options.RetryIf = retryIf
	}
}

// WithOnRetry sets a callback function called on each retry
func WithOnRetry(onRetry func(attempt int, err error)) func(*Options) {
	return func(options *Options) {
		options.OnRetry = onRetry
	}
}

// NewOptions creates options from functional options
func NewOptions(opts ...func(*Options)) Options {
	options := DefaultOptions()
	for _, opt := range opts {
		opt(&options)
	}
	return options
}
