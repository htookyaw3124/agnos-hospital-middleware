package handler

import (
	"errors"
	"net/http"

	"github.com/agnos/hospital-middleware/internal/model"
	"github.com/agnos/hospital-middleware/internal/service"
	"github.com/gin-gonic/gin"
)

// StaffHandler handles HTTP requests for staff operations.
type StaffHandler struct {
	staffService *service.StaffService
}

// NewStaffHandler creates a new StaffHandler.
func NewStaffHandler(staffService *service.StaffService) *StaffHandler {
	return &StaffHandler{staffService: staffService}
}

// Create handles POST /staff/create
// Creates a new hospital staff member with the given username, password, and hospital.
func (h *StaffHandler) Create(c *gin.Context) {
	var req model.StaffCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username, password, and hospital are required"})
		return
	}

	staff, err := h.staffService.Register(&req)
	if err != nil {
		if errors.Is(err, service.ErrUsernameExists) {
			c.JSON(http.StatusConflict, gin.H{"error": "username already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create staff"})
		return
	}

	c.JSON(http.StatusCreated, model.StaffCreateResponse{
		ID:       staff.ID,
		Username: staff.Username,
		Hospital: staff.Hospital,
	})
}

// Login handles POST /staff/login
// Authenticates a staff member and returns a JWT token.
func (h *StaffHandler) Login(c *gin.Context) {
	var req model.StaffLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username and password are required"})
		return
	}

	token, err := h.staffService.Login(&req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "login failed"})
		return
	}

	c.JSON(http.StatusOK, model.StaffLoginResponse{Token: token})
}
