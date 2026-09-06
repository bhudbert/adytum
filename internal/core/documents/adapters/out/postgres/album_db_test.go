package postgres_test

import (
	"context"
	"testing"
	"time"

	documentpostgres "adytum/internal/core/documents/adapters/out/postgres"
	"adytum/internal/core/documents/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestPostgresAlbumRepository(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock new: %v", err)
	}
	defer db.Close()

	albumRepo := documentpostgres.NewAlbumRepository(db)
	ctx := context.Background()

	t.Run("Create and Get Album", func(t *testing.T) {
		album := &domain.MusicAlbum{
			ID:             "album-pg-1",
			Title:          "The Dark Side of the Moon",
			ArtistPersonID: 5,
			ReleaseYear:    1973,
			Genre:          "Progressive Rock",
			CoverImageID:   "doc-cover-1",
			Description:    "Iconic album",
		}

		mock.ExpectExec("INSERT INTO music_albums").
			WithArgs(
				album.ID, album.Title, album.ArtistPersonID, album.ReleaseYear,
				album.Genre, album.CoverImageID, album.Description,
			).
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := albumRepo.CreateAlbum(ctx, album); err != nil {
			t.Fatalf("create album: %v", err)
		}

		now := time.Now()
		mock.ExpectQuery("SELECT (.+) FROM music_albums a (.+) WHERE a.id = \\$1").
			WithArgs("album-pg-1").
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "title", "artist_person_id", "release_year",
				"genre", "cover_image_id", "description",
				"created_at", "updated_at",
				"first_name", "last_name", "nickname",
				"track_count", "total_duration",
			}).AddRow(
				album.ID, album.Title, album.ArtistPersonID, album.ReleaseYear,
				album.Genre, album.CoverImageID, album.Description,
				now, now,
				"Roger", "Waters", "Pink Floyd",
				10, 2580,
			))

		found, err := albumRepo.GetAlbumByID(ctx, "album-pg-1")
		if err != nil {
			t.Fatalf("get album: %v", err)
		}
		if found.Title != "The Dark Side of the Moon" {
			t.Errorf("expected title The Dark Side of the Moon, got %s", found.Title)
		}
		if found.TrackCount != 10 {
			t.Errorf("expected track count 10, got %d", found.TrackCount)
		}
		if found.ArtistName != "Pink Floyd" {
			t.Errorf("expected artist name Pink Floyd, got %s", found.ArtistName)
		}
	})

	t.Run("Find Album By Title And Artist", func(t *testing.T) {
		mock.ExpectQuery("SELECT id FROM music_albums WHERE LOWER\\(title\\) = LOWER\\(\\$1\\) AND artist_person_id = \\$2 LIMIT 1").
			WithArgs("The Dark Side of the Moon", int64(5)).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("album-pg-1"))

		now := time.Now()
		mock.ExpectQuery("SELECT (.+) FROM music_albums a (.+) WHERE a.id = \\$1").
			WithArgs("album-pg-1").
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "title", "artist_person_id", "release_year",
				"genre", "cover_image_id", "description",
				"created_at", "updated_at",
				"first_name", "last_name", "nickname",
				"track_count", "total_duration",
			}).AddRow(
				"album-pg-1", "The Dark Side of the Moon", int64(5), 1973,
				"Progressive Rock", "doc-cover-1", "Iconic album",
				now, now,
				"Roger", "Waters", "Pink Floyd",
				10, 2580,
			))

		found, err := albumRepo.FindAlbumByTitleAndArtist(ctx, "The Dark Side of the Moon", 5)
		if err != nil {
			t.Fatalf("find album: %v", err)
		}
		if found.ID != "album-pg-1" {
			t.Errorf("expected id album-pg-1, got %s", found.ID)
		}
	})

	t.Run("Update Album", func(t *testing.T) {
		album := &domain.MusicAlbum{
			ID:             "album-pg-1",
			Title:          "The Dark Side of the Moon (Remaster)",
			ArtistPersonID: 5,
			ReleaseYear:    2011,
			Genre:          "Progressive Rock",
			CoverImageID:   "doc-cover-2",
			Description:    "Remastered",
		}

		mock.ExpectExec("UPDATE music_albums").
			WithArgs(
				album.Title, album.ArtistPersonID, album.ReleaseYear,
				album.Genre, album.CoverImageID, album.Description, album.ID,
			).
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := albumRepo.UpdateAlbum(ctx, album); err != nil {
			t.Fatalf("update album: %v", err)
		}
	})

	t.Run("Delete Album", func(t *testing.T) {
		mock.ExpectExec("DELETE FROM music_albums WHERE id = \\$1").
			WithArgs("album-pg-1").
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := albumRepo.DeleteAlbum(ctx, "album-pg-1"); err != nil {
			t.Fatalf("delete album: %v", err)
		}
	})
}
