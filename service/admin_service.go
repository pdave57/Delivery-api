package service

import (
	"deliver-api/dtos"
	"deliver-api/models"
	"deliver-api/repository"
	"errors"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// ─── Input types ──────────────────────────────────────────────────────────────

type UpdateProfileInput struct {
	Name     string `json:"name"`
	Email    string `json:"email" validate:"omitempty,email"`
	Password string `json:"password" validate:"omitempty,min=6"`
}

type ListOrdersFilter struct {
	Page   int
	Limit  int
	Status string
}

type ListUsersFilter struct {
	Page  int
	Limit int
	Role  string
}

type ListRidersFilter struct {
	Page   int
	Limit  int
	Status string
}

// ─── Paginated responses ──────────────────────────────────────────────────────

type PaginatedOrders struct {
	Data  []models.Order `json:"data"`
	Total int64          `json:"total"`
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
}

type PaginatedUsers struct {
	Data  []models.User `json:"data"`
	Total int64         `json:"total"`
	Page  int           `json:"page"`
	Limit int           `json:"limit"`
}

type PaginatedUsersWithPhotos struct {
	Data  []models.SafeUserResponse `json:"data"`
	Total int64                     `json:"total"`
	Page  int                       `json:"page"`
	Limit int                       `json:"limit"`
}

type PaginatedRiders struct {
	Data  []models.Rider `json:"data"`
	Total int64          `json:"total"`
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
}

// ─── Service interface ────────────────────────────────────────────────────────

type AdminService interface {
	// Orders
	ListAllOrders(f ListOrdersFilter) (*PaginatedOrders, error)
	CancelOrder(orderID uuid.UUID) error

	// Users
	ListAllUsers(f ListUsersFilter) (*PaginatedUsersWithPhotos, error)
	GetUser(userID uuid.UUID) (*models.SafeUserResponse, error)
	DeleteUser(userID uuid.UUID) error

	// Riders
	ListAllRiders(f ListRidersFilter) (*PaginatedRiders, error)
	GetRider(riderID uuid.UUID) (*models.Rider, error)
	DeleteRider(riderID uuid.UUID) error

	// Profile (used by any authenticated user)
	UpdateProfile(userID uuid.UUID, input UpdateProfileInput) (*models.SafeUserResponse, error)
	GetProfileByRole(userID uuid.UUID, role models.Role) (any, error)
}

type adminService struct {
	repo repository.AdminRepository
}

func NewAdminService(repo repository.AdminRepository) AdminService {
	return &adminService{repo: repo}
}

func clamp(val, min, max int) int {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}

// ─── Orders ───────────────────────────────────────────────────────────────────

func (s *adminService) ListAllOrders(f ListOrdersFilter) (*PaginatedOrders, error) {
	f.Page = clamp(f.Page, 1, 1000)
	f.Limit = clamp(f.Limit, 1, 100)

	orders, total, err := s.repo.FindAllOrders(f.Page, f.Limit, f.Status)
	if err != nil {
		return nil, err
	}
	return &PaginatedOrders{Data: orders, Total: total, Page: f.Page, Limit: f.Limit}, nil
}

func (s *adminService) CancelOrder(orderID uuid.UUID) error {
	return s.repo.CancelOrder(orderID)
}

// ─── Users ────────────────────────────────────────────────────────────────────

func (s *adminService) ListAllUsers(f ListUsersFilter) (*PaginatedUsersWithPhotos, error) {
	f.Page = clamp(f.Page, 1, 1000)
	f.Limit = clamp(f.Limit, 1, 100)

	users, total, err := s.repo.FindAllUsers(f.Page, f.Limit, f.Role)
	if err != nil {
		return nil, err
	}
	
	// Convert to SafeUserResponse with photos
	usersWithPhotos := make([]models.SafeUserResponse, len(users))
	for i, user := range users {
		var userImage *models.UserImage
		if len(user.UserImage) > 0 {
			userImage = &user.UserImage[0]
		}
		usersWithPhotos[i] = user.ToSafeResponseWithPhoto(userImage)
	}
	
	return &PaginatedUsersWithPhotos{Data: usersWithPhotos, Total: total, Page: f.Page, Limit: f.Limit}, nil
}

func (s *adminService) GetUser(userID uuid.UUID) (*models.SafeUserResponse, error) {
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}
	
	// Extract UserImage if preloaded
	var userImage *models.UserImage
	if len(user.UserImage) > 0 {
		userImage = &user.UserImage[0]
	}
	
	safeResp := user.ToSafeResponseWithPhoto(userImage)
	return &safeResp, nil
}

