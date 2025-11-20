package service_test

import (
	"testing"

	"type-b-assessment/src/internal/service"
)

func TestGenerateGreeting_ValidNames(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "name starting with A",
			input:    "Alice",
			expected: "Hello Alice",
		},
		{
			name:     "name starting with B",
			input:    "Bob",
			expected: "Hello Bob",
		},
		{
			name:     "name starting with M",
			input:    "Mary",
			expected: "Hello Mary",
		},
		{
			name:     "name starting with lowercase a",
			input:    "alice",
			expected: "Hello alice",
		},
		{
			name:     "name starting with lowercase m",
			input:    "mike",
			expected: "Hello mike",
		},
		{
			name:     "name starting with C",
			input:    "Charlie",
			expected: "Hello Charlie",
		},
		{
			name:     "name with special characters after first letter",
			input:    "Ann-Marie",
			expected: "Hello Ann-Marie",
		},
		{
			name:     "single character A",
			input:    "A",
			expected: "Hello A",
		},
		{
			name:     "single character M",
			input:    "M",
			expected: "Hello M",
		},
	}

	s := service.NewGreetingService()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := s.GenerateGreeting(tt.input)
			if err != nil {
				t.Errorf("expected no error, got: %v", err)
			}
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestGenerateGreeting_InvalidNames(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectedErr string
	}{
		{
			name:        "name starting with N",
			input:       "Nancy",
			expectedErr: "Invalid Input",
		},
		{
			name:        "name starting with Z",
			input:       "Zane",
			expectedErr: "Invalid Input",
		},
		{
			name:        "name starting with lowercase n",
			input:       "nick",
			expectedErr: "Invalid Input",
		},
		{
			name:        "name starting with lowercase z",
			input:       "zara",
			expectedErr: "Invalid Input",
		},
		{
			name:        "name starting with O",
			input:       "Oscar",
			expectedErr: "Invalid Input",
		},
		{
			name:        "name starting with P",
			input:       "Peter",
			expectedErr: "Invalid Input",
		},
		{
			name:        "name starting with Y",
			input:       "Yolanda",
			expectedErr: "Invalid Input",
		},
		{
			name:        "single character N",
			input:       "N",
			expectedErr: "Invalid Input",
		},
		{
			name:        "single character Z",
			input:       "Z",
			expectedErr: "Invalid Input",
		},
	}

	s := service.NewGreetingService()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := s.GenerateGreeting(tt.input)
			if err == nil {
				t.Errorf("expected error, got none. Result: %q", result)
			}
			if err.Error() != tt.expectedErr {
				t.Errorf("expected error %q, got %q", tt.expectedErr, err.Error())
			}
		})
	}
}

func TestGenerateGreeting_EmptyOrWhitespace(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty string",
			input: "",
		},
		{
			name:  "whitespace only",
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
	}

	s := service.NewGreetingService()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := s.GenerateGreeting(tt.input)
			if err == nil {
				t.Errorf("expected error for input %q, got none. Result: %q", tt.input, result)
			}
			if err.Error() != "Invalid Input" {
				t.Errorf("expected error %q, got %q", "Invalid Input", err.Error())
			}
		})
	}
}

func TestGenerateGreeting_NonAlphabeticStart(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "starts with number",
			input: "123Alice",
		},
		{
			name:  "starts with special character",
			input: "@Alice",
		},
		{
			name:  "starts with underscore",
			input: "_Alice",
		},
		{
			name:  "starts with hyphen",
			input: "-Alice",
		},
	}

	s := service.NewGreetingService()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := s.GenerateGreeting(tt.input)
			if err == nil {
				t.Errorf("expected error for input %q, got none. Result: %q", tt.input, result)
			}
		})
	}
}

func TestGenerateGreeting_EdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		shouldError bool
		expected    string
	}{
		{
			name:        "boundary case - letter M (last valid)",
			input:       "Mike",
			shouldError: false,
			expected:    "Hello Mike",
		},
		{
			name:        "boundary case - letter N (first invalid)",
			input:       "Nancy",
			shouldError: true,
		},
		{
			name:        "boundary case - lowercase m (last valid)",
			input:       "mary",
			shouldError: false,
			expected:    "Hello mary",
		},
		{
			name:        "boundary case - lowercase n (first invalid)",
			input:       "nancy",
			shouldError: true,
		},
		{
			name:        "very long valid name",
			input:       "Aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			shouldError: false,
			expected:    "Hello Aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		},
	}

	s := service.NewGreetingService()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := s.GenerateGreeting(tt.input)
			if tt.shouldError {
				if err == nil {
					t.Errorf("expected error for input %q, got none. Result: %q", tt.input, result)
				}
			} else {
				if err != nil {
					t.Errorf("expected no error for input %q, got: %v", tt.input, err)
				}
				if result != tt.expected {
					t.Errorf("expected %q, got %q", tt.expected, result)
				}
			}
		})
	}
}
