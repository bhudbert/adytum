package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidGalleryID    = errors.New("identifiant de galerie invalide")
	ErrInvalidGalleryTitle = errors.New("le titre de la galerie est requis")
	ErrGalleryNotFound     = errors.New("galerie introuvable")
)

type Gallery struct {
	ID           string     `json:"id"`
	Title        string     `json:"title"`
	Description  string     `json:"description,omitempty"`
	CategoryID   int64      `json:"category_id,omitempty"`
	CategoryName string     `json:"category_name,omitempty"`
	CoverImageID string     `json:"cover_image_id,omitempty"`
	ImagesCount  int        `json:"images_count,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}

func (g *Gallery) Validate() error {
	if strings.TrimSpace(g.ID) == "" {
		return ErrInvalidGalleryID
	}
	if strings.TrimSpace(g.Title) == "" {
		return ErrInvalidGalleryTitle
	}
	return nil
}
