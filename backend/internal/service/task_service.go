package service

import (
	"errors"
	"strings"

	"auth-lab/internal/models"
	"auth-lab/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Domain errors. The handler maps these to HTTP status codes, so the service
// stays HTTP-agnostic (it doesn't import gin or net/http).
var (
	ErrTaskNotFound = errors.New("task not found")
	ErrInvalidInput = errors.New("invalid input")
)

type CreateTaskInput struct {
	Title       string
	Description string
}

type UpdateTaskInput struct {
	Title       *string // nil = "don't change this field" (partial update)
	Description *string
	Status      *string
}

type TaskService struct {
	repo *repository.TaskRepository
}

func NewTaskService(repo *repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

// Every method now takes ownerID (the authenticated user) so business logic is
// always scoped to the caller. The handler pulls ownerID off the gin context.
func (s *TaskService) List(ownerID uuid.UUID) ([]models.Task, error) {
	return s.repo.List(ownerID)
}

func (s *TaskService) Get(ownerID, id uuid.UUID) (*models.Task, error) {
	task, err := s.repo.GetByID(ownerID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTaskNotFound
	}
	return task, err
}

func (s *TaskService) Create(ownerID uuid.UUID, in CreateTaskInput) (*models.Task, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, ErrInvalidInput
	}

	task := &models.Task{
		Title:       title,
		Description: in.Description,
		Status:      models.StatusTodo,
		OwnerID:     ownerID, // stamp the creator
	}
	if err := s.repo.Create(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) Update(ownerID, id uuid.UUID, in UpdateTaskInput) (*models.Task, error) {
	task, err := s.Get(ownerID, id) // 404s if it isn't the caller's task
	if err != nil {
		return nil, err
	}

	if in.Title != nil {
		title := strings.TrimSpace(*in.Title)
		if title == "" {
			return nil, ErrInvalidInput
		}
		task.Title = title
	}
	if in.Description != nil {
		task.Description = *in.Description
	}
	if in.Status != nil {
		if !models.IsValidStatus(*in.Status) {
			return nil, ErrInvalidInput
		}
		task.Status = *in.Status
	}

	if err := s.repo.Update(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) Delete(ownerID, id uuid.UUID) error {
	if _, err := s.Get(ownerID, id); err != nil {
		return err
	}
	return s.repo.Delete(ownerID, id)
}
