package repository

import (
	"github.com/agnos/hospital-middleware/internal/model"
	"gorm.io/gorm"
)

// PatientRepository handles database operations for the Patient model.
type PatientRepository struct {
	db *gorm.DB
}

// NewPatientRepository creates a new PatientRepository.
func NewPatientRepository(db *gorm.DB) *PatientRepository {
	return &PatientRepository{db: db}
}

// Search finds patients matching the given criteria, scoped to a specific hospital.
// All search parameters are optional; only non-empty fields are applied as filters.
func (r *PatientRepository) Search(criteria *model.PatientSearchRequest, hospital string) ([]model.Patient, error) {
	var patients []model.Patient

	query := r.db.Where("hospital = ?", hospital)

	if criteria.NationalID != "" {
		query = query.Where("national_id = ?", criteria.NationalID)
	}
	if criteria.PassportID != "" {
		query = query.Where("passport_id = ?", criteria.PassportID)
	}
	if criteria.FirstName != "" {
		query = query.Where("LOWER(first_name_en) LIKE LOWER(?) OR LOWER(first_name_th) LIKE LOWER(?)",
			"%"+criteria.FirstName+"%", "%"+criteria.FirstName+"%")
	}
	if criteria.MiddleName != "" {
		query = query.Where("LOWER(middle_name_en) LIKE LOWER(?) OR LOWER(middle_name_th) LIKE LOWER(?)",
			"%"+criteria.MiddleName+"%", "%"+criteria.MiddleName+"%")
	}
	if criteria.LastName != "" {
		query = query.Where("LOWER(last_name_en) LIKE LOWER(?) OR LOWER(last_name_th) LIKE LOWER(?)",
			"%"+criteria.LastName+"%", "%"+criteria.LastName+"%")
	}
	if criteria.DateOfBirth != "" {
		query = query.Where("date_of_birth = ?", criteria.DateOfBirth)
	}
	if criteria.PhoneNumber != "" {
		query = query.Where("phone_number = ?", criteria.PhoneNumber)
	}
	if criteria.Email != "" {
		query = query.Where("email = ?", criteria.Email)
	}

	err := query.Find(&patients).Error
	return patients, err
}

// FindByID finds a patient by national_id or passport_id.
func (r *PatientRepository) FindByID(id string) (*model.Patient, error) {
	var patient model.Patient
	err := r.db.Where("national_id = ? OR passport_id = ?", id, id).First(&patient).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // Return nil if not found, not an error
		}
		return nil, err
	}
	return &patient, nil
}
