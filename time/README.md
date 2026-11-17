# time
Delay and sleep helpers with context cancellation and jitter ranges.

## Purpose
Use this package for cancellable sleeps and randomized delay windows.

## Main APIs
- SleepContext
- SleepWithJitter
- Delay
- ErrInvalidDelayRange

## Example
```go
err := utime.SleepWithJitter(ctx, 100*time.Millisecond, 500*time.Millisecond)
```

## Links
- [Back to package table](../README.md#packages)
