package sqlite_test

import (
	"context"
	"testing"

	"adytum/internal/core/documents/adapters/out/sqlite"
	"adytum/internal/core/documents/domain"
)

func TestAlbumRepository_SQLite_CRUD(t *testing.T) {
	db := setupAudioTestDB(t)
	ctx := context.Background()

	albumRepo := sqlite.NewAlbumRepository(db)

	// Create person
	res, err := db.ExecContext(ctx, `
		INSERT INTO persons (first_name, last_name, nickname, birth_date, email, tel, adress_first_line, adress_second_line, zip_code, city, country, password)
		VALUES ('Miles', 'Davis', 'Miles', '1926-05-26', 'miles@example.com', '123', 'Street', '', '75000', 'Paris', 'France', 'pass');
	`)
	if err != nil {
		t.Fatalf("insert person: %v", err)
	}
	personID, _ := res.LastInsertId()

	album := &domain.MusicAlbum{
		ID:             "album-1",
		Title:          "Kind of Blue",
		ArtistPersonID: personID,
		ReleaseYear:    1959,
		Genre:          "Modal Jazz",
		Description:    "Legendary jazz album",
	}

	if err := albumRepo.CreateAlbum(ctx, album); err != nil {
		t.Fatalf("create album: %v", err)
	}

	found, err := albumRepo.GetAlbumByID(ctx, "album-1")
	if err != nil {
		t.Fatalf("get album: %v", err)
	}
	if found.Title != "Kind of Blue" {
		t.Errorf("expected title Kind of Blue, got %s", found.Title)
	}
	if found.ArtistPersonID != personID {
		t.Errorf("expected artist person ID %d, got %d", personID, found.ArtistPersonID)
	}
	if found.ArtistName != "Miles" {
		t.Errorf("expected artist name Miles, got %s", found.ArtistName)
	}

	byTitle, err := albumRepo.FindAlbumByTitleAndArtist(ctx, "kind of blue", personID)
	if err != nil {
		t.Fatalf("find album by title and artist: %v", err)
	}
	if byTitle.ID != album.ID {
		t.Errorf("expected id %s, got %s", album.ID, byTitle.ID)
	}

	allAlbums, err := albumRepo.ListAlbums(ctx)
	if err != nil {
		t.Fatalf("list albums: %v", err)
	}
	if len(allAlbums) != 1 {
		t.Errorf("expected 1 album, got %d", len(allAlbums))
	}

	byArtist, err := albumRepo.ListAlbumsByArtist(ctx, personID)
	if err != nil {
		t.Fatalf("list albums by artist: %v", err)
	}
	if len(byArtist) != 1 {
		t.Errorf("expected 1 album by artist, got %d", len(byArtist))
	}

	album.Title = "Kind of Blue (50th Anniversary)"
	if err := albumRepo.UpdateAlbum(ctx, album); err != nil {
		t.Fatalf("update album: %v", err)
	}

	if err := albumRepo.DeleteAlbum(ctx, "album-1"); err != nil {
		t.Fatalf("delete album: %v", err)
	}
}
