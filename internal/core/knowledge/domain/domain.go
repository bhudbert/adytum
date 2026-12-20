package domain

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrDomainNotFound   = errors.New("domaine de connaissances introuvable")
	ErrEmptyDomainTitle = errors.New("le titre du domaine est obligatoire")
)

type KnowledgeDomain struct {
	ID           string     `json:"id"`
	Title        string     `json:"title"`
	Slug         string     `json:"slug"`
	Description  string     `json:"description"`
	Color        string     `json:"color"`
	DisplayOrder int        `json:"display_order"`
	BookCount    int        `json:"book_count,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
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
	return nil
}

type KnowledgeDomainRepository interface {
	Create(ctx context.Context, d *KnowledgeDomain) error
	GetByID(ctx context.Context, id string) (*KnowledgeDomain, error)
	Update(ctx context.Context, d *KnowledgeDomain) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]KnowledgeDomain, error)
}
