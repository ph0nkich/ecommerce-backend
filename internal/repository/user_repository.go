package repository

import (
	"context"

	"github.com/ph0nkich/ecommerce-backend/user-service/internal/domain"
)

// UserRepository - interface for data access (DIP)
type UserRepository interface {
	// Save new user
	Create(ctx context.Context, user *domain.User) error

	// Find user by his ID
	FindByID(ctx context.Context, id uint) (*domain.User, error)

	// Find user by email (for login)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)

	// Update existing user
	Update(ctx context.Context, user *domain.User) error

	// Delete user (soft delete - is_active=false)
	Delete(ctx context.Context, id uint) error
}
