# http
HTTP utility helpers for requests, downloads, JSON payloads, retries, and health endpoints.

## Purpose
Use this package to perform HTTP calls with shared status handling, download helpers, JSON request flows, and retry composition.

## Main APIs
- HttpRequest and contextual/client variants
- DownloadFile / DownloadToFile
- JSONRequest and contextual/client variants
- HttpRequestWithRetry
- IsSuccessStatus / IsRetryableStatus / ShouldRetryHTTPError
- NewHealthService / NewHealthAPIController

## Example
```go
body, err := uhttp.HttpRequest("https://example.com", "GET", nil)
```

## Links
- [Back to package table](../README.md#packages)
