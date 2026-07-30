package main

import (
	"log"

	"github.com/agnos/hospital-middleware/internal/config"
	"github.com/agnos/hospital-middleware/internal/database"
	"github.com/agnos/hospital-middleware/internal/handler"
	"github.com/agnos/hospital-middleware/internal/repository"
	"github.com/agnos/hospital-middleware/internal/router"
	"github.com/agnos/hospital-middleware/internal/service"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Connect to database
	db := database.Connect(cfg)

	// Initialize repositories
	staffRepo := repository.NewStaffRepository(db)
	patientRepo := repository.NewPatientRepository(db)

	// Initialize services
	staffService := service.NewStaffService(staffRepo, cfg.JWTSecret)
	hospitalClient := service.NewHospitalClient(cfg.HospitalAPIBaseURL)
	patientService := service.NewPatientService(patientRepo, hospitalClient)

	// Initialize handlers
	staffHandler := handler.NewStaffHandler(staffService)
	patientHandler := handler.NewPatientHandler(patientService)

	// Setup Gin router
	r := gin.Default()
	router.Setup(r, staffHandler, patientHandler, cfg.JWTSecret)

	// Start server
	addr := ":" + cfg.ServerPort
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
