# byte
Gob-based compatibility helpers for converting values into byte slices and hex strings.

## Purpose
Use this package when you need deterministic gob serialization output for compatibility workflows.

## Main APIs
| Name | Description / Usage |
| --- | --- |
| [Hash(value)](hash_test.go#L30) | Encodes a value using gob and returns bytes, swallowing encode errors for compatibility. |
| [HashWithError(value)](hash_test.go#L13) | Encodes a value using gob and returns bytes plus encode error details. |
| [HashString(value)](hash_test.go#L37) | Encodes a value and returns a hex string representation. |

## Links
- [Back to package table](../README.md#packages)
