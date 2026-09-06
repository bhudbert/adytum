package domain_test

import (
	"testing"
	"time"

	"adytum/internal/core/documents/domain"
)

func TestAudioTrackValidation(t *testing.T) {
	track := &domain.AudioTrack{
		ID:        "track-1",
		Title:     "Song Title",
		Artist:    "",
		Album:     "",
		CreatedAt: time.Now(),
	}

	if err := track.Validate(); err != nil {
		t.Fatalf("expected valid track, got error: %v", err)
	}

	if track.Artist != "Artiste inconnu" {
		t.Errorf("expected default artist, got %s", track.Artist)
	}
	if track.Album != "Album inconnu" {
		t.Errorf("expected default album, got %s", track.Album)
	}

	track.Title = ""
	if err := track.Validate(); err != domain.ErrInvalidTrackTitle {
		t.Errorf("expected ErrInvalidTrackTitle, got %v", err)
	}

	track.ID = ""
	if err := track.Validate(); err != domain.ErrInvalidTrackID {
		t.Errorf("expected ErrInvalidTrackID, got %v", err)
	}
}

func TestFormattedDuration(t *testing.T) {
	track := domain.AudioTrack{DurationSeconds: 195}
	if d := track.FormattedDuration(); d != "3:15" {
		t.Errorf("expected 3:15, got %s", d)
	}

	album := domain.AlbumSummary{TotalDurationSeconds: 3720}
	if d := album.FormattedTotalDuration(); d != "1h 2min" {
		t.Errorf("expected 1h 2min, got %s", d)
	}
}

func TestEntryAudioAttachmentValidation(t *testing.T) {
	att := &domain.EntryAudioAttachment{
		ID:         "att-1",
		EntryID:    42,
		DocumentID: "doc-1",
		Label:      "",
	}

	if err := att.Validate(); err != nil {
		t.Fatalf("expected valid attachment, got: %v", err)
	}
	if att.Label != "Extrait audio" {
		t.Errorf("expected default label, got %s", att.Label)
	}

	att.EntryID = 0
	if err := att.Validate(); err != domain.ErrInvalidEntryID {
		t.Errorf("expected ErrInvalidEntryID, got %v", err)
	}
}
