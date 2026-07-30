package repository

import (
	"github.com/agnos/hospital-middleware/internal/model"
	"gorm.io/gorm"
)

// StaffRepository handles database operations for the Staff model.
type StaffRepository struct {
	db *gorm.DB
}

// NewStaffRepository creates a new StaffRepository.
func NewStaffRepository(db *gorm.DB) *StaffRepository {
	return &StaffRepository{db: db}
}

// Create inserts a new staff record into the database.
func (r *StaffRepository) Create(staff *model.Staff) error {
	return r.db.Create(staff).Error
}

// FindByUsername retrieves a staff member by their username.
func (r *StaffRepository) FindByUsername(username string) (*model.Staff, error) {
	var staff model.Staff
	err := r.db.Where("username = ?", username).First(&staff).Error
	if err != nil {
		return nil, err
	}
	return &staff, nil
}
