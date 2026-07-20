package domain

import (
	"context"
	"errors"
	"time"
)

var ErrInvalidTitle = errors.New("title is required")

type Task struct {
	ID        int64
	Title     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TaskRepository est le contrat que toute implémentation de persistance doit respecter.
type TaskRepository interface {
	List(context.Context) ([]Task, error)
	Create(context.Context, string) (Task, error)
	Delete(context.Context, int64) error
}
