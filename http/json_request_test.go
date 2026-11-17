package http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	uh "github.com/derekpedersen/go-utils/http"
	"github.com/derekpedersen/go-utils/retry"
)

func TestJSONRequest(t *testing.T) {
	type requestPayload struct {
		Name string `json:"name"`
	}
	type responsePayload struct {
		Status string `json:"status"`
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Fatalf("unexpected content type: %q", got)
		}
		var body requestPayload
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Name != "Ada" {
			t.Fatalf("unexpected body: %+v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer server.Close()

	var response responsePayload
	err := uh.JSONRequest(server.URL, http.MethodPost, nil, requestPayload{Name: "Ada"}, &response)
	if err != nil {
		t.Fatal(err)
	}
	if response.Status != "ok" {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestJSONRequestReturnsResponseError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "invalid", http.StatusBadRequest)
	}))
	defer server.Close()

	err := uh.JSONRequest(server.URL, http.MethodGet, nil, nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if _, ok := err.(*uh.ResponseError); !ok {
		t.Fatalf("expected ResponseError, got %T", err)
	}
}

func TestHttpRequestWithRetryRetriesRetryableStatus(t *testing.T) {
	var attempts int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current := atomic.AddInt32(&attempts, 1)
		if current < 3 {
			http.Error(w, "temporary", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	response, err := uh.HttpRequestWithRetry(context.Background(), http.DefaultClient, retry.Config{
		MaxAttempts:  3,
		InitialDelay: time.Millisecond,
		Sleep:        func(context.Context, time.Duration) error { return nil },
	}, server.URL, http.MethodGet, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if response == nil || *response != "ok" {
		t.Fatalf("unexpected response: %v", response)
	}
	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
}

func TestHttpRequestWithRetryDoesNotRetryNonRetryableStatus(t *testing.T) {
	var attempts int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&attempts, 1)
		http.Error(w, "bad request", http.StatusBadRequest)
	}))
	defer server.Close()

	_, err := uh.HttpRequestWithRetry(context.Background(), http.DefaultClient, retry.Config{
		MaxAttempts:  3,
		InitialDelay: time.Millisecond,
		Sleep:        func(context.Context, time.Duration) error { return nil },
	}, server.URL, http.MethodGet, nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if attempts != 1 {
		t.Fatalf("expected 1 attempt, got %d", attempts)
	}
}
