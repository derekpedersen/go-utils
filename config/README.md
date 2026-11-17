# config
Environment-backed configuration helpers with typed parsing and required-key validation.

## Purpose
Use this package to load and validate environment variables with typed parsing and clear error behavior.

## Main APIs
- String / RequiredString
- Int / RequiredInt
- Bool / RequiredBool
- Duration / RequiredDuration
- KeysWithPrefix
- ValuesWithPrefix

## Example
```go
timeout, err := config.Duration("HTTP_TIMEOUT", 5*time.Second)
```

## Links
- [Back to package table](../README.md#packages)
