# go-utils
Small, independent Go utility packages for common application tasks.

Requires Go 1.27 or newer.

The repository intentionally uses AWS SDK v1 for compatibility with the existing package API; a broader v2 migration would be a breaking change and should be handled separately.

## Packages

| Package | Description | README |
| --- | --- | --- |
| aws | AWS session, S3 download, and DynamoDB batch-write helpers. | [aws/README.md](aws/README.md) |
| bufio | Buffered stdin reader helpers for line-based input. | [bufio/README.md](bufio/README.md) |
| byte | Gob-based serialization compatibility helpers. | [byte/README.md](byte/README.md) |
| concurrency | Context-aware worker execution with optional fail-fast behavior. | [concurrency/README.md](concurrency/README.md) |
| config | Typed environment variable parsing with defaults and required checks. | [config/README.md](config/README.md) |
| csv | CSV read/write helpers with options and header support. | [csv/README.md](csv/README.md) |
| digest | SHA-256 and SHA-512 helpers for bytes, readers, and files. | [digest/README.md](digest/README.md) |
| file | File utilities for atomic writes, copying, line counting, and gzip extraction. | [file/README.md](file/README.md) |
| http | HTTP request, JSON, download, and health-check helpers. | [http/README.md](http/README.md) |
| math | Random string and byte generation helpers. | [math/README.md](math/README.md) |
| memory | Runtime memory statistics and structured log fields. | [memory/README.md](memory/README.md) |
| retry | Context-aware retry engine with backoff and jitter strategies. | [retry/README.md](retry/README.md) |
| time | Context-aware sleep and jittered delay helpers. | [time/README.md](time/README.md) |
| validate | Lightweight field validation and aggregated validation errors. | [validate/README.md](validate/README.md) |

## Examples

```go
err := retry.Do(ctx, retry.Config{
	MaxAttempts: 3,
	InitialDelay: 100 * time.Millisecond,
	MaxDelay: 2 * time.Second,
}, operation)
```

```go
checksum := digest.SHA256([]byte("payload"))
randomValue, err := math.RandomString(16)
```

```go
timeout, err := config.Duration("HTTP_TIMEOUT", 5*time.Second)
if err != nil {
	return err
}
```

I/O and HTTP helpers return operational errors to the caller. HTTP responses outside the 2xx range return a `*http.ResponseError` containing the status code and response body. The legacy `byte.Hash` and `math.Random` functions remain available for compatibility.

