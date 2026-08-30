package repository

import (
	"auth-lab/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(u *models.User) error {
	return r.db.Create(u).Error
}

// GetByEmail is used at login. Returns gorm.ErrRecordNotFound when no such user
// exists — the service turns that into a generic "invalid credentials".
func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	var u models.User
	if err := r.db.First(&u, "email = ?", email).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// GetByID preloads the user's roles so callers (/me, admin) can show them.
func (r *UserRepository) GetByID(id uuid.UUID) (*models.User, error) {
	var u models.User
	if err := r.db.Preload("Roles").First(&u, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// ListAll returns every user with roles preloaded (admin view).
func (r *UserRepository) ListAll() ([]models.User, error) {
	var users []models.User
	err := r.db.Preload("Roles").Order("created_at desc").Find(&users).Error
	return users, err
}

// AddRole / RemoveRole manage the user_roles join table via GORM's association
// API — these translate to INSERT/DELETE on the join table, not on users.
func (r *UserRepository) AddRole(user *models.User, role *models.Role) error {
	return r.db.Model(user).Association("Roles").Append(role)
}

func (r *UserRepository) RemoveRole(user *models.User, role *models.Role) error {
	return r.db.Model(user).Association("Roles").Delete(role)
}

// GetPermissions flattens a user's roles into a distinct list of permission
// names. This is the exact query RequirePermission runs on each guarded request:
//
//   permissions ⋈ role_permissions ⋈ user_roles  WHERE user_roles.user_id = ?
//
// It walks both join tables in one SQL statement.
func (r *UserRepository) GetPermissions(userID uuid.UUID) ([]string, error) {
	var names []string
	err := r.db.
		Table("permissions").
		Select("DISTINCT permissions.name").
		Joins("JOIN role_permissions rp ON rp.permission_id = permissions.id").
		Joins("JOIN user_roles ur ON ur.role_id = rp.role_id").
		Where("ur.user_id = ?", userID).
		Scan(&names).Error
	return names, err
}
