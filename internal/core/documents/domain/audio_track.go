package domain

import (
	"context"
	"fmt"
	"strings"
	"time"

	identitydomain "adytum/internal/shared/identity/domain"
)

type AudioTrackKind string

const (
	KindGenericAudio AudioTrackKind = "GENERIC_AUDIO"
	KindMusic        AudioTrackKind = "MUSIC"
)

func (k AudioTrackKind) IsValid() bool {
	return k == KindGenericAudio || k == KindMusic
}

type AudioTrack struct {
	ID              string         `json:"id"`
	DocumentID      string         `json:"document_id"`
	Kind            AudioTrackKind `json:"kind"`
	Title           string         `json:"title"`
	DurationSeconds int            `json:"duration_seconds"`
	AlbumID         string         `json:"album_id,omitempty"`
	ArtistPersonID  int64          `json:"artist_person_id,omitempty"`
	TrackNumber     int            `json:"track_number,omitempty"`
	Genre           string         `json:"genre,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`

	// Legacy / Direct fields for fallback & tag extraction
	Artist string `json:"artist,omitempty"`
	Album  string `json:"album,omitempty"`
	Year   int    `json:"year,omitempty"`

	// Enriched presentation fields
	Document     *Document              `json:"document,omitempty"`
	AlbumModel   *MusicAlbum            `json:"album_model,omitempty"`
	ArtistPerson *identitydomain.Person `json:"artist_person,omitempty"`
	ArtistName   string                 `json:"artist_name,omitempty"`
	AlbumTitle   string                 `json:"album_title,omitempty"`
	CoverImageID string                 `json:"cover_image_id,omitempty"`
}

func (t *AudioTrack) Validate() error {
	if strings.TrimSpace(t.ID) == "" {
		return ErrInvalidTrackID
	}
	if strings.TrimSpace(t.Title) == "" {
		return ErrInvalidTrackTitle
	}
	if strings.TrimSpace(t.Artist) == "" {
		t.Artist = "Artiste inconnu"
	}
	if strings.TrimSpace(t.Album) == "" {
		t.Album = "Album inconnu"
	}
	if !t.Kind.IsValid() {
		t.Kind = KindMusic
	}
	return nil
}

func (t AudioTrack) FormattedDuration() string {
	if t.DurationSeconds <= 0 {
		return "--:--"
	}
	m := t.DurationSeconds / 60
	s := t.DurationSeconds % 60
	return fmt.Sprintf("%d:%02d", m, s)
}

func (t AudioTrack) DisplayArtist() string {
	if t.ArtistName != "" {
		return t.ArtistName
	}
	if t.ArtistPerson != nil {
		if strings.TrimSpace(t.ArtistPerson.NickName) != "" {
			return t.ArtistPerson.NickName
		}
		name := strings.TrimSpace(t.ArtistPerson.FirstName + " " + t.ArtistPerson.LastName)
		if name != "" {
			return name
		}
	}
	if strings.TrimSpace(t.Artist) != "" {
		return t.Artist
	}
	return "Artiste inconnu"
}

func (t AudioTrack) DisplayAlbum() string {
	if t.AlbumTitle != "" {
		return t.AlbumTitle
	}
	if t.AlbumModel != nil && t.AlbumModel.Title != "" {
		return t.AlbumModel.Title
	}
	if strings.TrimSpace(t.Album) != "" {
		return t.Album
	}
	return "Album inconnu"
}

type AudioTrackRepository interface {
	CreateTrack(ctx context.Context, track *AudioTrack) error
	GetTrackByID(ctx context.Context, id string) (*AudioTrack, error)
	GetTrackByDocumentID(ctx context.Context, docID string) (*AudioTrack, error)
	ListTracks(ctx context.Context, kind AudioTrackKind) ([]AudioTrack, error)
	ListTracksByAlbum(ctx context.Context, albumID string) ([]AudioTrack, error)
	ListTracksByArtist(ctx context.Context, artistPersonID int64) ([]AudioTrack, error)
	UpdateTrack(ctx context.Context, track *AudioTrack) error
	DeleteTrack(ctx context.Context, id string) error
}
