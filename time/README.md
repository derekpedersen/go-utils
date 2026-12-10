# time
Delay and sleep helpers with context cancellation and jitter ranges.

## Purpose
Use this package for cancellable sleeps and randomized delay windows.

## Main APIs
| Name | Description / Usage |
| --- | --- |
| [SleepContext](delay_helpers_test.go#L12) | Sleeps for a duration while honoring context cancellation. |
| [SleepWithJitter](delay_helpers_test.go#L26) | Sleeps for a randomized delay within min/max bounds. |
| [Delay](delay_test.go#L10) | Legacy helper that applies a default jittered delay window. |
| [ErrInvalidDelayRange](delay_helpers_test.go#L26) | Returned when provided delay bounds are invalid. |

## Links
- [Back to package table](../README.md#packages)
