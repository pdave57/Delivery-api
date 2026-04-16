package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"time"
)

type ImageKind string
 
const (
	ImageKindPhoto     ImageKind = "photo"
	ImageKindThumbnail ImageKind = "thumbnail"
)
 
type UserImage struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID            uuid.UUID `gorm:"type:uuid;not null;uniqueIndex" json:"user_id"`
	User              User      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	PhotoURL          string    `gorm:"type:text;not null" json:"photo_url"`
	ThumbnailURL      string    `gorm:"type:text;not null" json:"thumbnail_url"`
	PhotoPublicID     string    `gorm:"type:text" json:"-"`
	ThumbnailPublicID string    `gorm:"type:text" json:"-"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
 
func (i *UserImage) BeforeCreate(tx *gorm.DB) error {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}
	return nil
}