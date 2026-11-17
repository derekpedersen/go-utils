# concurrency
Context-aware task execution helpers with bounded workers and aggregated errors.

## Purpose
Use this package to execute task batches with controlled parallelism, cancellation support, and optional fail-fast behavior.

## Main APIs
- type Task func(context.Context) error
- type RunConfig
- Run(ctx, tasks, config)
- type MultiError

## Example
```go
tasks := []concurrency.Task{
	func(context.Context) error { return nil },
	func(context.Context) error { return nil },
}
err := concurrency.Run(context.Background(), tasks, concurrency.RunConfig{Workers: 2})
```

## Links
- [Back to package table](../README.md#packages)
