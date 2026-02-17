package domain

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// Password - Value Object
type Password struct {
	hash string
}

// Create password from plaintext (hash bcrypt)
func NewPassword(plaintext string) (Password, error) {
	if len(plaintext) < 8 {
		return Password{}, errors.New("Password must be at least 8 characters")
	}

	// Cost = 12 (optimal 10-12)
	hash, err := bcrypt.GenerateFromPassword([]byte(plaintext), 12)
	if err != nil {
		return Password{}, err
	}

	return Password{hash: string(hash)}, nil
}

// Create password from already existing hash (form DB)
func FromHash(hash string) Password {
	return Password{hash: hash}
}

// Hash returns bcrypt hash
func (p Password) Hash() string {
	return p.hash
}

// Check the correspondence between plaintext and hash
func (p Password) Compare(plaintext string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(p.hash), []byte(plaintext))
	return err == nil
}
