package validator

import (
	"errors"
	"strings"
)

type NameValidator interface {
	ValidateName(name string) error
}

type nameValidator struct{}

func NewNameValidator() NameValidator {
	return &nameValidator{}
}

// ValidateName validates that the name is not empty or whitespace only
func (v *nameValidator) ValidateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("Invalid Input")
	}
	return nil
}
