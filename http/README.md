# http
HTTP utility helpers for requests, downloads, JSON payloads, retries, and health endpoints.

## Purpose
Use this package to perform HTTP calls with shared status handling, download helpers, JSON request flows, and retry composition.

## Main APIs
| Name | Description / Usage |
| --- | --- |
| [HttpRequest and contextual/client variants](http_request_test.go#L15) | Executes HTTP requests with shared response/status handling. |
| [DownloadFile / DownloadToFile](download_file_test.go#L15) | Downloads responses and persists content to disk. |
| [JSONRequest and contextual/client variants](json_request_test.go#L16) | Sends JSON requests and unmarshals JSON responses. |
| [HttpRequestWithRetry](json_request_test.go#L68) | Retries HTTP operations using retry.Config behavior. |
| [IsSuccessStatus / IsRetryableStatus / ShouldRetryHTTPError](http_request_test.go#L84) | Status and error classification helpers for request handling. |
| [NewHealthService / NewHealthAPIController](health_check_test.go#L20) | Creates ready/alive/healthy message services and handlers. |

## Links
- [Back to package table](../README.md#packages)
