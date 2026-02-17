package domain

import (
	"errors"
	"regexp"
)

// Email - Value Object (DDD)
type Email struct {
	value string
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// Email validation
func NewEmail(email string) (Email, error) {
	if !emailRegex.MatchString(email) {
		return Email{}, errors.New("Invalid email format")
	}
	return Email{value: email}, nil
}

// String format email
func (e Email) String() string {
	return e.value
}
