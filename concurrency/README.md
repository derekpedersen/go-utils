# concurrency
Context-aware task execution helpers with bounded workers and aggregated errors.

## Purpose
Use this package to execute task batches with controlled parallelism, cancellation support, and optional fail-fast behavior.

## Main APIs
| Name | Description / Usage |
| --- | --- |
| [type Task func(context.Context) error](pool_test.go#L13) | Defines a cancellable unit of work executed by the pool. |
| [type RunConfig](pool_test.go#L13) | Configures worker count and fail-fast behavior. |
| [Run(ctx, tasks, config)](pool_test.go#L13) | Executes tasks with bounded concurrency and aggregated errors. |
| [type MultiError](pool_test.go#L30) | Represents multiple task failures from one run. |

## Links
- [Back to package table](../README.md#packages)
