package database

import (
	"fmt"
	"log"

	"github.com/agnos/hospital-middleware/internal/config"
	"github.com/agnos/hospital-middleware/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect establishes a connection to PostgreSQL and runs auto-migrations.
func Connect(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate models
	if err := db.AutoMigrate(&model.Staff{}, &model.Patient{}); err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}

	log.Println("Database connected and migrations applied successfully")
	return db
}
