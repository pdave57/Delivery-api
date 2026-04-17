package repository

import (
	"deliver-api/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository interface {
	// Create a new user
	Create(user *models.User) error

	// FindByEmail finds a user by email
	FindByEmail(email string) (*models.User, error)

	// FindByPhone finds a user by phone number
	FindByPhone(phone string) (*models.User, error)

	// FindByID finds a user by ID
	FindByID(id uuid.UUID) (*models.User, error)

	// Update updates an existing user
	Update(user *models.User) error

	// UpdatePassword updates only the user's password
	UpdatePassword(id uuid.UUID, hashedPassword string) error

	// Delete soft deletes a user by ID
	Delete(id uuid.UUID) error

	// List returns paginated list of users
	List(page, limit int, role models.Role) ([]models.User, int64, error)

	// EmailExists checks if email already exists
	EmailExists(email string) (bool, error)

	// PhoneExists checks if phone number already exists
	PhoneExists(phone string) (bool, error)

}

type userRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{DB: db}
}

func (r *userRepository) Create(user *models.User) error {
	return r.DB.Create(user).Error
}

func (r *userRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByPhone(phone string) (*models.User, error) {
	var user models.User
	err := r.DB.Where("phone = ?", phone).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByID(id uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.DB.Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Update(user *models.User) error {
	return r.DB.Save(user).Error
}

func (r *userRepository) UpdatePassword(id uuid.UUID, hashedPassword string) error {
	return r.DB.Model(&models.User{}).Where("id = ?", id).Update("password", hashedPassword).Error
}

func (r *userRepository) Delete(id uuid.UUID) error {
	return r.DB.Where("id = ?", id).Delete(&models.User{}).Error
}

func (r *userRepository) List(page, limit int, role models.Role) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	query := r.DB.Model(&models.User{})

	// Filter by role if specified
	if role != "" {
		query = query.Where("role = ?", role)
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if page > 0 && limit > 0 {
		offset := (page - 1) * limit
		query = query.Offset(offset).Limit(limit)
	}

	// Order by creation date (newest first)
	err := query.Order("created_at DESC").Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *userRepository) EmailExists(email string) (bool, error) {
	var count int64
	err := r.DB.Model(&models.User{}).Where("email = ?", email).Count(&count).Error
	return count > 0, err
}

func (r *userRepository) PhoneExists(phone string) (bool, error) {
	var count int64
	err := r.DB.Model(&models.User{}).Where("phone = ?", phone).Count(&count).Error
	return count > 0, err
}
