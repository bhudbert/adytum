package sqlite_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"adytum/internal/core/documents/adapters/out/sqlite"
	"adytum/internal/core/documents/domain"
	sharedsqlite "adytum/internal/shared/sqlite"
)

func setupAudioTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()
	if err := sharedsqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure all schemas: %v", err)
	}
	return db
}

func TestAudioRepository_SQLite_CRUD(t *testing.T) {
	db := setupAudioTestDB(t)
	ctx := context.Background()

	docRepo := sqlite.NewDocumentRepository(db)
	audioRepo := sqlite.NewAudioRepository(db)
	albumRepo := sqlite.NewAlbumRepository(db)

	// Create person for artist
	res, err := db.ExecContext(ctx, `
		INSERT INTO persons (first_name, last_name, nickname, birth_date, email, tel, adress_first_line, adress_second_line, zip_code, city, country, password)
		VALUES ('David', 'Gilmour', 'Pink Floyd', '1946-03-06', 'david@example.com', '123', 'Street', '', '75000', 'London', 'UK', 'pass');
	`)
	if err != nil {
		t.Fatalf("insert person: %v", err)
	}
	personID, _ := res.LastInsertId()

	// Create album
	album := &domain.MusicAlbum{
		ID:             "album-sq-1",
		Title:          "The Dark Side of the Moon",
		ArtistPersonID: personID,
		ReleaseYear:    1973,
		Genre:          "Progressive Rock",
	}
	if err := albumRepo.CreateAlbum(ctx, album); err != nil {
		t.Fatalf("create album: %v", err)
	}

	doc := &domain.Document{
		ID:               "doc-audio-1",
		Title:            "Time",
		OriginalFilename: "time.mp3",
		FileType:         domain.FileTypeAudio,
		MimeType:         "audio/mpeg",
		FilePath:         "/uploads/audio/time.mp3",
		FileSize:         1024,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	if err := docRepo.Create(ctx, doc); err != nil {
		t.Fatalf("create document: %v", err)
	}

	track := &domain.AudioTrack{
		ID:              "track-1",
		DocumentID:      doc.ID,
		Kind:            domain.KindMusic,
		Title:           "Time",
		Artist:          "Pink Floyd",
		Album:           "The Dark Side of the Moon",
		AlbumID:         album.ID,
		ArtistPersonID:  personID,
		TrackNumber:     4,
		DurationSeconds: 425,
		Genre:           "Progressive Rock",
		Year:            1973,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := audioRepo.CreateTrack(ctx, track); err != nil {
		t.Fatalf("create audio track: %v", err)
	}

	found, err := audioRepo.GetTrackByID(ctx, "track-1")
	if err != nil {
		t.Fatalf("get track by id: %v", err)
	}
	if found.Title != "Time" || found.DurationSeconds != 425 {
		t.Errorf("unexpected track data: %+v", found)
	}
	if found.Kind != domain.KindMusic {
		t.Errorf("expected Kind MUSIC, got %s", found.Kind)
	}
	if found.ArtistPersonID != personID {
		t.Errorf("expected personID %d, got %d", personID, found.ArtistPersonID)
	}
	if found.AlbumTitle != "The Dark Side of the Moon" {
		t.Errorf("expected AlbumTitle %s, got %s", album.Title, found.AlbumTitle)
	}

	byDoc, err := audioRepo.GetTrackByDocumentID(ctx, doc.ID)
	if err != nil {
		t.Fatalf("get track by doc id: %v", err)
	}
	if byDoc.ID != track.ID {
		t.Errorf("expected track id %s, got %s", track.ID, byDoc.ID)
	}

	musicTracks, err := audioRepo.ListTracks(ctx, domain.KindMusic)
	if err != nil {
		t.Fatalf("list music tracks: %v", err)
	}
	if len(musicTracks) != 1 {
		t.Errorf("expected 1 music track, got %d", len(musicTracks))
	}

	genericTracks, err := audioRepo.ListTracks(ctx, domain.KindGenericAudio)
	if err != nil {
		t.Fatalf("list generic tracks: %v", err)
	}
	if len(genericTracks) != 0 {
		t.Errorf("expected 0 generic tracks, got %d", len(genericTracks))
	}

	byAlbum, err := audioRepo.ListTracksByAlbum(ctx, album.ID)
	if err != nil {
		t.Fatalf("list tracks by album: %v", err)
	}
	if len(byAlbum) != 1 {
		t.Errorf("expected 1 track in album, got %d", len(byAlbum))
	}

	byArtist, err := audioRepo.ListTracksByArtist(ctx, personID)
	if err != nil {
		t.Fatalf("list tracks by artist: %v", err)
	}
	if len(byArtist) != 1 {
		t.Errorf("expected 1 track for artist, got %d", len(byArtist))
	}

	track.Title = "Time (2023 Remaster)"
	if err := audioRepo.UpdateTrack(ctx, track); err != nil {
		t.Fatalf("update track: %v", err)
	}

	if err := audioRepo.DeleteTrack(ctx, "track-1"); err != nil {
		t.Fatalf("delete track: %v", err)
	}
}

func TestEntryAudioRepository_SQLite_CRUD(t *testing.T) {
	db := setupAudioTestDB(t)
	ctx := context.Background()

	docRepo := sqlite.NewDocumentRepository(db)
	entryAudioRepo := sqlite.NewEntryAudioRepository(db)

	doc := &domain.Document{
		ID:               "doc-audio-clip-1",
		Title:            "Clip Demo",
		OriginalFilename: "demo.wav",
		FileType:         domain.FileTypeAudio,
		MimeType:         "audio/wav",
		FilePath:         "/uploads/audio/demo.wav",
		FileSize:         2048,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	if err := docRepo.Create(ctx, doc); err != nil {
		t.Fatalf("create document: %v", err)
	}

	// Insérer une entrée de connaissance
	res, err := db.ExecContext(ctx, "INSERT INTO knowledge_entries (title, summary, content_markdown) VALUES ('Guitare', 'Guide guitare', 'Contenu...');")
	if err != nil {
		t.Fatalf("create knowledge entry: %v", err)
	}
	entryID, _ := res.LastInsertId()

	att := &domain.EntryAudioAttachment{
		ID:           "att-1",
		EntryID:      entryID,
		DocumentID:   doc.ID,
		Label:        "Démo son clair",
		DisplayOrder: 1,
	}

	if err := entryAudioRepo.CreateAttachment(ctx, att); err != nil {
		t.Fatalf("create attachment: %v", err)
	}

	list, err := entryAudioRepo.ListAttachmentsByEntry(ctx, entryID)
	if err != nil {
		t.Fatalf("list attachments: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 attachment, got %d", len(list))
	}
	if list[0].Label != "Démo son clair" || list[0].Document == nil {
		t.Errorf("unexpected attachment data: %+v", list[0])
	}

	if err := entryAudioRepo.DeleteAttachment(ctx, "att-1"); err != nil {
		t.Fatalf("delete attachment: %v", err)
	}
}
