package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Patient represents a patient record from the Hospital Information System (HIS).
// The Hospital field is used to scope patient access to staff of the same hospital.
type Patient struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	FirstNameTH  string    `gorm:"size:255" json:"first_name_th"`
	MiddleNameTH string    `gorm:"size:255" json:"middle_name_th"`
	LastNameTH   string    `gorm:"size:255" json:"last_name_th"`
	FirstNameEN  string    `gorm:"size:255" json:"first_name_en"`
	MiddleNameEN string    `gorm:"size:255" json:"middle_name_en"`
	LastNameEN   string    `gorm:"size:255" json:"last_name_en"`
	DateOfBirth  string    `gorm:"size:10" json:"date_of_birth"`
	PatientHN    string    `gorm:"size:50" json:"patient_hn"`
	NationalID   string    `gorm:"index;size:20" json:"national_id"`
	PassportID   string    `gorm:"index;size:20" json:"passport_id"`
	PhoneNumber  string    `gorm:"size:20" json:"phone_number"`
	Email        string    `gorm:"size:255" json:"email"`
	Gender       string    `gorm:"size:1" json:"gender"`
	Hospital     string    `gorm:"not null;index;size:255" json:"hospital"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// BeforeCreate will set a UUID rather than relying on database-specific default functions
func (p *Patient) BeforeCreate(tx *gorm.DB) (err error) {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return
}

// PatientSearchRequest represents the query parameters for patient search.
// All fields are optional.
type PatientSearchRequest struct {
	NationalID  string `form:"national_id" binding:"omitempty,len=13,numeric"`
	PassportID  string `form:"passport_id"`
	FirstName   string `form:"first_name"`
	MiddleName  string `form:"middle_name"`
	LastName    string `form:"last_name"`
	DateOfBirth string `form:"date_of_birth"`
	PhoneNumber string `form:"phone_number"`
	Email       string `form:"email"`
}

// PatientSearchResponse represents a patient in search results.
type PatientSearchResponse struct {
	ID           uuid.UUID `json:"id"`
	FirstNameTH  string    `json:"first_name_th"`
	MiddleNameTH string    `json:"middle_name_th"`
	LastNameTH   string    `json:"last_name_th"`
	FirstNameEN  string    `json:"first_name_en"`
	MiddleNameEN string    `json:"middle_name_en"`
	LastNameEN   string    `json:"last_name_en"`
	DateOfBirth  string    `json:"date_of_birth"`
	PatientHN    string    `json:"patient_hn"`
	NationalID   string    `json:"national_id"`
	PassportID   string    `json:"passport_id"`
	PhoneNumber  string    `json:"phone_number"`
	Email        string    `json:"email"`
	Gender       string    `json:"gender"`
}

// HospitalAPIResponse represents the response from the external Hospital A API.
type HospitalAPIResponse struct {
	FirstNameTH  string `json:"first_name_th"`
	MiddleNameTH string `json:"middle_name_th"`
	LastNameTH   string `json:"last_name_th"`
	FirstNameEN  string `json:"first_name_en"`
	MiddleNameEN string `json:"middle_name_en"`
	LastNameEN   string `json:"last_name_en"`
	DateOfBirth  string `json:"date_of_birth"`
	PatientHN    string `json:"patient_hn"`
	NationalID   string `json:"national_id"`
	PassportID   string `json:"passport_id"`
	PhoneNumber  string `json:"phone_number"`
	Email        string `json:"email"`
	Gender       string `json:"gender"`
}
