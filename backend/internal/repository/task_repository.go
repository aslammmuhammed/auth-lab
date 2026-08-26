package repository

import (
	"auth-lab/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TaskRepository is the ONLY layer that knows about GORM/SQL. Handlers and
// services never touch *gorm.DB directly. This keeps persistence swappable and
// makes the service easy to unit-test with a fake repo.
type TaskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) List() ([]models.Task, error) {
	var tasks []models.Task
	err := r.db.Order("created_at desc").Find(&tasks).Error
	return tasks, err
}

func (r *TaskRepository) GetByID(id uuid.UUID) (*models.Task, error) {
	var task models.Task
	if err := r.db.First(&task, "id = ?", id).Error; err != nil {
		return nil, err // may be gorm.ErrRecordNotFound; the service interprets it
	}
	return &task, nil
}

func (r *TaskRepository) Create(task *models.Task) error {
	return r.db.Create(task).Error
}

func (r *TaskRepository) Update(task *models.Task) error {
	return r.db.Save(task).Error
}

func (r *TaskRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Task{}, "id = ?", id).Error
}
