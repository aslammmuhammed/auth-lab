package database

import (
	"log"

	"auth-lab/internal/config"
	"auth-lab/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(cfg *config.Config) *gorm.DB {
	db, err := gorm.Open(postgres.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	return db
}

// Migrate reconciles tables to the models. ORDER MATTERS: User is listed before
// Task because Task now has a foreign key (owner_id) referencing users.id — the
// users table must exist first.
func Migrate(db *gorm.DB) {
	if err := db.AutoMigrate(&models.User{}, &models.Task{}); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
}
