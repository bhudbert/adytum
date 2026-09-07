package domain_test

import (
	"testing"

	"adytum/internal/core/documents/domain"
	contactsdomain "adytum/internal/shared/contacts/domain"
)

func TestMusicAlbum_Validation(t *testing.T) {
	album := &domain.MusicAlbum{
		ID:    "",
		Title: "Abbey Road",
	}
	if err := album.Validate(); err != domain.ErrInvalidAlbumID {
		t.Errorf("expected ErrInvalidAlbumID, got %v", err)
	}

	album.ID = "album-1"
	album.Title = "   "
	if err := album.Validate(); err != domain.ErrInvalidAlbumTitle {
		t.Errorf("expected ErrInvalidAlbumTitle, got %v", err)
	}

	album.Title = "Abbey Road"
	if err := album.Validate(); err != nil {
		t.Errorf("expected valid album, got %v", err)
	}
}

func TestMusicAlbum_DisplayArtist(t *testing.T) {
	album := domain.MusicAlbum{
		ID:    "album-1",
		Title: "Discovery",
	}
	if got := album.DisplayArtist(); got != "Artiste inconnu" {
		t.Errorf("expected 'Artiste inconnu', got %q", got)
	}

	album.ArtistName = "Daft Punk"
	if got := album.DisplayArtist(); got != "Daft Punk" {
		t.Errorf("expected 'Daft Punk', got %q", got)
	}

	album.ArtistName = ""
	album.ArtistPerson = &contactsdomain.Person{
		NickName:  "DaftPunk",
		FirstName: "Guy-Manuel",
		LastName:  "de Homem-Christo",
	}
	if got := album.DisplayArtist(); got != "DaftPunk" {
		t.Errorf("expected 'DaftPunk', got %q", got)
	}

	album.ArtistPerson.NickName = ""
	if got := album.DisplayArtist(); got != "Guy-Manuel de Homem-Christo" {
		t.Errorf("expected 'Guy-Manuel de Homem-Christo', got %q", got)
	}
}

func TestMusicAlbum_FormattedTotalDuration(t *testing.T) {
	album := domain.MusicAlbum{
		TotalDurationSeconds: 150, // 2m 30s
	}
	if got := album.FormattedTotalDuration(); got != "2 min" {
		t.Errorf("expected '2 min', got %q", got)
	}

	album.TotalDurationSeconds = 3720 // 1h 2m
	if got := album.FormattedTotalDuration(); got != "1h 2min" {
		t.Errorf("expected '1h 2min', got %q", got)
	}

	album.TotalDurationSeconds = 0
	if got := album.FormattedTotalDuration(); got != "" {
		t.Errorf("expected empty string, got %q", got)
	}
}
