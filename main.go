package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/nathannewyen/go-retry/retry"
)

func main() {
	// Example 1: Simple retry with default options
	fmt.Println("Example 1: Simple retry")
	attemptCount := 0
	err := retry.Do(func() error {
		attemptCount++
		fmt.Printf("  Attempt %d\n", attemptCount)
		if attemptCount < 3 {
			return errors.New("temporary error")
		}
		return nil
	})
	fmt.Printf("  Result: %v\n\n", err)

	// Example 2: Retry with exponential backoff
	fmt.Println("Example 2: Exponential backoff")
	backoff := retry.NewExponentialBackoff(100*time.Millisecond, 2*time.Second)
	options := retry.NewOptions(
		retry.WithMaxAttempts(5),
		retry.WithBackoff(backoff),
		retry.WithOnRetry(func(attempt int, err error) {
			fmt.Printf("  Retry %d: %v\n", attempt+1, err)
		}),
	)

	attemptCount = 0
	retry.DoWithOptions(func() error {
		attemptCount++
		if attemptCount < 3 {
			return errors.New("still failing")
		}
		return nil
	}, options)
	fmt.Println()

	// Example 3: Retry with context timeout
	fmt.Println("Example 3: Context with timeout")
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	err = retry.DoWithContext(ctx, func() error {
		return errors.New("always fails")
	})
	fmt.Printf("  Result: %v\n\n", err)

	// Example 4: Retry returning data
	fmt.Println("Example 4: Retry with data")
	fetchAttempt := 0
	data, err := retry.DoWithData(func() (string, error) {
		fetchAttempt++
		if fetchAttempt < 2 {
			return "", errors.New("fetch failed")
		}
		return "success data", nil
	})
	fmt.Printf("  Data: %s, Error: %v\n", data, err)
}
