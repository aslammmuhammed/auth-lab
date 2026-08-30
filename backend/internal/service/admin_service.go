package service

import (
	"errors"

	"auth-lab/internal/models"
	"auth-lab/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrRoleNotFound = errors.New("role not found")

// AdminService backs the admin-only user-management endpoints. It orchestrates
// the user and role repositories; the RBAC gate itself lives in the middleware.
type AdminService struct {
	users *repository.UserRepository
	roles *repository.RoleRepository
}

func NewAdminService(users *repository.UserRepository, roles *repository.RoleRepository) *AdminService {
	return &AdminService{users: users, roles: roles}
}

func (s *AdminService) ListUsers() ([]models.User, error) {
	return s.users.ListAll()
}

func (s *AdminService) AssignRole(userID uuid.UUID, roleName string) error {
	user, role, err := s.resolve(userID, roleName)
	if err != nil {
		return err
	}
	return s.users.AddRole(user, role)
}

func (s *AdminService) RemoveRole(userID uuid.UUID, roleName string) error {
	user, role, err := s.resolve(userID, roleName)
	if err != nil {
		return err
	}
	return s.users.RemoveRole(user, role)
}

// resolve loads the user and role, mapping "not found" to domain errors.
func (s *AdminService) resolve(userID uuid.UUID, roleName string) (*models.User, *models.Role, error) {
	user, err := s.users.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrUserNotFound
		}
		return nil, nil, err
	}
	role, err := s.roles.GetByName(roleName)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrRoleNotFound
		}
		return nil, nil, err
	}
	return user, role, nil
}
