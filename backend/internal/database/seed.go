package database

import (
	"errors"
	"log"

	"auth-lab/internal/auth"
	"auth-lab/internal/models"

	"gorm.io/gorm"
)

// Seed makes the RBAC reference data exist and creates a bootstrap admin.
// It is IDEMPOTENT — safe to run on every startup: FirstOrCreate never
// duplicates, and Replace reconciles a role's permissions to match the map.
func Seed(db *gorm.DB, adminEmail, adminPassword string) {
	// 1. Permissions — one row per name in models.AllPermissions.
	permByName := make(map[string]models.Permission, len(models.AllPermissions))
	for _, name := range models.AllPermissions {
		p := models.Permission{Name: name}
		if err := db.Where(models.Permission{Name: name}).FirstOrCreate(&p).Error; err != nil {
			log.Fatalf("seed permission %q: %v", name, err)
		}
		permByName[name] = p
	}

	// 2. Roles + their permission sets, driven by models.RolePermissions.
	for roleName, permNames := range models.RolePermissions {
		role := models.Role{Name: roleName}
		if err := db.Where(models.Role{Name: roleName}).FirstOrCreate(&role).Error; err != nil {
			log.Fatalf("seed role %q: %v", roleName, err)
		}

		perms := make([]models.Permission, 0, len(permNames))
		for _, pn := range permNames {
			perms = append(perms, permByName[pn])
		}
		// Replace sets the join rows so the role's permissions EXACTLY match the
		// map — adding/removing a permission in code takes effect on restart.
		if err := db.Model(&role).Association("Permissions").Replace(perms); err != nil {
			log.Fatalf("seed role_permissions %q: %v", roleName, err)
		}
	}

	// 3. Bootstrap admin user (so you have an admin to log in as immediately).
	if adminEmail == "" {
		return
	}
	var existing models.User
	err := db.Where("email = ?", adminEmail).First(&existing).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		hash, herr := auth.HashPassword(adminPassword)
		if herr != nil {
			log.Fatalf("seed admin hash: %v", herr)
		}
		admin := models.User{Email: adminEmail, PasswordHash: hash}
		if cerr := db.Create(&admin).Error; cerr != nil {
			log.Fatalf("seed admin create: %v", cerr)
		}

		var adminRole models.Role
		if rerr := db.Where("name = ?", models.RoleAdmin).First(&adminRole).Error; rerr != nil {
			log.Fatalf("seed admin role lookup: %v", rerr)
		}
		if aerr := db.Model(&admin).Association("Roles").Append(&adminRole); aerr != nil {
			log.Fatalf("seed admin role assign: %v", aerr)
		}
		log.Printf("seeded admin user: %s", adminEmail)
	case err != nil:
		log.Fatalf("seed admin lookup: %v", err)
	default:
		// admin already exists — nothing to do
	}
}
