# validate
Lightweight input validation helpers with aggregated field-level errors.

## Purpose
Use this package to validate request or config fields and collect all validation failures in a single error.

## Main APIs
- New
- Errors.Add / Errors.Addf / Errors.Err / Errors.HasErrors
- Required
- MinLength / MaxLength
- Enum
- Matches

## Example
```go
v := validate.New()
validate.Required("email", email, v)
if err := v.Err(); err != nil {
	return err
}
```

## Links
- [Back to package table](../README.md#packages)
