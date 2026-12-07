package dto

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode"
)

// ValidationError represents an input validation failure with a user-facing message.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

var phoneRegex = regexp.MustCompile(`^\+[1-9]\d{7,14}$`)

// ValidateRegistrationInput validates email format, E.164 phone number
// (country code + length), and password strength (letters, numbers, special chars).
func ValidateRegistrationInput(email, phone, password string) error {
	if err := validateEmail(email); err != nil {
		return err
	}
	if err := validatePhone(phone); err != nil {
		return err
	}
	return validatePassword(password)
}

func validateEmail(email string) error {
	email = strings.TrimSpace(email)
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !strings.Contains(email, ".") {
		return &ValidationError{Message: "invalid email address"}
	}
	return nil
}

func validatePhone(phone string) error {
	if !phoneRegex.MatchString(strings.TrimSpace(phone)) {
		return &ValidationError{Message: "phone number must include country code (e.g. +919876543210) and be 8-15 digits long"}
	}
	return nil
}

func validatePassword(password string) error {
	if len(password) < 8 {
		return &ValidationError{Message: "password must be at least 8 characters long"}
	}

	var hasLetter, hasDigit, hasSpecial bool
	for _, r := range password {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSpecial = true
		}
	}

	if !hasLetter || !hasDigit || !hasSpecial {
		return &ValidationError{Message: "password must include at least one letter, one number, and one special character"}
	}
	return nil
}
