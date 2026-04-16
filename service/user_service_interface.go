package service

import (
	"deliver-api/dtos"
	"deliver-api/models"

	"github.com/google/uuid"
)

type UserServiceInterface interface {
	Register(input dtos.RegisterDto) (*models.User, error)
	Login(input dtos.LoginDto) (string, *models.User, error)
	GetUserByID(id uuid.UUID) (*models.User, error)
	UpdateUser(userID uuid.UUID, input dtos.UpdateProfileDto) (*models.User, error)
	ChangePassword(userID uuid.UUID, input dtos.ChangePasswordDto) error
	DeleteUser(userID uuid.UUID) error
	ListUsers(page, limit int, role models.Role) ([]models.User, int64, error)
}
