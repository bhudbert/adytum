package domain

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	contactsdomain "adytum/internal/shared/contacts/domain"
)

var (
	ErrInvalidAlbumID    = errors.New("identifiant d'album invalide")
	ErrInvalidAlbumTitle = errors.New("le titre de l'album est requis")
	ErrAlbumNotFound     = errors.New("album introuvable")
)

type MusicAlbum struct {
	ID             string    `json:"id"`
	Title          string    `json:"title"`
	ArtistPersonID int64     `json:"artist_person_id,omitempty"`
	ReleaseYear    int       `json:"release_year,omitempty"`
	Genre          string    `json:"genre,omitempty"`
	CoverImageID   string    `json:"cover_image_id,omitempty"`
	Description    string    `json:"description,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	// Enriched fields for presentation
	ArtistPerson         *contactsdomain.Person `json:"artist_person,omitempty"`
	ArtistName           string                 `json:"artist_name,omitempty"`
	CoverImage           *Document              `json:"cover_image,omitempty"`
	TrackCount           int                    `json:"track_count"`
	TotalDurationSeconds int                    `json:"total_duration_seconds"`
}

func (a *MusicAlbum) Validate() error {
	if strings.TrimSpace(a.ID) == "" {
		return ErrInvalidAlbumID
	}
	if strings.TrimSpace(a.Title) == "" {
		return ErrInvalidAlbumTitle
	}
	return nil
}

func (a MusicAlbum) FormattedTotalDuration() string {
	if a.TotalDurationSeconds <= 0 {
		return ""
	}
	h := a.TotalDurationSeconds / 3600
	m := (a.TotalDurationSeconds % 3600) / 60
	if h > 0 {
		return fmt.Sprintf("%dh %dmin", h, m)
	}
	return fmt.Sprintf("%d min", m)
}

func (a MusicAlbum) DisplayArtist() string {
	if a.ArtistName != "" {
		return a.ArtistName
	}
	if a.ArtistPerson != nil {
		if strings.TrimSpace(a.ArtistPerson.NickName) != "" {
			return a.ArtistPerson.NickName
		}
		name := strings.TrimSpace(a.ArtistPerson.FirstName + " " + a.ArtistPerson.LastName)
		if name != "" {
			return name
		}
	}
	return "Artiste inconnu"
}

type AlbumRepository interface {
	CreateAlbum(ctx context.Context, album *MusicAlbum) error
	GetAlbumByID(ctx context.Context, id string) (*MusicAlbum, error)
	FindAlbumByTitleAndArtist(ctx context.Context, title string, artistPersonID int64) (*MusicAlbum, error)
	ListAlbums(ctx context.Context) ([]MusicAlbum, error)
	ListAlbumsByArtist(ctx context.Context, artistPersonID int64) ([]MusicAlbum, error)
	UpdateAlbum(ctx context.Context, album *MusicAlbum) error
	DeleteAlbum(ctx context.Context, id string) error
}
