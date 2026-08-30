package repository

import (
	"auth-lab/internal/models"

	"gorm.io/gorm"
)

type RoleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

// GetByName looks up a role by its canonical name (e.g. "member"). Returns
// gorm.ErrRecordNotFound if it isn't seeded.
func (r *RoleRepository) GetByName(name string) (*models.Role, error) {
	var role models.Role
	if err := r.db.First(&role, "name = ?", name).Error; err != nil {
		return nil, err
	}
	return &role, nil
}
