package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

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

type Task struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"   json:"id"`
	Title       string    `gorm:"not null"               json:"title"`
	Description string    `                              json:"description"`
	Status      string    `gorm:"not null;default:todo"  json:"status"`

	// OwnerID ties each task to the user who created it (Phase 1). The Owner
	// association tells GORM to create a REAL foreign key at the DB level:
	// tasks.owner_id -> users.id, with ON DELETE CASCADE so a user's tasks are
	// removed with them. `json:"-"` keeps the nested user out of the response.
	OwnerID uuid.UUID `gorm:"type:uuid;not null;index"    json:"owner_id"`
	Owner   User      `gorm:"constraint:OnDelete:CASCADE" json:"-"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (t *Task) BeforeCreate(_ *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}
