package repository

import (
	"deliver-api/models"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AdminRepository interface {
	// Orders
	FindAllOrders(page, limit int, status string) ([]models.Order, int64, error)
	CancelOrder(orderID uuid.UUID) error

	// Users
	FindAllUsers(page, limit int, role string) ([]models.User, int64, error)
	FindUserByID(userID uuid.UUID) (*models.User, error)
	DeleteUser(userID uuid.UUID) error

	// Riders
	FindAllRiders(page, limit int, status string) ([]models.Rider, int64, error)
	FindRiderByID(riderID uuid.UUID) (*models.Rider, error)
	FindRiderByUserID(userID uuid.UUID) (*models.Rider, error)
	DeleteRider(riderID uuid.UUID) error

	// Profile
	UpdateUser(userID uuid.UUID, updates map[string]interface{}) (*models.User, error)
}

type adminRepository struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &adminRepository{db: db}
}

// ─── Orders ───────────────────────────────────────────────────────────────────

func (r *adminRepository) FindAllOrders(page, limit int, status string) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	q := r.db.Model(&models.Order{})
	if status != "" {
		q = q.Where("status = ?", status)
	}

	q.Count(&total)

	offset := (page - 1) * limit
	err := q.
		Preload("Client").
		Preload("Rider.User").
		Preload("Items").
		Order("created_at desc").
		Limit(limit).
		Offset(offset).
		Find(&orders).Error

	return orders, total, err
}

func (r *adminRepository) CancelOrder(orderID uuid.UUID) error {
	result := r.db.Model(&models.Order{}).
		Where("id = ? AND status NOT IN ?", orderID,
			[]models.OrderStatus{models.OrderStatusDelivered, models.OrderStatusCancelled}).
		Update("status", models.OrderStatusCancelled)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("order not found or already in a terminal state")
	}

	// Free up the rider if one was assigned
	var order models.Order
	if err := r.db.First(&order, "id = ?", orderID).Error; err == nil {
		if order.RiderID != nil {
			r.db.Model(&models.Rider{}).
				Where("id = ?", order.RiderID).
				Update("status", models.RiderStatusIdle)
		}
	}

	return nil
}

// ─── Users ────────────────────────────────────────────────────────────────────

func (r *adminRepository) FindAllUsers(page, limit int, role string) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	q := r.db.Model(&models.User{})
	if role != "" {
		q = q.Where("role = ?", role)
	}

	q.Count(&total)

	offset := (page - 1) * limit
	err := q.Preload("UserImage").Order("created_at desc").Limit(limit).Offset(offset).Find(&users).Error
	return users, total, err
}

func (r *adminRepository) FindUserByID(userID uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.Preload("UserImage").First(&user, "id = ?", userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *adminRepository) DeleteUser(userID uuid.UUID) error {
	// Soft-delete rider profile if exists
	r.db.Where("user_id = ?", userID).Delete(&models.Rider{})
	// Soft-delete the user
	result := r.db.Where("id = ?", userID).Delete(&models.User{})
	if result.RowsAffected == 0 {
		return errors.New("user not found")
	}
	return result.Error
}

// ─── Riders ───────────────────────────────────────────────────────────────────

func (r *adminRepository) FindAllRiders(page, limit int, status string) ([]models.Rider, int64, error) {
	var riders []models.Rider
	var total int64

	q := r.db.Model(&models.Rider{})
	if status != "" {
		q = q.Where("status = ?", status)
	}

	q.Count(&total)

	offset := (page - 1) * limit
	err := q.
		Preload("User").
		Order("created_at desc").
		Limit(limit).
		Offset(offset).
		Find(&riders).Error

	return riders, total, err
}

func (r *adminRepository) FindRiderByID(riderID uuid.UUID) (*models.Rider, error) {
	var rider models.Rider
	err := r.db.Preload("User").First(&rider, "id = ?", riderID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &rider, err
}

func (r *adminRepository) FindRiderByUserID(userID uuid.UUID) (*models.Rider, error) {
	var rider models.Rider
	err := r.db.Where("user_id = ?", userID).First(&rider).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &rider, err
}

func (r *adminRepository) DeleteRider(riderID uuid.UUID) error {
	// Free any active orders first
	r.db.Model(&models.Order{}).
		Where("rider_id = ? AND status IN ?", riderID,
			[]models.OrderStatus{models.OrderStatusAssigned, models.OrderStatusDispatching}).
		Updates(map[string]interface{}{
			"status":   models.OrderStatusPending,
			"rider_id": nil,
		})

	result := r.db.Where("id = ?", riderID).Delete(&models.Rider{})
	if result.RowsAffected == 0 {
		return errors.New("rider not found")
	}
	return result.Error
}

// ─── Profile ──────────────────────────────────────────────────────────────────

func (r *adminRepository) UpdateUser(userID uuid.UUID, updates map[string]interface{}) (*models.User, error) {
	result := r.db.Model(&models.User{}).Where("id = ?", userID).Updates(updates)
	if result.Error != nil {
		return nil, result.Error
	}

	var user models.User
	if err := r.db.Preload("UserImage").First(&user, "id = ?", userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}