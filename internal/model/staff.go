package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Staff represents a hospital staff member who can search for patients.
// Staff can only search for patients belonging to the same hospital.
type Staff struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Username     string    `gorm:"uniqueIndex;not null;size:255" json:"username"`
	PasswordHash string    `gorm:"not null" json:"-"`
	Hospital     string    `gorm:"not null;index;size:255" json:"hospital"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// BeforeCreate will set a UUID rather than relying on database-specific default functions
func (s *Staff) BeforeCreate(tx *gorm.DB) (err error) {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return
}

// StaffCreateRequest represents the request body for creating a new staff member.
type StaffCreateRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Hospital string `json:"hospital" binding:"required"`
}

// StaffLoginRequest represents the request body for staff login.
type StaffLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// StaffLoginResponse represents the response body for a successful login.
type StaffLoginResponse struct {
	Token string `json:"token"`
}

// StaffCreateResponse represents the response body for a successful staff creation.
type StaffCreateResponse struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	Hospital string    `json:"hospital"`
}
