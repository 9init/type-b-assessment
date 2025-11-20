package validator_test

import (
	"testing"

	"type-b-assessment/src/internal/validator"
)

func TestValidateName_Valid(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "simple name",
			input: "Alice",
		},
		{
			name:  "lowercase name",
			input: "alice",
		},
		{
			name:  "name with hyphen",
			input: "Ann-Marie",
		},
		{
			name:  "single character",
			input: "A",
		},
		{
			name:  "name with spaces",
			input: "Mary Jane",
		},
		{
			name:  "name with leading space",
			input: " Alice",
		},
		{
			name:  "name with trailing space",
			input: "Alice ",
		},
	}

	v := validator.NewNameValidator()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.ValidateName(tt.input)
			if err != nil {
				t.Errorf("expected no error for input %q, got: %v", tt.input, err)
			}
		})
	}
}

func TestValidateName_Invalid(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty string",
			input: "",
		},
		{
			name:  "single space",
			input: " ",
		},
		{
			name:  "multiple spaces",
			input: "   ",
		},
		{
			name:  "tab character",
			input: "\t",
		},
		{
			name:  "newline character",
			input: "\n",
		},
		{
			name:  "mixed whitespace",
			input: " \t\n ",
		},
	}

	v := validator.NewNameValidator()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.ValidateName(tt.input)
			if err == nil {
				t.Errorf("expected error for input %q, got none", tt.input)
			}
			if err.Error() != "Invalid Input" {
				t.Errorf("expected error message %q, got %q", "Invalid Input", err.Error())
			}
		})
	}
}