func (s *adminService) DeleteUser(userID uuid.UUID) error {
	return s.repo.DeleteUser(userID)
}

// ─── Riders ───────────────────────────────────────────────────────────────────

func (s *adminService) ListAllRiders(f ListRidersFilter) (*PaginatedRiders, error) {
	f.Page = clamp(f.Page, 1, 1000)
	f.Limit = clamp(f.Limit, 1, 100)

	riders, total, err := s.repo.FindAllRiders(f.Page, f.Limit, f.Status)
	if err != nil {
		return nil, err
	}
	return &PaginatedRiders{Data: riders, Total: total, Page: f.Page, Limit: f.Limit}, nil
}

func (s *adminService) GetRider(riderID uuid.UUID) (*models.Rider, error) {
	rider, err := s.repo.FindRiderByID(riderID)
	if err != nil {
		return nil, err
	}
	if rider == nil {
		return nil, errors.New("rider not found")
	}
	return rider, nil
}

func (s *adminService) DeleteRider(riderID uuid.UUID) error {
	return s.repo.DeleteRider(riderID)
}

// ─── Profile ──────────────────────────────────────────────────────────────────

func (s *adminService) UpdateProfile(userID uuid.UUID, input UpdateProfileInput) (*models.SafeUserResponse, error) {
	updates := make(map[string]interface{})

	if input.Name != "" {
		updates["name"] = input.Name
	}
	if input.Email != "" {
		updates["email"] = input.Email
	}
	if input.Password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, errors.New("failed to hash password")
		}
		updates["password"] = string(hashed)
	}

	if len(updates) == 0 {
		return nil, errors.New("no fields to update")
	}

	user, err := s.repo.UpdateUser(userID, updates)
	if err != nil {
		return nil, err
	}
	
	// Get the user's photo if exists
	var userImage *models.UserImage
	if len(user.UserImage) > 0 {
		userImage = &user.UserImage[0]
	}

	safeResp := user.ToSafeResponseWithPhoto(userImage)
	return &safeResp, nil
}

// ─── Role-based Profile ───────────────────────────────────────────────────────

func (s *adminService) GetProfileByRole(userID uuid.UUID, role models.Role) (any, error) {
	// Admin role is not allowed to access this endpoint
	if role == models.RoleAdmin {
		return nil, errors.New("admin role is not allowed to access role-based profiles")
	}

	// Fetch user with photo
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	// Verify the user's role matches the requested role
	if user.Role != role {
		return nil, errors.New("role mismatch: user does not have the specified role")
	}

	// Extract photo if exists
	var userImage *models.UserImage
	if len(user.UserImage) > 0 {
		userImage = &user.UserImage[0]
	}

	// Return role-specific profile
	switch role {
	case models.RoleClient:
		return &dtos.ClientProfileResponse{
			ID:           user.ID,
			Name:         user.Name,
			Email:        user.Email,
			Phone:        user.Phone,
			PhotoURL:     func() string { if userImage != nil { return userImage.PhotoURL }; return "" }(),
			ThumbnailURL: func() string { if userImage != nil { return userImage.ThumbnailURL }; return "" }(),
			CreatedAt:    user.CreatedAt,
			UpdatedAt:    user.UpdatedAt,
		}, nil

	case models.RoleRider:
		// Fetch rider profile data
		rider, err := s.repo.FindRiderByUserID(userID)
		if err != nil {
			return nil, err
		}

		riderProfile := &dtos.RiderProfileResponse{
			ID:           user.ID,
			Name:         user.Name,
			Email:        user.Email,
			Phone:        user.Phone,
			PhotoURL:     func() string { if userImage != nil { return userImage.PhotoURL }; return "" }(),
			ThumbnailURL: func() string { if userImage != nil { return userImage.ThumbnailURL }; return "" }(),
			CreatedAt:    user.CreatedAt,
			UpdatedAt:    user.UpdatedAt,
		}

		// Add rider-specific fields if rider profile exists
		if rider != nil {
			riderProfile.RiderID = rider.ID
			riderProfile.Status = string(rider.Status)
			riderProfile.Latitude = rider.Latitude
			riderProfile.Longitude = rider.Longitude
			riderProfile.LocationAt = rider.LocationAt
		}

		return riderProfile, nil

	default:
		return nil, errors.New("unsupported role")
	}
}