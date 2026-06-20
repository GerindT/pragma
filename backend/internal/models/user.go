package models

import (
	"encoding/json"
	"time"
)

type User struct {
	ID             int        `json:"id"`
	Email          string     `json:"email"`
	Password       string     `json:"-"`
	Name           string     `json:"name"`
	Role           string     `json:"role"`
	Phone          string     `json:"phone,omitempty"`
	Company        string     `json:"company,omitempty"`
	IsVerified     bool       `json:"is_verified"`
	IsActive       bool       `json:"is_active"`
	LastLoginAt    *time.Time `json:"last_login_at"`
	LoginCount     int        `json:"login_count"`
	CreatedBy      string     `json:"created_by,omitempty"`
	AvatarInitials string     `json:"avatar_initials,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	Phone    string `json:"phone"`
	Company  string `json:"company"`
}

type CreateUserRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required"`
}

type UpdateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type ResetPasswordRequest struct {
	Password string `json:"password" binding:"required"`
}

// CustomerRequestInput is used by customers (logged-in) submitting event requests.
type CustomerRequestInput struct {
	Name                string `json:"name" binding:"required"`
	EventType           string `json:"event_type"`
	StartDate           string `json:"start_date" binding:"required"`
	EndDate             string `json:"end_date" binding:"required"`
	AttendeeCount       int    `json:"attendee_count"`
	AVRequired          bool   `json:"av_required"`
	CateringRequired    bool   `json:"catering_required"`
	SpecialRequirements string          `json:"special_requirements"`
	CustomLayoutJSON    json.RawMessage `json:"custom_layout_json"`
	CustomLayoutNotes   string          `json:"custom_layout_notes"`
	SpaceID             *int            `json:"space_id"`
	ContactName         string      `json:"contact_name"`
	Phone               string      `json:"phone"`
	Company             string      `json:"company"`
	Slots               []EventSlot `json:"slots"`
}

// PublicRequestInput is used for guest (no-account) event submissions.
type PublicRequestInput struct {
	Name                string `json:"name" binding:"required"`
	EventType           string `json:"event_type"`
	StartDate           string `json:"start_date" binding:"required"`
	EndDate             string `json:"end_date" binding:"required"`
	AttendeeCount       int    `json:"attendee_count"`
	AVRequired          bool   `json:"av_required"`
	CateringRequired    bool   `json:"catering_required"`
	SpecialRequirements string `json:"special_requirements"`
	SpaceID             *int   `json:"space_id"`
	ContactName         string `json:"contact_name"`
	Email               string `json:"email" binding:"required,email"`
	Phone               string `json:"phone"`
	Company             string `json:"company"`
}
