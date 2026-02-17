package usecase

//import (
//	"context"
//	"errors"
//	"github.com/ph0nkich/ecommerce-backend/user-service/internal/domain"
//	"github.com/ph0nkich/ecommerce-backend/user-service/internal/repository"
//)

// RegisterUserInput - Data Tranfser Object for input data
type RegisterUserInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	FullName string `json:"full_name" binding:""`
}
