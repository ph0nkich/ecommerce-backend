package postgres

import (
	"context"
	"errors"

	"github.com/ph0nkich/ecommerce-backend/user-service/internal/domain"
	"github.com/ph0nkich/ecommerce-backend/user-service/internal/repository"
	"gorm.io/gorm"
)

// userRepositoryImpl - realization UserRepository for PostgreSQL with GORM
type userRepositoryImpl struct {
	db *gorm.DB
}

// NewUserRepository creates new repository instance (Factory Pattern)
func NewUserRepository(db *gorm.DB) repository.UserRepository {
	return &userRepositoryImpl{db: db}
}

// Create saves user in DB
func (r *userRepositoryImpl) Create(ctx context.Context, user *domain.User) error {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		return err
	}
	return nil
}

// FindByID finds user by ID
func (r *userRepositoryImpl) FindByID(ctx context.Context, id uint) (*domain.User, error) {
	var user domain.User

	// SELECT * FROM users WHERE id = ? LIMIT 1
	// B-tree index on PRIMARY KEY
	if err := r.db.WithContext(ctx).First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

// FindByEmail find user by email
func (r *userRepositoryImpl) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User

	// SELECT * FROM users WHERE email = ? LIMIT 1
	// GORM uses uniqueIndex on Email for fast search
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("User not found")
		}

		return nil, err
	}

	return &user, nil
}

// Update updating user information
func (r *userRepositoryImpl) Update(ctx context.Context, user *domain.User) error {
	// UPDATE users SET full_name=?, role=?, updated_at=? WHERE id=?
	if err := r.db.WithContext(ctx).Save(user).Error; err != nil {
		return err
	}
	return nil
}

// Delete doing soft delete (is_active=false) + saving data for audit log
func (r *userRepositoryImpl) Delete(ctx context.Context, id uint) error {
	// UPDATE users SET is_active = false WHERE id = ?
	if err := r.db.WithContext(ctx).Model(&domain.User{}).Where("id =  ?", id).Update("is_active", false).Error; err != nil {
		return err
	}
	return nil
}
