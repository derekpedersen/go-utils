# config
Environment-backed configuration helpers with typed parsing and required-key validation.

## Purpose
Use this package to load and validate environment variables with typed parsing and clear error behavior.

## Main APIs
| Name | Description / Usage |
| --- | --- |
| [String / RequiredString](env_test.go#L18) | Reads string values with default and required variants. |
| [Int / RequiredInt](env_test.go#L36) | Reads integer values with parsing and required variants. |
| [Bool / RequiredBool](env_test.go#L66) | Reads boolean values with parsing and required variants. |
| [Duration / RequiredDuration](env_test.go#L77) | Reads duration values using Go duration syntax. |
| [KeysWithPrefix](env_test.go#L95) | Lists environment variable keys that match a prefix. |
| [ValuesWithPrefix](env_test.go#L95) | Returns key/value pairs for env vars by prefix (trimmed key names). |

## Links
- [Back to package table](../README.md#packages)
