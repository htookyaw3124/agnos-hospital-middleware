package router

import (
	"github.com/agnos/hospital-middleware/internal/handler"
	"github.com/agnos/hospital-middleware/internal/middleware"
	"github.com/gin-gonic/gin"
)

// Setup configures all routes for the application.
// Public routes: /staff/create, /staff/login
// Protected routes (require JWT): /patient/search
func Setup(
	r *gin.Engine,
	staffHandler *handler.StaffHandler,
	patientHandler *handler.PatientHandler,
	jwtSecret string,
) {
	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Mock HIS API (Task 1) - public route simulating external service
	r.GET("/api/hospital-a/patient/search/:id", patientHandler.SearchExternalByID)


	// Staff routes (public)
	staffGroup := r.Group("/staff")
	{
		staffGroup.POST("/create", staffHandler.Create)
		staffGroup.POST("/login", staffHandler.Login)
	}

	// Patient routes (protected - require JWT)
	patientGroup := r.Group("/patient")
	patientGroup.Use(middleware.AuthMiddleware(jwtSecret))
	{
		patientGroup.GET("/search", patientHandler.Search)
	}
}
