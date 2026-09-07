package domain_test

import (
	"testing"

	"adytum/internal/core/documents/domain"
	contactsdomain "adytum/internal/shared/contacts/domain"
)

func TestAudioTrack_Validation(t *testing.T) {
	track := &domain.AudioTrack{
		ID:    "",
		Title: "Song Title",
	}
	if err := track.Validate(); err != domain.ErrInvalidTrackID {
		t.Errorf("expected ErrInvalidTrackID, got %v", err)
	}

	track.ID = "track-1"
	track.Title = "   "
	if err := track.Validate(); err != domain.ErrInvalidTrackTitle {
		t.Errorf("expected ErrInvalidTrackTitle, got %v", err)
	}

	track.Title = "One More Time"
	if err := track.Validate(); err != nil {
		t.Errorf("expected valid track, got %v", err)
	}
	if track.Kind != domain.KindMusic {
		t.Errorf("expected default KindMusic, got %v", track.Kind)
	}
}

func TestAudioTrack_FormattedDuration(t *testing.T) {
	track := domain.AudioTrack{DurationSeconds: 125}
	if got := track.FormattedDuration(); got != "2:05" {
		t.Errorf("expected '2:05', got %q", got)
	}

	track.DurationSeconds = 0
	if got := track.FormattedDuration(); got != "--:--" {
		t.Errorf("expected '--:--', got %q", got)
	}
}

func TestAudioTrack_DisplayArtistAndAlbum(t *testing.T) {
	track := domain.AudioTrack{
		Title: "Aerodynamic",
	}
	if got := track.DisplayArtist(); got != "Artiste inconnu" {
		t.Errorf("expected 'Artiste inconnu', got %q", got)
	}
	if got := track.DisplayAlbum(); got != "Album inconnu" {
		t.Errorf("expected 'Album inconnu', got %q", got)
	}

	track.ArtistName = "Daft Punk"
	track.AlbumTitle = "Discovery"
	if got := track.DisplayArtist(); got != "Daft Punk" {
		t.Errorf("expected 'Daft Punk', got %q", got)
	}
	if got := track.DisplayAlbum(); got != "Discovery" {
		t.Errorf("expected 'Discovery', got %q", got)
	}

	track.ArtistName = ""
	track.ArtistPerson = &contactsdomain.Person{NickName: "Thomas"}
	if got := track.DisplayArtist(); got != "Thomas" {
		t.Errorf("expected 'Thomas', got %q", got)
	}

	track.AlbumTitle = ""
	track.AlbumModel = &domain.MusicAlbum{Title: "Alive 2007"}
	if got := track.DisplayAlbum(); got != "Alive 2007" {
		t.Errorf("expected 'Alive 2007', got %q", got)
	}
}
