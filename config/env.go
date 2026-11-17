// Package config provides environment-backed configuration helpers.
package config

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

var ErrMissingRequired = errors.New("config: required environment variable is missing")

type ParseError struct {
	Key   string
	Value string
	Type  string
	Err   error
}

func (e *ParseError) Error() string {
	if e == nil {
		return "config: parse error"
	}
	return fmt.Sprintf("config: failed to parse %s as %s", e.Key, e.Type)
}

func (e *ParseError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func String(key, defaultValue string) string {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return defaultValue
	}
	return value
}

func RequiredString(key string) (string, error) {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("%w: %s", ErrMissingRequired, key)
	}
	return value, nil
}

func Int(key string, defaultValue int) (int, error) {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, &ParseError{Key: key, Value: value, Type: "int", Err: err}
	}
	return parsed, nil
}

func RequiredInt(key string) (int, error) {
	value, err := RequiredString(key)
	if err != nil {
		return 0, err
	}
	parsed, parseErr := strconv.Atoi(strings.TrimSpace(value))
	if parseErr != nil {
		return 0, &ParseError{Key: key, Value: value, Type: "int", Err: parseErr}
	}
	return parsed, nil
}

func Bool(key string, defaultValue bool) (bool, error) {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(value))
	if err != nil {
		return false, &ParseError{Key: key, Value: value, Type: "bool", Err: err}
	}
	return parsed, nil
}

func RequiredBool(key string) (bool, error) {
	value, err := RequiredString(key)
	if err != nil {
		return false, err
	}
	parsed, parseErr := strconv.ParseBool(strings.TrimSpace(value))
	if parseErr != nil {
		return false, &ParseError{Key: key, Value: value, Type: "bool", Err: parseErr}
	}
	return parsed, nil
}

func Duration(key string, defaultValue time.Duration) (time.Duration, error) {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return defaultValue, nil
	}
	parsed, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil {
		return 0, &ParseError{Key: key, Value: value, Type: "duration", Err: err}
	}
	return parsed, nil
}

func RequiredDuration(key string) (time.Duration, error) {
	value, err := RequiredString(key)
	if err != nil {
		return 0, err
	}
	parsed, parseErr := time.ParseDuration(strings.TrimSpace(value))
	if parseErr != nil {
		return 0, &ParseError{Key: key, Value: value, Type: "duration", Err: parseErr}
	}
	return parsed, nil
}

func KeysWithPrefix(prefix string) []string {
	env := os.Environ()
	keys := make([]string, 0)
	for _, entry := range env {
		pair := strings.SplitN(entry, "=", 2)
		if len(pair) != 2 {
			continue
		}
		if strings.HasPrefix(pair[0], prefix) {
			keys = append(keys, pair[0])
		}
	}
	sort.Strings(keys)
	return keys
}

func ValuesWithPrefix(prefix string) map[string]string {
	result := make(map[string]string)
	for _, key := range KeysWithPrefix(prefix) {
		result[strings.TrimPrefix(key, prefix)] = os.Getenv(key)
	}
	return result
}
