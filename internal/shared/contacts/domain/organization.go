package domain

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidOrganizationInput = errors.New("organization input is incomplete")
	ErrOrganizationNotFound     = errors.New("organization not found")
)

const (
	OrganizationKindCompany = "COMPANY"
	OrganizationKindTeam    = "TEAM"
	OrganizationKindGroup   = "GROUP"
	OrganizationKindOther   = "OTHER"
)

type Organization struct {
	ID                int64     `json:"id"`
	Name              string    `json:"name"`
	Kind              string    `json:"kind"`
	Email             string    `json:"email"`
	Phone             string    `json:"phone"`
	Website           string    `json:"website"`
	AddressFirstLine  string    `json:"address_first_line"`
	AddressSecondLine string    `json:"address_second_line"`
	ZipCode           string    `json:"zip_code"`
	City              string    `json:"city"`
	Country           string    `json:"country"`
	Description       string    `json:"description"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (o *Organization) Validate() error {
	o.Name = strings.TrimSpace(o.Name)
	if o.Name == "" {
		return ErrInvalidOrganizationInput
	}
	o.Kind = strings.TrimSpace(strings.ToUpper(o.Kind))
	if o.Kind == "" {
		o.Kind = OrganizationKindCompany
	}
	switch o.Kind {
	case OrganizationKindCompany, OrganizationKindTeam, OrganizationKindGroup, OrganizationKindOther:
		// Valid
	default:
		o.Kind = OrganizationKindOther
	}
	return nil
}

func (o Organization) DisplayKind() string {
	switch o.Kind {
	case OrganizationKindCompany:
		return "Société"
	case OrganizationKindTeam:
		return "Équipe"
	case OrganizationKindGroup:
		return "Groupe"
	default:
		return "Autre"
	}
}

type OrganizationRepository interface {
	List(context.Context) ([]Organization, error)
	Create(context.Context, Organization) (Organization, error)
	FindByID(context.Context, int64) (Organization, error)
	Update(context.Context, Organization) (Organization, error)
	Delete(context.Context, int64) error
}
