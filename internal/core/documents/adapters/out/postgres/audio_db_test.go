package postgres_test

import (
	"context"
	"testing"
	"time"

	documentpostgres "adytum/internal/core/documents/adapters/out/postgres"
	"adytum/internal/core/documents/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestPostgresAudioRepository(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock new: %v", err)
	}
	defer db.Close()

	audioRepo := documentpostgres.NewAudioRepository(db)
	entryAudioRepo := documentpostgres.NewEntryAudioRepository(db)
	ctx := context.Background()

	t.Run("Create and Get Track", func(t *testing.T) {
		track := &domain.AudioTrack{
			ID:              "track-pg-1",
			DocumentID:      "doc-1",
			Kind:            domain.KindMusic,
			Title:           "Echoes",
			Artist:          "Pink Floyd",
			Album:           "Meddle",
			AlbumID:         "album-1",
			ArtistPersonID:  5,
			TrackNumber:     6,
			DurationSeconds: 1415,
			Genre:           "Progressive Rock",
			Year:            1971,
			CoverImageID:    "cover-1",
		}

		mock.ExpectExec("INSERT INTO audio_tracks").
			WithArgs(
				track.ID, track.DocumentID, string(track.Kind), track.Title, track.Artist, track.Album,
				track.AlbumID, track.ArtistPersonID,
				track.TrackNumber, track.DurationSeconds, track.Genre, track.Year,
				track.CoverImageID, true,
			).
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := audioRepo.CreateTrack(ctx, track); err != nil {
			t.Fatalf("create track: %v", err)
		}

		now := time.Now()
		mock.ExpectQuery("SELECT (.+) FROM audio_tracks t (.+) WHERE t.id = \\$1").
			WithArgs("track-pg-1").
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "document_id", "kind", "title", "artist", "album", "album_id", "artist_person_id",
				"track_number", "duration_seconds", "genre", "year", "cover_image_id", "created_at", "updated_at",
				"album_title", "album_cover", "first_name", "last_name", "nickname",
			}).AddRow(
				track.ID, track.DocumentID, string(track.Kind), track.Title, track.Artist, track.Album,
				track.AlbumID, track.ArtistPersonID,
				track.TrackNumber, track.DurationSeconds, track.Genre, track.Year,
				track.CoverImageID, now, now,
				"Meddle", "cover-1", "Pink", "Floyd", "PF",
			))

		found, err := audioRepo.GetTrackByID(ctx, "track-pg-1")
		if err != nil {
			t.Fatalf("get track: %v", err)
		}
		if found.Title != "Echoes" {
			t.Errorf("expected title Echoes, got %s", found.Title)
		}
		if found.Kind != domain.KindMusic {
			t.Errorf("expected kind MUSIC, got %s", found.Kind)
		}
		if found.ArtistPersonID != 5 {
			t.Errorf("expected artistPersonID 5, got %d", found.ArtistPersonID)
		}
	})

	t.Run("Entry Audio Attachment", func(t *testing.T) {
		att := &domain.EntryAudioAttachment{
			ID:           "att-pg-1",
			EntryID:      10,
			DocumentID:   "doc-1",
			Label:        "Sample Intro",
			DisplayOrder: 1,
		}

		mock.ExpectExec("INSERT INTO entry_audio_attachments").
			WithArgs(att.ID, att.EntryID, att.DocumentID, att.Label, att.DisplayOrder).
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := entryAudioRepo.CreateAttachment(ctx, att); err != nil {
			t.Fatalf("create attachment: %v", err)
		}

		now := time.Now()
		mock.ExpectQuery("SELECT (.+) FROM entry_audio_attachments a (.+) WHERE a.entry_id = \\$1").
			WithArgs(int64(10)).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "entry_id", "document_id", "label", "display_order", "created_at",
				"title", "original_filename", "file_type", "mime_type", "file_path", "file_size",
				"track_id", "track_title", "artist", "album", "duration_seconds", "cover_image_id",
			}).AddRow(
				att.ID, att.EntryID, att.DocumentID, att.Label, att.DisplayOrder, now,
				"Audio Doc", "sample.mp3", "AUDIO", "audio/mpeg", "/uploads/sample.mp3", int64(1024),
				"track-pg-1", "Echoes", "Pink Floyd", "Meddle", 1415, "cover-1",
			))

		list, err := entryAudioRepo.ListAttachmentsByEntry(ctx, 10)
		if err != nil {
			t.Fatalf("list attachments: %v", err)
		}
		if len(list) != 1 || list[0].Label != "Sample Intro" {
			t.Errorf("unexpected attachments list: %+v", list)
		}
	})
}
