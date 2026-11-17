# math
Random value generation helpers.

## Purpose
Use this package to generate random strings and random byte slices, including legacy random helpers.

## Main APIs
| Name | Description / Usage |
| --- | --- |
| [RandomString](random_test.go#L10) | Generates a random alphabetic string of a requested length. |
| [RandomBytes](random_test.go#L20) | Generates cryptographically random bytes of a requested length. |
| [Random (legacy compatibility helper)](random_test.go#L27) | Returns a short pseudo-random string for legacy callers. |
| [ErrInvalidLength](random_test.go#L20) | Returned when a negative length is requested. |

## Links
- [Back to package table](../README.md#packages)
