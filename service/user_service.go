package service

import (
	"deliver-api/dtos"
	"deliver-api/models"
	"deliver-api/repository"
	"deliver-api/utils"
	"errors"
	"fmt"


	"github.com/google/uuid"
)

type UserService struct {
	Repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{Repo: repo}
}

// Register creates a new user with validation
func (s *UserService) Register(input dtos.RegisterDto) (*models.User, error) {
	// Sanitize input
	input.Sanitize()

	// Validate input
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Set default role if not provided
	if input.Role == "" {
		input.Role = string(models.RoleClient)
	}

	// Check for duplicate email
	emailExists, err := s.Repo.EmailExists(input.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check email: %w", err)
	}
	if emailExists {
		return nil, errors.New("email already exists")
	}

	// Check for duplicate phone
	phoneExists, err := s.Repo.PhoneExists(input.Phone)
	if err != nil {
		return nil, fmt.Errorf("failed to check phone: %w", err)
	}
	if phoneExists {
		return nil, errors.New("phone number already exists")
	}

	// Create user model
	user := models.User{
		Name:  input.Name,
		Email: input.Email,
		Phone: input.Phone,
		Role:  models.Role(input.Role),
	}

	// Hash password
	if err := user.HashPassword(input.Password); err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Sanitize user data
	user.Sanitize()

	// Save to database
	if err := s.Repo.Create(&user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &user, nil
}

// Login authenticates a user and returns JWT token
func (s *UserService) Login(input dtos.LoginDto) (string, *models.User, error) {
	// Sanitize input
	input.Sanitize()

	// Validate input
	if err := input.Validate(); err != nil {
		return "", nil, err
	}

	// Find user by email
	user, err := s.Repo.FindByEmail(input.Email)
	if err != nil {
		return "", nil, errors.New("invalid email or password")
	}

	// Check password
	if !user.CheckPassword(input.Password) {
		return "", nil, errors.New("invalid email or password")
	}

	// Generate JWT token
	token, err := utils.GenerateToken(user.ID, string(user.Role))
	if err != nil {
		return "", nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return token, user, nil
}

// GetUserByID retrieves a user by ID
func (s *UserService) GetUserByID(id uuid.UUID) (*models.User, error) {
	user, err := s.Repo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

// UpdateUser updates user profile
func (s *UserService) UpdateUser(userID uuid.UUID, input dtos.UpdateProfileDto) (*models.User, error) {
	// Sanitize input
	input.Sanitize()

	// Validate input
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Find existing user
	user, err := s.Repo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// Check if email is being changed and if new email already exists
	if input.Email != "" && input.Email != user.Email {
		emailExists, err := s.Repo.EmailExists(input.Email)
		if err != nil {
			return nil, fmt.Errorf("failed to check email: %w", err)
		}
		if emailExists {
			return nil, errors.New("email already exists")
		}
		user.Email = input.Email
	}

	// Check if phone is being changed and if new phone already exists
	if input.Phone != "" && input.Phone != user.Phone {
		phoneExists, err := s.Repo.PhoneExists(input.Phone)
		if err != nil {
			return nil, fmt.Errorf("failed to check phone: %w", err)
		}
		if phoneExists {
			return nil, errors.New("phone number already exists")
		}
		user.Phone = input.Phone
	}

	// Update name if provided
	if input.Name != "" {
		user.Name = input.Name
	}

	// Sanitize user data
	user.Sanitize()

	// Save changes
	if err := s.Repo.Update(user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

// ChangePassword updates user password
func (s *UserService) ChangePassword(userID uuid.UUID, input dtos.ChangePasswordDto) error {
	// Validate input
	if err := input.Validate(); err != nil {
		return err
	}

	// Find user
	user, err := s.Repo.FindByID(userID)
	if err != nil {
		return errors.New("user not found")
	}

	// Verify current password
	if !user.CheckPassword(input.CurrentPassword) {
		return errors.New("current password is incorrect")
	}

	// Hash new password
	var hashedPassword string
	hash, err := utils.HashPassword(input.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	hashedPassword = hash

	// Update password
	if err := s.Repo.UpdatePassword(userID, hashedPassword); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

// DeleteUser soft deletes a user
func (s *UserService) DeleteUser(userID uuid.UUID) error {
	user, err := s.Repo.FindByID(userID)
	if err != nil {
		return errors.New("user not found")
	}

	// Prevent self-deletion check can be added here if needed
	if err := s.Repo.Delete(user.ID); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

// ListUsers returns paginated list of users
func (s *UserService) ListUsers(page, limit int, role models.Role) ([]models.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	users, total, err := s.Repo.List(page, limit, role)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list users: %w", err)
	}

	return users, total, nil
}
