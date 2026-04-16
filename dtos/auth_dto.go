package dtos

import (
	"fmt"
	"regexp"
	"strings"
)

type RegisterDto struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// Validate checks all fields for valid input
func (r *RegisterDto) Validate() error {
	// Name validation
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if len(r.Name) < 2 || len(r.Name) > 100 {
		return fmt.Errorf("name must be between 2 and 100 characters")
	}

	// Email validation
	if strings.TrimSpace(r.Email) == "" {
		return fmt.Errorf("email is required")
	}
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)
	if !emailRegex.MatchString(strings.ToLower(strings.TrimSpace(r.Email))) {
		return fmt.Errorf("invalid email format")
	}

	// Phone validation
	if strings.TrimSpace(r.Phone) == "" {
		return fmt.Errorf("phone is required")
	}
	phoneRegex := regexp.MustCompile(`^\+?[0-9]{7,15}$`)
	if !phoneRegex.MatchString(strings.TrimSpace(r.Phone)) {
		return fmt.Errorf("invalid phone number format (7-15 digits, optional + prefix)")
	}

	// Password validation
	if r.Password == "" {
		return fmt.Errorf("password is required")
	}
	if len(r.Password) < 6 {
		return fmt.Errorf("password must be at least 6 characters")
	}

	// Role validation (if provided)
	if r.Role != "" {
		r.Role = strings.ToLower(strings.TrimSpace(r.Role))
		if r.Role != "client" && r.Role != "rider" && r.Role != "admin" {
			return fmt.Errorf("invalid role (must be client, rider, or admin)")
		}
	}

	return nil
}

// Sanitize normalizes input
func (r *RegisterDto) Sanitize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	r.Phone = strings.TrimSpace(r.Phone)
	r.Role = strings.ToLower(strings.TrimSpace(r.Role))
}

type LoginDto struct {
	Email    string `json:"email"`
	Username string `json:"username"` // For backwards compatibility
	Password string `json:"password"`
}

// Validate checks login input
func (l *LoginDto) Validate() error {
	email := ""
	if l.Email != "" {
		email = l.Email
	} else if l.Username != "" {
		email = l.Username
	}
	
	if strings.TrimSpace(email) == "" {
		return fmt.Errorf("email is required")
	}
	if l.Password == "" {
		return fmt.Errorf("password is required")
	}
	return nil
}

// Sanitize normalizes input
func (l *LoginDto) Sanitize() {
	if l.Email == "" && l.Username != "" {
		l.Email = strings.ToLower(strings.TrimSpace(l.Username))
	} else {
		l.Email = strings.ToLower(strings.TrimSpace(l.Email))
	}
}

type UpdateProfileDto struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

// Validate checks update input
func (u *UpdateProfileDto) Validate() error {
	// If email is provided, validate format
	if u.Email != "" {
		emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)
		if !emailRegex.MatchString(strings.ToLower(strings.TrimSpace(u.Email))) {
			return fmt.Errorf("invalid email format")
		}
	}

	// If phone is provided, validate format
	if u.Phone != "" {
		phoneRegex := regexp.MustCompile(`^\+?[0-9]{7,15}$`)
		if !phoneRegex.MatchString(strings.TrimSpace(u.Phone)) {
			return fmt.Errorf("invalid phone number format")
		}
	}

	// If name is provided, validate length
	if u.Name != "" {
		if len(u.Name) < 2 || len(u.Name) > 100 {
			return fmt.Errorf("name must be between 2 and 100 characters")
		}
	}

	return nil
}

// Sanitize normalizes input
func (u *UpdateProfileDto) Sanitize() {
	u.Name = strings.TrimSpace(u.Name)
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
	u.Phone = strings.TrimSpace(u.Phone)
}

type ChangePasswordDto struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// Validate checks password change input
func (c *ChangePasswordDto) Validate() error {
	if c.CurrentPassword == "" {
		return fmt.Errorf("current password is required")
	}
	if c.NewPassword == "" {
		return fmt.Errorf("new password is required")
	}
	if len(c.NewPassword) < 6 {
		return fmt.Errorf("new password must be at least 6 characters")
	}
	return nil
}
