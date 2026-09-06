package domain

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

var (
	ErrInvalidTrackID       = errors.New("identifiant de piste audio invalide")
	ErrInvalidTrackTitle    = errors.New("le titre de la piste audio est requis")
	ErrTrackNotFound        = errors.New("piste audio introuvable")
	ErrInvalidAttachmentID  = errors.New("identifiant de pièce jointe audio invalide")
	ErrInvalidAttachmentDoc = errors.New("document audio invalide pour la pièce jointe")
	ErrInvalidEntryID       = errors.New("identifiant de fiche de connaissances invalide")
)

// AudioTrack is defined in audio_track.go

type EntryAudioAttachment struct {
	ID           string    `json:"id"`
	EntryID      int64     `json:"entry_id"`
	DocumentID   string    `json:"document_id"`
	Label        string    `json:"label"`
	DisplayOrder int       `json:"display_order"`
	CreatedAt    time.Time `json:"created_at"`

	// Enriched fields for presentation
	Track    *AudioTrack `json:"track,omitempty"`
	Document *Document   `json:"document,omitempty"`
}

func (a *EntryAudioAttachment) Validate() error {
	if strings.TrimSpace(a.ID) == "" {
		return ErrInvalidAttachmentID
	}
	if a.EntryID <= 0 {
		return ErrInvalidEntryID
	}
	if strings.TrimSpace(a.DocumentID) == "" {
		return ErrInvalidAttachmentDoc
	}
	if strings.TrimSpace(a.Label) == "" {
		a.Label = "Extrait audio"
	}
	return nil
}

type AlbumSummary struct {
	Album                string `json:"album"`
	Artist               string `json:"artist"`
	Year                 int    `json:"year,omitempty"`
	CoverImageID         string `json:"cover_image_id,omitempty"`
	TrackCount           int    `json:"track_count"`
	TotalDurationSeconds int    `json:"total_duration_seconds"`
}

func (a AlbumSummary) FormattedTotalDuration() string {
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

type ArtistSummary struct {
	Artist     string `json:"artist"`
	AlbumCount int    `json:"album_count"`
	TrackCount int    `json:"track_count"`
}

type ExtractedCoverImage struct {
	Data     []byte
	MimeType string
	Format   string
}

type ExtractedAudioMetadata struct {
	Title           string
	Artist          string
	Album           string
	TrackNumber     int
	DurationSeconds int
	Genre           string
	Year            int
	CoverImage      *ExtractedCoverImage
}

type AudioTagExtractor interface {
	Extract(r io.ReadSeeker) (*ExtractedAudioMetadata, error)
}

type AudioRepository = AudioTrackRepository

type EntryAudioRepository interface {
	CreateAttachment(ctx context.Context, att *EntryAudioAttachment) error
	ListAttachmentsByEntry(ctx context.Context, entryID int64) ([]EntryAudioAttachment, error)
	DeleteAttachment(ctx context.Context, id string) error
	DeleteAttachmentByDocAndEntry(ctx context.Context, entryID int64, docID string) error
}
