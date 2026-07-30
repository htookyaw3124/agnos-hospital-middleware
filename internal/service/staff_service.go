package service

import (
	"errors"
	"time"

	"github.com/agnos/hospital-middleware/internal/model"
	"github.com/agnos/hospital-middleware/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrUsernameExists    = errors.New("username already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// StaffService handles business logic for staff operations.
type StaffService struct {
	repo      *repository.StaffRepository
	jwtSecret string
}

// NewStaffService creates a new StaffService.
func NewStaffService(repo *repository.StaffRepository, jwtSecret string) *StaffService {
	return &StaffService{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

// Register creates a new staff member after hashing the password.
// Returns ErrUsernameExists if the username is already taken.
func (s *StaffService) Register(req *model.StaffCreateRequest) (*model.Staff, error) {
	// Check if username already exists
	existing, err := s.repo.FindByUsername(req.Username)
	if err == nil && existing != nil {
		return nil, ErrUsernameExists
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	staff := &model.Staff{
		Username:     req.Username,
		PasswordHash: string(hashedPassword),
		Hospital:     req.Hospital,
	}

	if err := s.repo.Create(staff); err != nil {
		return nil, err
	}

	return staff, nil
}

// Login authenticates a staff member and returns a JWT token.
// Returns ErrInvalidCredentials if the username or password is wrong.
func (s *StaffService) Login(req *model.StaffLoginRequest) (string, error) {
	staff, err := s.repo.FindByUsername(req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(staff.PasswordHash), []byte(req.Password)); err != nil {
		return "", ErrInvalidCredentials
	}

	// Generate JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"staff_id": staff.ID.String(),
		"username": staff.Username,
		"hospital": staff.Hospital,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	})

	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
