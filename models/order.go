package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrderStatus string
 
const (
	OrderStatusPending     OrderStatus = "pending"
	OrderStatusAssigned    OrderStatus = "assigned"
	OrderStatusDispatching OrderStatus = "dispatching"
	OrderStatusDelivered   OrderStatus = "delivered"
	OrderStatusCancelled   OrderStatus = "cancelled"
)
 
type Order struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	ClientID       uuid.UUID      `gorm:"type:uuid;not null" json:"client_id"`
	Client         User           `gorm:"foreignKey:ClientID" json:"client,omitempty"`
	RiderID        *uuid.UUID     `gorm:"type:uuid" json:"rider_id,omitempty"`
	Rider          *Rider         `gorm:"foreignKey:RiderID" json:"rider,omitempty"`
	PickupAddress  string         `gorm:"not null" json:"pickup_address"`
	PickupLat      *float64       `gorm:"type:decimal(10,8)" json:"pickup_lat,omitempty"`
	PickupLng      *float64       `gorm:"type:decimal(11,8)" json:"pickup_lng,omitempty"`
	DropoffAddress string         `gorm:"not null" json:"dropoff_address"`
	DropoffLat     *float64       `gorm:"type:decimal(10,8)" json:"dropoff_lat,omitempty"`
	DropoffLng     *float64       `gorm:"type:decimal(11,8)" json:"dropoff_lng,omitempty"`
	Status         OrderStatus    `gorm:"type:varchar(20);default:'pending'" json:"status"`
	Note           string         `json:"note,omitempty"`
	Items          []OrderItem    `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"items"`
	AssignedAt     *time.Time     `json:"assigned_at,omitempty"`
	DispatchedAt   *time.Time     `json:"dispatched_at,omitempty"`
	DeliveredAt    *time.Time     `json:"delivered_at,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}
 
func (o *Order) BeforeCreate(tx *gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	return nil
}