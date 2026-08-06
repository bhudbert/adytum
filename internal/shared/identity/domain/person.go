package domain

import (
	"context"
	"errors"
	"time"
)

var ErrInvalidPersonInput = errors.New("person input is incomplete")

type Person struct {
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

// PersonRepository est le contrat que toute implémentation de persistance doit respecter.
type PersonRepository interface {
	List(context.Context) ([]Person, error)
	Create(context.Context, Person) (Person, error)
	FindByID(context.Context, int64) (Person, error)
	Update(context.Context, Person) (Person, error)
	Delete(context.Context, int64) error
}
