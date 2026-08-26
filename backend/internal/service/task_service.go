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

// Input structs are the service's own contract. The handler translates HTTP
// request bodies into these, so the service never sees gin.Context.
type CreateTaskInput struct {
	Title       string
	Description string
}

type UpdateTaskInput struct {
	Title       *string // nil = "don't change this field" (partial update)
	Description *string
	Status      *string
}

// TaskService holds business rules: validation, defaults, orchestration.
type TaskService struct {
	repo *repository.TaskRepository
}

func NewTaskService(repo *repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) List() ([]models.Task, error) {
	return s.repo.List()
}

func (s *TaskService) Get(id uuid.UUID) (*models.Task, error) {
	task, err := s.repo.GetByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTaskNotFound
	}
	return task, err
}

func (s *TaskService) Create(in CreateTaskInput) (*models.Task, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, ErrInvalidInput
	}

	task := &models.Task{
		Title:       title,
		Description: in.Description,
		Status:      models.StatusTodo,
	}
	if err := s.repo.Create(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) Update(id uuid.UUID, in UpdateTaskInput) (*models.Task, error) {
	task, err := s.Get(id)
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

func (s *TaskService) Delete(id uuid.UUID) error {
	if _, err := s.Get(id); err != nil {
		return err // surfaces ErrTaskNotFound instead of silently deleting nothing
	}
	return s.repo.Delete(id)
}
