# retry
Context-aware retry engine with configurable backoff, jitter, and retry predicates.

## Purpose
Use this package to run operations with retries, backoff control, and context cancellation support.

## Main APIs
- Do
- Config
- Immediate / Exponential
- NoJitter / FullJitter / DecorrelatedJitter

## Example
```go
err := retry.Do(ctx, retry.Exponential(3, 100*time.Millisecond, 2*time.Second), operation)
```

## Links
- [Back to package table](../README.md#packages)
