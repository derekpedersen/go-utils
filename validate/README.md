# validate
Lightweight input validation helpers with aggregated field-level errors.

## Purpose
Use this package to validate request or config fields and collect all validation failures in a single error.

## Main APIs
| Name | Description / Usage |
| --- | --- |
| [New](validate_test.go#L11) | Creates a new validation error accumulator. |
| [Errors.Add / Errors.Addf / Errors.Err / Errors.HasErrors](validate_test.go#L62) | Adds field errors and exposes aggregated validation state. |
| [Required](validate_test.go#L11) | Ensures a string field is non-empty after trimming whitespace. |
| [MinLength / MaxLength](validate_test.go#L11) | Enforces minimum and maximum string length rules. |
| [Enum](validate_test.go#L25) | Enforces membership in an allowed value set. |
| [Matches](validate_test.go#L33) | Enforces a regular expression pattern on a field value. |

## Links
- [Back to package table](../README.md#packages)
