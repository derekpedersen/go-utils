package validate_test

import (
	"errors"
	"regexp/syntax"
	"testing"

	"github.com/derekpedersen/go-utils/validate"
)

func TestRequiredAndLengthValidators(t *testing.T) {
	validation := validate.New()
	validate.Required("name", "", validation)
	validate.MinLength("password", "abc", 8, validation)
	validate.MaxLength("alias", "abcdef", 4, validation)

	if !validation.HasErrors() {
		t.Fatal("expected validation errors")
	}
	if len(validation.Fields) != 3 {
		t.Fatalf("got %d errors", len(validation.Fields))
	}
}

func TestEnum(t *testing.T) {
	validation := validate.New()
	validate.Enum("env", "qa", []string{"dev", "staging", "prod"}, validation)
	if len(validation.Fields) != 1 {
		t.Fatalf("got %d errors", len(validation.Fields))
	}
}

func TestMatches(t *testing.T) {
	validation := validate.New()
	if err := validate.Matches("email", "not-an-email", `^[^@\s]+@[^@\s]+\.[^@\s]+$`, validation); err != nil {
		t.Fatal(err)
	}
	if len(validation.Fields) != 1 {
		t.Fatalf("got %d errors", len(validation.Fields))
	}
}

func TestMatchesInvalidPattern(t *testing.T) {
	validation := validate.New()
	err := validate.Matches("value", "abc", "(", validation)
	if err == nil {
		t.Fatal("expected regexp compile error")
	}
	var syntaxErr *syntax.Error
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("expected syntax error, got %T", err)
	}
}

func TestErrNilWhenNoErrors(t *testing.T) {
	validation := validate.New()
	if err := validation.Err(); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestErrReturnsAggregatedError(t *testing.T) {
	validation := validate.New()
	validation.Add("name", "is required")
	validation.Add("email", "is invalid")

	err := validation.Err()
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Error() != "name: is required; email: is invalid" {
		t.Fatalf("unexpected message: %q", err.Error())
	}
}
