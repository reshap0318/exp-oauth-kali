package dtos

import (
	"time"

	"github.com/reshap0318/go-boilerplate/internal/models"
)

// LoginRequest represents the login request payload.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// LoginResponse represents the login response payload.
type LoginResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	User         UserDTO `json:"user"`
}

// RefreshTokenRequest represents the refresh token request payload.
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RegisterRequest represents the register request payload.
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required,min=3"`
}

// UserDTO represents user data transfer object.
type UserDTO struct {
	ID           uint                `json:"id"`
	Email        string              `json:"email"`
	Name         string              `json:"name"`
	CreatedAt    time.Time           `json:"created_at"`
	Applications []ApplicationMiniDTO `json:"applications"`
}

// UserMiniDTO represents a lightweight user for nested responses.
type UserMiniDTO struct {
	ID    uint   `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

// ToUserMiniDTO converts User model to UserMiniDTO.
func ToUserMiniDTO(u *models.User) UserMiniDTO {
	return UserMiniDTO{
		ID:    u.ID,
		Email: u.Email,
		Name:  u.Name,
	}
}

// ForgetPasswordRequest represents the forget password request payload.
type ForgetPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ResetPasswordRequest represents the reset password request payload.
type ResetPasswordRequest struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// MessageResponse represents a simple message response.
type MessageResponse struct {
	Message string `json:"message"`
}
