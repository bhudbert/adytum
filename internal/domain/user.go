package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrInvalidUserName  = errors.New("name is required")
	ErrInvalidUserEmail = errors.New("email is required")
)

type User struct {
	ID        int64
	Name      string
	Email     string
	CreatedAt time.Time
}

// UserRepository est le contrat que toute implémentation de persistance doit respecter.
type UserRepository interface {
	List(context.Context) ([]User, error)
	Create(context.Context, string, string) (User, error)
	FindByID(context.Context, int64) (User, error)
}

