package domain

import (
	"errors"
	"time"
)

// User - Aggregate Root (DDD)
type User struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Email        string    `json:"email" gorm:"uniqueIndex;not null"`
	PasswordHash string    `json:"-" gorm:"not null"`
	FullName     string    `json:"full_name" gorm:"size:255"`
	Role         string    `json:"role" gorm:"default:'user'"` // user, admin
	IsActive     bool      `json:"is_active" gorm:"default:true"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (User) TableName() string {
	return "users"
}

// Domain validation
func (u *User) Validate() error {
	if u.Email == "" {
		return errors.New("email is required")
	}
	if u.PasswordHash == "" {
		return errors.New("password hash is required")
	}
	if len(u.FullName) < 2 {
		return errors.New("full name must be at least 2 characters")
	}
	if u.Role != "user" && u.Role != "admin" {
		return errors.New("role must be 'user' or 'admin'")
	}
	return nil
}

// Check if user is admin
func (u *User) IsAdmin() bool {
	return u.Role == "admin"
}
