package retry

import (
	"math/rand"
	"time"
)

// JitterBackoff wraps a backoff strategy and adds random jitter
type JitterBackoff struct {
	BaseBackoff BackoffStrategy
	JitterRange float64
}

// NewJitterBackoff creates a backoff with jitter
// jitterRange is a percentage (0.0 to 1.0) of randomness to add
func NewJitterBackoff(baseBackoff BackoffStrategy, jitterRange float64) *JitterBackoff {
	return &JitterBackoff{
		BaseBackoff: baseBackoff,
		JitterRange: jitterRange,
	}
}

// Next returns the base delay plus random jitter
func (backoff *JitterBackoff) Next(attempt int) time.Duration {
	baseDelay := backoff.BaseBackoff.Next(attempt)

	// Calculate jitter as a random value within the range
	jitterAmount := float64(baseDelay) * backoff.JitterRange
	randomJitter := (rand.Float64() * 2 * jitterAmount) - jitterAmount

	finalDelay := time.Duration(float64(baseDelay) + randomJitter)

	// Ensure delay is not negative
	if finalDelay < 0 {
		return 0
	}

	return finalDelay
}

// FullJitterBackoff applies full jitter (0 to base delay)
type FullJitterBackoff struct {
	BaseBackoff BackoffStrategy
}

// NewFullJitterBackoff creates a backoff with full jitter
func NewFullJitterBackoff(baseBackoff BackoffStrategy) *FullJitterBackoff {
	return &FullJitterBackoff{BaseBackoff: baseBackoff}
}

// Next returns a random delay between 0 and the base delay
func (backoff *FullJitterBackoff) Next(attempt int) time.Duration {
	baseDelay := backoff.BaseBackoff.Next(attempt)
	return time.Duration(rand.Float64() * float64(baseDelay))
}

// EqualJitterBackoff applies equal jitter (half base + random half)
type EqualJitterBackoff struct {
	BaseBackoff BackoffStrategy
}

// NewEqualJitterBackoff creates a backoff with equal jitter
func NewEqualJitterBackoff(baseBackoff BackoffStrategy) *EqualJitterBackoff {
	return &EqualJitterBackoff{BaseBackoff: baseBackoff}
}

// Next returns half the base delay plus a random portion of the other half
func (backoff *EqualJitterBackoff) Next(attempt int) time.Duration {
	baseDelay := backoff.BaseBackoff.Next(attempt)
	halfDelay := float64(baseDelay) / 2
	randomPortion := rand.Float64() * halfDelay

	return time.Duration(halfDelay + randomPortion)
}
