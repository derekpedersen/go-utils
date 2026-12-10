# retry
Context-aware retry engine with configurable backoff, jitter, and retry predicates.

## Purpose
Use this package to run operations with retries, backoff control, and context cancellation support.

## Main APIs
| Name | Description / Usage |
| --- | --- |
| [Do](retry_test.go#L12) | Runs an operation with retry, backoff, jitter, and cancellation handling. |
| [Config](retry_test.go#L12) | Controls attempt limits, delay strategy, predicate, and sleep behavior. |
| [Immediate / Exponential](retry_test.go#L96) | Preset configuration helpers for common retry profiles. |
| [NoJitter / FullJitter / DecorrelatedJitter](retry_test.go#L70) | Jitter strategies for backoff delay randomization. |

## Links
- [Back to package table](../README.md#packages)
