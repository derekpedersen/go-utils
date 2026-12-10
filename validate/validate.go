// Package validate provides lightweight input validation helpers.
package validate

import (
	"fmt"
	"regexp"
	"strings"
)

type FieldError struct {
	Field   string
	Message string
}

type Errors struct {
	Fields []FieldError
}

func New() *Errors {
	return &Errors{Fields: make([]FieldError, 0)}
}

func (e *Errors) Add(field, message string) {
	if e == nil {
		return
	}
	e.Fields = append(e.Fields, FieldError{Field: field, Message: message})
}

func (e *Errors) Addf(field, format string, args ...any) {
	e.Add(field, fmt.Sprintf(format, args...))
}

func (e *Errors) HasErrors() bool {
	return e != nil && len(e.Fields) > 0
}

func (e *Errors) Err() error {
	if e == nil || len(e.Fields) == 0 {
		return nil
	}
	return e
}

func (e *Errors) Error() string {
	if e == nil || len(e.Fields) == 0 {
		return ""
	}
	parts := make([]string, 0, len(e.Fields))
	for _, fieldErr := range e.Fields {
		if strings.TrimSpace(fieldErr.Field) == "" {
			parts = append(parts, fieldErr.Message)
			continue
		}
		parts = append(parts, fmt.Sprintf("%s: %s", fieldErr.Field, fieldErr.Message))
	}
	return strings.Join(parts, "; ")
}

func Required(field, value string, errors *Errors) {
	if strings.TrimSpace(value) == "" {
		errors.Add(field, "is required")
	}
}

func MinLength(field, value string, min int, errors *Errors) {
	if len(value) < min {
		errors.Addf(field, "must be at least %d characters", min)
	}
}

func MaxLength(field, value string, max int, errors *Errors) {
	if len(value) > max {
		errors.Addf(field, "must be at most %d characters", max)
	}
}

func Enum(field, value string, allowed []string, errors *Errors) {
	for _, candidate := range allowed {
		if value == candidate {
			return
		}
	}
	errors.Addf(field, "must be one of: %s", strings.Join(allowed, ", "))
}

func Matches(field, value, pattern string, errors *Errors) error {
	expression, err := regexp.Compile(pattern)
	if err != nil {
		return err
	}
	if !expression.MatchString(value) {
		errors.Addf(field, "must match pattern %q", pattern)
	}
	return nil
}
