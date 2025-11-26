package retry

import (
	"math"
	"time"
)

// BackoffStrategy defines how to calculate delay between retries
type BackoffStrategy interface {
	Next(attempt int) time.Duration
}

// ConstantBackoff returns the same delay for every retry
type ConstantBackoff struct {
	Delay time.Duration
}

// NewConstantBackoff creates a constant backoff strategy
func NewConstantBackoff(delay time.Duration) *ConstantBackoff {
	return &ConstantBackoff{Delay: delay}
}

// Next returns the constant delay
func (backoff *ConstantBackoff) Next(attempt int) time.Duration {
	return backoff.Delay
}

// LinearBackoff increases delay linearly with each attempt
type LinearBackoff struct {
	InitialDelay time.Duration
	Increment    time.Duration
	MaxDelay     time.Duration
}

// NewLinearBackoff creates a linear backoff strategy
func NewLinearBackoff(initialDelay time.Duration, increment time.Duration, maxDelay time.Duration) *LinearBackoff {
	return &LinearBackoff{
		InitialDelay: initialDelay,
		Increment:    increment,
		MaxDelay:     maxDelay,
	}
}

// Next returns linearly increasing delay
func (backoff *LinearBackoff) Next(attempt int) time.Duration {
	delay := backoff.InitialDelay + time.Duration(attempt)*backoff.Increment

	if backoff.MaxDelay > 0 && delay > backoff.MaxDelay {
		return backoff.MaxDelay
	}

	return delay
}

// ExponentialBackoff doubles delay with each attempt
type ExponentialBackoff struct {
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Multiplier   float64
}

// NewExponentialBackoff creates an exponential backoff strategy
func NewExponentialBackoff(initialDelay time.Duration, maxDelay time.Duration) *ExponentialBackoff {
	return &ExponentialBackoff{
		InitialDelay: initialDelay,
		MaxDelay:     maxDelay,
		Multiplier:   2.0,
	}
}

// Next returns exponentially increasing delay
func (backoff *ExponentialBackoff) Next(attempt int) time.Duration {
	multiplier := math.Pow(backoff.Multiplier, float64(attempt))
	delay := time.Duration(float64(backoff.InitialDelay) * multiplier)

	if backoff.MaxDelay > 0 && delay > backoff.MaxDelay {
		return backoff.MaxDelay
	}

	return delay
}
