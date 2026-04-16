package repository

import (
	"deliver-api/models"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrderRepository interface {
	Create(order *models.Order) error
	FindByID(id uuid.UUID) (*models.Order, error)
	FindByClientID(clientID uuid.UUID) ([]models.Order, error)
	FindByRiderID(riderID uuid.UUID) ([]models.Order, error)
	AssignToRider(orderID uuid.UUID, riderID uuid.UUID) error
	UpdateStatus(orderID uuid.UUID, status models.OrderStatus, ts *time.Time) error
	FindIdleRider() (*models.Rider, error)
	FindNearestIdleRider(lat, lng float64) (*models.Rider, error)
	SetRiderStatus(riderID uuid.UUID, status models.RiderStatus) error
	FindRiderByUserID(userID uuid.UUID) (*models.Rider, error)
	CreateRider(rider *models.Rider) error
	UpdateRiderLocation(riderID uuid.UUID, lat, lng float64, at time.Time) error
	FindActiveOrderByRiderID(riderID uuid.UUID) (*models.Order, error)
}

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(order *models.Order) error {
	return r.db.Create(order).Error
}

func (r *orderRepository) FindByID(id uuid.UUID) (*models.Order, error) {
	var order models.Order
	err := r.db.
		Preload("Client").
		Preload("Rider.User").
		Preload("Items").
		First(&order, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &order, err
}

func (r *orderRepository) FindByClientID(clientID uuid.UUID) ([]models.Order, error) {
	var orders []models.Order
	err := r.db.
		Preload("Items").
		Preload("Rider.User").
		Where("client_id = ?", clientID).
		Order("created_at desc").
		Find(&orders).Error
	return orders, err
}

func (r *orderRepository) FindByRiderID(riderID uuid.UUID) ([]models.Order, error) {
	var orders []models.Order
	err := r.db.
		Preload("Items").
		Preload("Client").
		Where("rider_id = ?", riderID).
		Order("created_at desc").
		Find(&orders).Error
	return orders, err
}

func (r *orderRepository) AssignToRider(orderID uuid.UUID, riderID uuid.UUID) error {
	now := time.Now()
	return r.db.Model(&models.Order{}).
		Where("id = ? AND status = ?", orderID, models.OrderStatusPending).
		Updates(map[string]interface{}{
			"rider_id":    riderID,
			"status":      models.OrderStatusAssigned,
			"assigned_at": now,
		}).Error
}

func (r *orderRepository) UpdateStatus(orderID uuid.UUID, status models.OrderStatus, ts *time.Time) error {
	updates := map[string]interface{}{"status": status}
	if ts != nil {
		switch status {
		case models.OrderStatusDispatching:
			updates["dispatched_at"] = ts
		case models.OrderStatusDelivered:
			updates["delivered_at"] = ts
		}
	}
	return r.db.Model(&models.Order{}).Where("id = ?", orderID).Updates(updates).Error
}

func (r *orderRepository) FindIdleRider() (*models.Rider, error) {
	var rider models.Rider
	err := r.db.
		Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Joins("JOIN users ON users.id = riders.user_id AND users.deleted_at IS NULL").
		Where("riders.status = ? AND riders.deleted_at IS NULL", models.RiderStatusIdle).
		First(&rider).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &rider, err
}

func (r *orderRepository) FindNearestIdleRider(lat, lng float64) (*models.Rider, error) {
	var riders []models.Rider
	err := r.db.
		Joins("JOIN users ON users.id = riders.user_id AND users.deleted_at IS NULL").
		Where("riders.status = ? AND riders.deleted_at IS NULL AND riders.latitude IS NOT NULL AND riders.longitude IS NOT NULL",
			models.RiderStatusIdle).
		Find(&riders).Error
	if err != nil {
		return nil, err
	}

	if len(riders) == 0 {
		return r.FindIdleRider()
	}

	nearest := &riders[0]
	minDist := haversineKm(lat, lng, *riders[0].Latitude, *riders[0].Longitude)

	for i := 1; i < len(riders); i++ {
		d := haversineKm(lat, lng, *riders[i].Latitude, *riders[i].Longitude)
		if d < minDist {
			minDist = d
			nearest = &riders[i]
		}
	}

	return nearest, nil
}

func (r *orderRepository) SetRiderStatus(riderID uuid.UUID, status models.RiderStatus) error {
	return r.db.Model(&models.Rider{}).
		Where("id = ?", riderID).
		Update("status", status).Error
}

func (r *orderRepository) FindRiderByUserID(userID uuid.UUID) (*models.Rider, error) {
	var rider models.Rider
	err := r.db.Where("user_id = ?", userID).First(&rider).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &rider, err
}

func (r *orderRepository) CreateRider(rider *models.Rider) error {
	return r.db.Create(rider).Error
}

func (r *orderRepository) UpdateRiderLocation(riderID uuid.UUID, lat, lng float64, at time.Time) error {
	return r.db.Model(&models.Rider{}).
		Where("id = ?", riderID).
		Updates(map[string]interface{}{
			"latitude":    lat,
			"longitude":   lng,
			"location_at": at,
		}).Error
}

func (r *orderRepository) FindActiveOrderByRiderID(riderID uuid.UUID) (*models.Order, error) {
	var order models.Order
	err := r.db.
		Where("rider_id = ? AND status IN ?", riderID, []models.OrderStatus{
			models.OrderStatusAssigned,
			models.OrderStatusDispatching,
		}).
		First(&order).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &order, err
}

func haversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}