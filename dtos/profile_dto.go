package dtos

import (
	"time"

	"github.com/google/uuid"
)

// ClientProfileResponse contains profile data specific to client role
type ClientProfileResponse struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	PhotoURL     string    `json:"photo_url,omitempty"`
	ThumbnailURL string    `json:"thumbnail_url,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// RiderProfileResponse contains profile data specific to rider role
type RiderProfileResponse struct {
	ID           uuid.UUID  `json:"id"`
	Name         string     `json:"name"`
	Email        string     `json:"email"`
	Phone        string     `json:"phone"`
	PhotoURL     string     `json:"photo_url,omitempty"`
	ThumbnailURL string     `json:"thumbnail_url,omitempty"`
	RiderID      uuid.UUID  `json:"rider_id,omitempty"`
	Status       string     `json:"status,omitempty"`
	Latitude     *float64   `json:"latitude,omitempty"`
	Longitude    *float64   `json:"longitude,omitempty"`
	LocationAt   *time.Time `json:"location_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
