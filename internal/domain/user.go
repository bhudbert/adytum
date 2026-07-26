package domain

import (
	"context"
	"errors"
	"time"
)

var ErrInvalidUserInput = errors.New("user input is incomplete")

type User struct {
	ID               int64
	FirstName        string
	LastName         string
	NickName         string
	BirthDate        time.Time
	Email            string
	Tel              string
	AdressFirstLine  string
	AdressSecondLine string
	ZipCode          string
	City             string
	Country          string
	Password         string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// UserRepository est le contrat que toute implémentation de persistance doit respecter.
type UserRepository interface {
	List(context.Context) ([]User, error)
	Create(context.Context, User) (User, error)
	FindByID(context.Context, int64) (User, error)
	Update(context.Context, User) (User, error)
	Delete(context.Context, int64) error
}
