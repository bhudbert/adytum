package domain

import (
	"strings"
	"time"
)

// PersonAffiliation modélise l'historique et l'association temporelle d'une personne à une organisation.
type PersonAffiliation struct {
	ID                     string     `json:"id"`
	PersonID               int64      `json:"person_id"`
	OrganizationID         string     `json:"organization_id"`
	OrganizationName       string     `json:"organization_name,omitempty"`
	OrganizationBreadcrumb string     `json:"organization_breadcrumb,omitempty"`
	OrganizationType       string     `json:"organization_type,omitempty"`
	RoleOrTitle            string     `json:"role_or_title"`
	ContextNotes           string     `json:"context_notes"`
	StartDate              *time.Time `json:"start_date,omitempty"`
	EndDate                *time.Time `json:"end_date,omitempty"`
	IsCurrent              bool       `json:"is_current"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
	DeletedAt              *time.Time `json:"deleted_at,omitempty"`
}

func (a *PersonAffiliation) Validate() error {
	a.OrganizationID = strings.TrimSpace(a.OrganizationID)
	a.RoleOrTitle = strings.TrimSpace(a.RoleOrTitle)
	a.ContextNotes = strings.TrimSpace(a.ContextNotes)
	return nil
}

// OrganizationMember représente la vue d'un membre/contact rattaché à une organisation.
type OrganizationMember struct {
	AffiliationID    string     `json:"affiliation_id"`
	PersonID         int64      `json:"person_id"`
	OrganizationID   string     `json:"organization_id,omitempty"`
	OrganizationName string     `json:"organization_name,omitempty"`
	FirstName        string     `json:"first_name"`
	LastName         string     `json:"last_name"`
	NickName         string     `json:"nick_name,omitempty"`
	Email            string     `json:"email,omitempty"`
	Tel              string     `json:"tel,omitempty"`
	RoleOrTitle      string     `json:"role_or_title"`
	ContextNotes     string     `json:"context_notes"`
	StartDate        *time.Time `json:"start_date,omitempty"`
	EndDate          *time.Time `json:"end_date,omitempty"`
	IsCurrent        bool       `json:"is_current"`
}

func (m *OrganizationMember) FullName() string {
	name := strings.TrimSpace(m.FirstName + " " + m.LastName)
	if name == "" {
		return m.NickName
	}
	return name
}
