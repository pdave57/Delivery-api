package models

import (
	"time"

	"github.com/google/uuid"
)


type LocationUpdate struct {
	RiderID   uuid.UUID `json:"rider_id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Timestamp time.Time `json:"timestamp"`
}