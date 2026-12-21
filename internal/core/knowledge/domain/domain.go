package domain

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrDomainNotFound      = errors.New("domaine de connaissances introuvable")
	ErrEmptyDomainTitle    = errors.New("le titre du domaine est obligatoire")
	ErrInvalidDomainParent = errors.New("un domaine ne peut pas être son propre parent")
)

type KnowledgeDomain struct {
	ID           string     `json:"id"`
	ParentID     *string    `json:"parent_id,omitempty"`
	Title        string     `json:"title"`
	Slug         string     `json:"slug"`
	Description  string     `json:"description"`
	Color        string     `json:"color"`
	Icon         string     `json:"icon"`
	DisplayOrder int        `json:"display_order"`
	BookCount    int        `json:"book_count,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}

func (d KnowledgeDomain) ParentIDValue() string {
	if d.ParentID == nil {
		return ""
	}
	return *d.ParentID
}

func (d *KnowledgeDomain) Validate() error {
	d.Title = strings.TrimSpace(d.Title)
	if d.Title == "" {
		return ErrEmptyDomainTitle
	}
	d.Description = strings.TrimSpace(d.Description)
	d.Color = strings.TrimSpace(d.Color)
	if d.Color == "" {
		d.Color = "#4f46e5"
	}
	d.Icon = strings.TrimSpace(d.Icon)
	if d.ParentID != nil {
		trimmed := strings.TrimSpace(*d.ParentID)
		if trimmed == "" {
			d.ParentID = nil
		} else {
			if d.ID != "" && trimmed == d.ID {
				return ErrInvalidDomainParent
			}
			d.ParentID = &trimmed
		}
	}
	return nil
}

type KnowledgeDomainRepository interface {
	Create(ctx context.Context, d *KnowledgeDomain) error
	GetByID(ctx context.Context, id string) (*KnowledgeDomain, error)
	Update(ctx context.Context, d *KnowledgeDomain) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]KnowledgeDomain, error)
}
