package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	stdhttp "net/http"
	"strings"

	"github.com/derekpedersen/go-utils/retry"
)

func JSONRequest(url, method string, headers map[string][]string, requestBody any, responseBody any) error {
	return JSONRequestWithClientAndContext(stdhttp.DefaultClient, context.Background(), url, method, headers, requestBody, responseBody)
}

func JSONRequestWithContext(ctx context.Context, url, method string, headers map[string][]string, requestBody any, responseBody any) error {
	return JSONRequestWithClientAndContext(stdhttp.DefaultClient, ctx, url, method, headers, requestBody, responseBody)
}

func JSONRequestWithClientAndContext(client *stdhttp.Client, ctx context.Context, url, method string, headers map[string][]string, requestBody any, responseBody any) error {
	headersCopy := cloneHeaders(headers)
	var body io.Reader
	if requestBody != nil {
		encoded, err := json.Marshal(requestBody)
		if err != nil {
			return err
		}
		body = bytes.NewReader(encoded)
		if len(headersCopy["Content-Type"]) == 0 {
			headersCopy["Content-Type"] = []string{"application/json"}
		}
	}

	response, err := HttpRequestWithClientAndContext(client, ctx, url, method, headersCopy, body)
	if err != nil {
		return err
	}
	if responseBody == nil || response == nil || strings.TrimSpace(*response) == "" {
		return nil
	}
	return json.Unmarshal([]byte(*response), responseBody)
}

func IsRetryableStatus(statusCode int) bool {
	return statusCode == stdhttp.StatusTooManyRequests || statusCode >= stdhttp.StatusInternalServerError
}

func ShouldRetryHTTPError(err error) bool {
	var responseErr *ResponseError
	if errors.As(err, &responseErr) {
		return IsRetryableStatus(responseErr.StatusCode)
	}
	return true
}

func HttpRequestWithRetry(ctx context.Context, client *stdhttp.Client, config retry.Config, url, method string, headers map[string][]string, body []byte) (*string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if client == nil {
		client = stdhttp.DefaultClient
	}
	if config.ShouldRetry == nil {
		config.ShouldRetry = ShouldRetryHTTPError
	}

	var response *string
	err := retry.Do(ctx, config, func(operationCtx context.Context) error {
		var reader io.Reader
		if body != nil {
			reader = bytes.NewReader(body)
		}
		localResponse, requestErr := HttpRequestWithClientAndContext(client, operationCtx, url, method, headers, reader)
		response = localResponse
		return requestErr
	})
	return response, err
}

func cloneHeaders(headers map[string][]string) map[string][]string {
	if len(headers) == 0 {
		return map[string][]string{}
	}
	copy := make(map[string][]string, len(headers))
	for key, values := range headers {
		copy[key] = append([]string(nil), values...)
	}
	return copy
}
