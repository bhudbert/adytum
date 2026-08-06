package domain

import (
	"context"
	"errors"
	"time"
)

var ErrInvalidProject = errors.New("project input is incomplete")

type Project struct {
	ID          int64
	Name        string
	Description string
	TypeID      int64
	CategoryID  int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ProjectRepository est le contrat que toute implémentation de persistance doit respecter.
type ProjectRepository interface {
	List(context.Context) ([]Project, error)
	Create(context.Context, Project) (Project, error)
	FindByID(context.Context, int64) (Project, error)
	Update(context.Context, Project) (Project, error)
	Delete(context.Context, int64) error
}
