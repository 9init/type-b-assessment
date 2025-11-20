package service

import (
	"errors"
	"unicode"

	"type-b-assessment/src/internal/validator"
)

type GreetingService interface {
	GenerateGreeting(name string) (string, error)
}

type greetingService struct {
	validator validator.NameValidator
}

func NewGreetingService() GreetingService {
	return &greetingService{
		validator: validator.NewNameValidator(),
	}
}

// GenerateGreeting generates a greeting message based on the provided name
//
// Returns an error if the name is invalid or starts with a letter in the second half of the alphabet.
func (s *greetingService) GenerateGreeting(name string) (string, error) {
	if err := s.validator.ValidateName(name); err != nil {
		return "", err
	}

	firstChar := rune(name[0])
	if !isFirstHalfAlphabet(firstChar) {
		return "", errors.New("Invalid Input")
	}

	return "Hello " + name, nil
}

func isFirstHalfAlphabet(r rune) bool {
	upper := unicode.ToUpper(r)
	return unicode.IsLetter(r) && upper >= 'A' && upper <= 'M'
}
