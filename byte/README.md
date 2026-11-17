# byte
Gob-based compatibility helpers for converting values into byte slices and hex strings.

## Purpose
Use this package when you need deterministic gob serialization output for compatibility workflows.

## Main APIs
- Hash(value)
- HashWithError(value)
- HashString(value)

## Example
```go
encoded, err := ubyte.HashWithError(map[string]int{"one": 1})
```

## Links
- [Back to package table](../README.md#packages)
