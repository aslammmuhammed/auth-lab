package database

import (
	"log"

	"auth-lab/internal/config"
	"auth-lab/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect opens the pool. GORM lazily manages connections under the hood.
func Connect(cfg *config.Config) *gorm.DB {
	db, err := gorm.Open(postgres.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	return db
}

// Migrate creates/updates tables to match the models. In Phase 1 & 2 we'll add
// User, Role, Permission and the join tables to this call.
func Migrate(db *gorm.DB) {
	if err := db.AutoMigrate(&models.Task{}); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
}
