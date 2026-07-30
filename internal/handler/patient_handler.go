package handler

import (
	"net/http"

	"github.com/agnos/hospital-middleware/internal/model"
	"github.com/agnos/hospital-middleware/internal/service"
	"github.com/gin-gonic/gin"
)

// PatientHandler handles HTTP requests for patient operations.
type PatientHandler struct {
	patientService *service.PatientService
}

// NewPatientHandler creates a new PatientHandler.
func NewPatientHandler(patientService *service.PatientService) *PatientHandler {
	return &PatientHandler{patientService: patientService}
}

// Search handles GET /patient/search
// Searches for patients matching the given criteria, scoped to the authenticated
// staff member's hospital. All query parameters are optional.
func (h *PatientHandler) Search(c *gin.Context) {
	// Get the staff's hospital from the JWT claims (set by auth middleware)
	hospital, exists := c.Get("hospital")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// Bind query parameters
	var req model.PatientSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid search parameters"})
		return
	}

	results, err := h.patientService.Search(&req, hospital.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "search failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"patients": results})
}

// SearchExternalByID handles GET /api/hospital-a/patient/search/:id
// Simulates the external HIS API for Task 1.
func (h *PatientHandler) SearchExternalByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id parameter is required"})
		return
	}

	result, err := h.patientService.SearchExternalByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to search patient"})
		return
	}

	if result == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "patient not found"})
		return
	}

	// Returns exactly the JSON structure requested in Task 1
	c.JSON(http.StatusOK, result)
}
