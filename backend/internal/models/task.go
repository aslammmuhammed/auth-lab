package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Task status is a small closed set. We keep the allowed values in one place so
// both the model and the service validate against the same source of truth.
const (
	StatusTodo       = "todo"
	StatusInProgress = "in_progress"
	StatusDone       = "done"
)

func IsValidStatus(s string) bool {
	switch s {
	case StatusTodo, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

// Task is our domain entity AND our GORM model. For a learning project keeping
// them as one struct is fine; in a stricter clean architecture you'd separate
// the persistence model from the domain model.
type Task struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"   json:"id"`
	Title       string    `gorm:"not null"               json:"title"`
	Description string    `                              json:"description"`
	Status      string    `gorm:"not null;default:todo"  json:"status"`
	CreatedAt   time.Time `                              json:"created_at"`
	UpdatedAt   time.Time `                              json:"updated_at"`
}

// BeforeCreate is a GORM hook. We generate the UUID in Go rather than relying on
// a Postgres function, so the same code works on any database.
func (t *Task) BeforeCreate(_ *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}
