package repository

import (
	"auth-lab/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TaskRepository is the ONLY layer that knows about GORM/SQL. Every read/write
// is now scoped by ownerID so one user can never touch another user's tasks —
// this ownership check lives in the WHERE clause, at the data layer.
type TaskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) List(ownerID uuid.UUID) ([]models.Task, error) {
	var tasks []models.Task
	err := r.db.Where("owner_id = ?", ownerID).Order("created_at desc").Find(&tasks).Error
	return tasks, err
}

func (r *TaskRepository) GetByID(ownerID, id uuid.UUID) (*models.Task, error) {
	var task models.Task
	// Matching BOTH id and owner_id means "not mine" is indistinguishable from
	// "doesn't exist" — both return ErrRecordNotFound (a 404), so we don't leak
	// the existence of other users' tasks.
	if err := r.db.First(&task, "id = ? AND owner_id = ?", id, ownerID).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TaskRepository) Create(task *models.Task) error {
	return r.db.Create(task).Error
}

func (r *TaskRepository) Update(task *models.Task) error {
	return r.db.Save(task).Error
}

func (r *TaskRepository) Delete(ownerID, id uuid.UUID) error {
	return r.db.Delete(&models.Task{}, "id = ? AND owner_id = ?", id, ownerID).Error
}
