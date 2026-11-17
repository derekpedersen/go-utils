package config_test

import (
	"errors"
	"testing"
	"time"

	"github.com/derekpedersen/go-utils/config"
)

func TestStringUsesDefaultWhenMissing(t *testing.T) {
	t.Setenv("GO_UTILS_CONFIG_STRING", "")
	if got := config.String("GO_UTILS_CONFIG_STRING", "fallback"); got != "fallback" {
		t.Fatalf("got %q, want fallback", got)
	}
}

func TestRequiredString(t *testing.T) {
	t.Setenv("GO_UTILS_CONFIG_REQUIRED", "value")
	got, err := config.RequiredString("GO_UTILS_CONFIG_REQUIRED")
	if err != nil {
		t.Fatal(err)
	}
	if got != "value" {
		t.Fatalf("got %q, want value", got)
	}
}

func TestRequiredStringMissing(t *testing.T) {
	_, err := config.RequiredString("GO_UTILS_CONFIG_REQUIRED_MISSING")
	if !errors.Is(err, config.ErrMissingRequired) {
		t.Fatalf("got %v", err)
	}
}

func TestIntParsesValue(t *testing.T) {
	t.Setenv("GO_UTILS_CONFIG_INT", "42")
	got, err := config.Int("GO_UTILS_CONFIG_INT", 7)
	if err != nil {
		t.Fatal(err)
	}
	if got != 42 {
		t.Fatalf("got %d, want 42", got)
	}
}

func TestIntUsesDefault(t *testing.T) {
	got, err := config.Int("GO_UTILS_CONFIG_INT_DEFAULT", 7)
	if err != nil {
		t.Fatal(err)
	}
	if got != 7 {
		t.Fatalf("got %d, want 7", got)
	}
}

func TestIntInvalid(t *testing.T) {
	t.Setenv("GO_UTILS_CONFIG_INT_BAD", "abc")
	_, err := config.Int("GO_UTILS_CONFIG_INT_BAD", 7)
	var parseErr *config.ParseError
	if !errors.As(err, &parseErr) {
		t.Fatalf("expected ParseError, got %v", err)
	}
}

func TestBoolParsesValue(t *testing.T) {
	t.Setenv("GO_UTILS_CONFIG_BOOL", "true")
	got, err := config.Bool("GO_UTILS_CONFIG_BOOL", false)
	if err != nil {
		t.Fatal(err)
	}
	if !got {
		t.Fatal("expected true")
	}
}

func TestDurationParsesValue(t *testing.T) {
	t.Setenv("GO_UTILS_CONFIG_DURATION", "150ms")
	got, err := config.Duration("GO_UTILS_CONFIG_DURATION", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if got != 150*time.Millisecond {
		t.Fatalf("got %s, want 150ms", got)
	}
}

func TestRequiredDurationMissing(t *testing.T) {
	_, err := config.RequiredDuration("GO_UTILS_CONFIG_DURATION_MISSING")
	if !errors.Is(err, config.ErrMissingRequired) {
		t.Fatalf("got %v", err)
	}
}

func TestValuesWithPrefix(t *testing.T) {
	t.Setenv("APP_NAME", "go-utils")
	t.Setenv("APP_PORT", "8080")
	t.Setenv("OTHER_KEY", "x")

	values := config.ValuesWithPrefix("APP_")
	if len(values) != 2 {
		t.Fatalf("unexpected values size: %d", len(values))
	}
	if values["NAME"] != "go-utils" {
		t.Fatalf("got NAME=%q", values["NAME"])
	}
	if values["PORT"] != "8080" {
		t.Fatalf("got PORT=%q", values["PORT"])
	}
}
