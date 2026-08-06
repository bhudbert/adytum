package domain

import (
	"context"
	"errors"
	"time"
)

var ErrInvalidTitle = errors.New("title is required")

type Task struct {
	ID         int64
	Title      string
	ProjectID  int64 // Référence au projet parent
	TypeID     int64 // Référence au type générique
	CategoryID int64 // Référence à la catégorie générique
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// TaskRepository est le contrat que toute implémentation de persistance doit respecter.
type TaskRepository interface {
	List(context.Context) ([]Task, error)
	ListByProject(context.Context, int64) ([]Task, error) // Récupère les tâches d'un projet
	Create(context.Context, string, int64) (Task, error)  // title, projectID
	FindByID(context.Context, int64) (Task, error)
	Update(context.Context, Task) (Task, error)
	Delete(context.Context, int64) error
}
