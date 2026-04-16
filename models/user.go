package models

import (
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ─── User (existing, extended) ────────────────────────────────────────────────

type Role string

const (
	RoleClient Role = "client"
	RoleRider  Role = "rider"
	RoleAdmin  Role = "admin"
)

type User struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	Name      string         `gorm:"not null" json:"name"`
	Email     string         `gorm:"uniqueIndex;not null" json:"email"`
	Phone     string         `gorm:"not null" json:"phone"`
	Password  string         `gorm:"not null" json:"-"`
	Role      Role           `gorm:"type:varchar(20);default:'client'" json:"role"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	UserImage []UserImage    `gorm:"foreignKey:UserID" json:"-"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

// HashPassword generates a bcrypt hash of the password
func (u *User) HashPassword(password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hash)
	return nil
}

// CheckPassword compares a password with the stored hash
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}

// ValidateEmail checks if the email format is valid
func (u *User) ValidateEmail() bool {
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)
	return emailRegex.MatchString(u.Email)
}

// ValidatePhone checks if the phone number is valid (basic check)
func (u *User) ValidatePhone() bool {
	phoneRegex := regexp.MustCompile(`^\+?[0-9]{7,15}$`)
	return phoneRegex.MatchString(u.Phone)
}

// Sanitize trims whitespace and normalizes email
func (u *User) Sanitize() {
	u.Name = strings.TrimSpace(u.Name)
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
	u.Phone = strings.TrimSpace(u.Phone)
}

// IsValidRole checks if the role is valid
func (r Role) IsValidRole() bool {
	return r == RoleClient || r == RoleRider || r == RoleAdmin
}

// SafeUserResponse returns user data without sensitive fields
type SafeUserResponse struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	Role         Role      `json:"role"`
	PhotoURL     string    `json:"photo_url,omitempty"`
	ThumbnailURL string    `json:"thumbnail_url,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ToSafeResponse converts User to SafeUserResponse
func (u *User) ToSafeResponse() SafeUserResponse {
	return SafeUserResponse{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		Phone:     u.Phone,
		Role:      u.Role,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// ToSafeResponseWithPhoto converts User to SafeUserResponse with photo URLs
func (u *User) ToSafeResponseWithPhoto(photo *UserImage) SafeUserResponse {
	resp := u.ToSafeResponse()
	if photo != nil {
		resp.PhotoURL = photo.PhotoURL
		resp.ThumbnailURL = photo.ThumbnailURL
	}
	return resp
}