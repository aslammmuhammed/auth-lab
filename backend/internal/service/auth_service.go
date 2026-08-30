package service

import (
	"errors"
	"strings"

	"auth-lab/internal/auth"
	"auth-lab/internal/models"
	"auth-lab/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")
)

type AuthService struct {
	users  *repository.UserRepository
	roles  *repository.RoleRepository
	tokens *auth.TokenManager
}

func NewAuthService(users *repository.UserRepository, roles *repository.RoleRepository, tokens *auth.TokenManager) *AuthService {
	return &AuthService{users: users, roles: roles, tokens: tokens}
}

// Register creates a new account with a hashed password.
func (s *AuthService) Register(email, password string) (*models.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(password) < 8 {
		return nil, ErrInvalidInput // reused from task_service.go (same package)
	}

	// Is the email already used? A "not found" error here is the GOOD case.
	_, err := s.users.GetByEmail(email)
	if err == nil {
		return nil, ErrEmailTaken
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err // a real DB error, not just "absent"
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{Email: email, PasswordHash: hash}
	if err := s.users.Create(user); err != nil {
		return nil, err
	}

	// Grant the default role (member). Users are never created role-less.
	role, err := s.roles.GetByName(models.DefaultRole)
	if err != nil {
		return nil, err
	}
	if err := s.users.AddRole(user, role); err != nil {
		return nil, err
	}
	return user, nil
}

// Login verifies credentials and returns the user plus a freshly signed JWT.
func (s *AuthService) Login(email, password string) (*models.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.users.GetByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// IMPORTANT: same error whether the email is unknown or the
			// password is wrong. Distinct messages would let an attacker
			// enumerate which emails have accounts.
			return nil, "", ErrInvalidCredentials
		}
		return nil, "", err
	}

	if !auth.CheckPassword(user.PasswordHash, password) {
		return nil, "", ErrInvalidCredentials
	}

	token, err := s.tokens.Generate(user.ID)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}

// GetByID backs the /me endpoint once a token has been verified. The user comes
// back with roles preloaded (see UserRepository.GetByID).
func (s *AuthService) GetByID(id uuid.UUID) (*models.User, error) {
	user, err := s.users.GetByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserNotFound
	}
	return user, err
}

// GetPermissions returns the flattened permission names for a user, so /me can
// tell the frontend what the current user is allowed to do (Phase 3 uses this
// to hide/show buttons — while the backend still enforces every check).
func (s *AuthService) GetPermissions(id uuid.UUID) ([]string, error) {
	return s.users.GetPermissions(id)
}
