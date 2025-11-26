# go-retry

A flexible retry library for Go with multiple backoff strategies and context support.

## Features

- Multiple backoff strategies (Constant, Linear, Exponential)
- Jitter support to prevent thundering herd
- Context support for cancellation and timeouts
- Generic functions for data-returning operations
- Customizable retry conditions
- Callback hooks for retry events

## Installation

```bash
go get github.com/nathannewyen/go-retry
```

## Usage

### Basic Retry

```go
import "github.com/nathannewyen/go-retry/retry"

err := retry.Do(func() error {
    return someOperation()
})
```

### With Options

```go
options := retry.NewOptions(
    retry.WithMaxAttempts(5),
    retry.WithBackoff(retry.NewExponentialBackoff(100*time.Millisecond, 10*time.Second)),
    retry.WithOnRetry(func(attempt int, err error) {
        log.Printf("Retry %d: %v", attempt, err)
    }),
)

err := retry.DoWithOptions(myFunc, options)
```

### Backoff Strategies

```go
// Constant delay
backoff := retry.NewConstantBackoff(1 * time.Second)

// Linear increase
backoff := retry.NewLinearBackoff(100*time.Millisecond, 100*time.Millisecond, 5*time.Second)

// Exponential (doubles each time)
backoff := retry.NewExponentialBackoff(100*time.Millisecond, 30*time.Second)

// With jitter
backoff := retry.NewJitterBackoff(baseBackoff, 0.3)
```

### With Context

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

err := retry.DoWithContext(ctx, func() error {
    return httpRequest()
})
```

### Returning Data

```go
data, err := retry.DoWithData(func() (MyType, error) {
    return fetchData()
})
```

### Permanent Errors

```go
err := retry.Do(func() error {
    if isFatalError {
        return retry.NewPermanentError(err)
    }
    return err
})
```

## License

MIT
