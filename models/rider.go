package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)


type RiderStatus string
 
const (
	RiderStatusIdle       RiderStatus = "idle"
	RiderStatusDispatching RiderStatus = "dispatching"
	RiderStattusComplete  RiderStatus = "completed"
)
 
type Rider struct {
	ID        uuid.UUID     `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    uuid.UUID      `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	User      User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Status    RiderStatus    `gorm:"type:varchar(20);default:'idle'" json:"status"`
	Latitude   *float64       `gorm:"type:decimal(10,8)" json:"latitude,omitempty"`
	Longitude  *float64       `gorm:"type:decimal(11,8)" json:"longitude,omitempty"`
	LocationAt *time.Time     `json:"location_at,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
 
func (r *Rider) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}