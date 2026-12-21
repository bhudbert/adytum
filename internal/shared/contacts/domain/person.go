package domain

import (
	"context"
	"errors"
	"strings"
	"time"
)

var ErrInvalidPersonInput = errors.New("person input is incomplete")

type Person struct {
	ID               int64     `json:"id"`
	OrganizationID   string    `json:"organization_id,omitempty"`
	OrganizationName string    `json:"organization_name,omitempty"`
	FirstName        string    `json:"first_name"`
	LastName         string    `json:"last_name"`
	NickName         string    `json:"nick_name"`
	BirthDate        time.Time `json:"birth_date"`
	Email            string    `json:"email"`
	Tel              string    `json:"tel"`
	AdressFirstLine  string    `json:"adress_first_line"`
	AdressSecondLine string    `json:"adress_second_line"`
	ZipCode          string    `json:"zip_code"`
	City             string    `json:"city"`
	Country          string    `json:"country"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (p *Person) FullName() string {
	name := strings.TrimSpace(p.FirstName + " " + p.LastName)
	if name == "" {
		return p.NickName
	}
	return name
}

func (p *Person) Validate() error {
	p.FirstName = strings.TrimSpace(p.FirstName)
	p.LastName = strings.TrimSpace(p.LastName)
	if p.FirstName == "" || p.LastName == "" {
		return ErrInvalidPersonInput
	}
	p.OrganizationID = strings.TrimSpace(p.OrganizationID)
	p.NickName = strings.TrimSpace(p.NickName)
	p.Email = strings.TrimSpace(p.Email)
	p.Tel = strings.TrimSpace(p.Tel)
	p.AdressFirstLine = strings.TrimSpace(p.AdressFirstLine)
	p.AdressSecondLine = strings.TrimSpace(p.AdressSecondLine)
	p.ZipCode = strings.TrimSpace(p.ZipCode)
	p.City = strings.TrimSpace(p.City)
	p.Country = strings.TrimSpace(p.Country)
	return nil
}

// PersonRepository est le contrat que toute implémentation de persistance doit respecter.
type PersonRepository interface {
	List(context.Context) ([]Person, error)
	ListByOrganization(context.Context, string) ([]Person, error)
	Create(context.Context, Person) (Person, error)
	FindByID(context.Context, int64) (Person, error)
	Update(context.Context, Person) (Person, error)
	Delete(context.Context, int64) error

	// Affiliations et parcours organisationnel
	GetAffiliationsByPerson(ctx context.Context, personID int64) ([]PersonAffiliation, error)
	GetMembersByOrganization(ctx context.Context, orgID string, currentOnly bool) ([]OrganizationMember, error)
	AddAffiliation(ctx context.Context, aff PersonAffiliation) error
	UpdateAffiliation(ctx context.Context, aff PersonAffiliation) error
	DeleteAffiliation(ctx context.Context, personID int64, affID string) error
	EndCurrentAffiliation(ctx context.Context, personID int64, endDate time.Time) error
}
