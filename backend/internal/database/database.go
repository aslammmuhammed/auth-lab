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

// Migrate reconciles tables to the models. ORDER MATTERS for foreign keys:
// Permission/Role before User, User before Task (tasks.owner_id -> users.id).
// The user_roles and role_permissions JOIN tables are created automatically
// from the many2many tags.
func Migrate(db *gorm.DB) {
	if err := db.AutoMigrate(
		&models.Permission{},
		&models.Role{},
		&models.User{},
		&models.Task{},
	); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
}
