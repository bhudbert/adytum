package application_test

import (
	"bytes"
	"context"
	"database/sql"
	"io"
	"os"
	"path/filepath"
	"testing"

	"adytum/internal/core/documents/adapters/out/sqlite"
	"adytum/internal/core/documents/application"
	"adytum/internal/core/documents/domain"
	identitysqlite "adytum/internal/shared/identity/adapters/out/sqlite"
	sharedsqlite "adytum/internal/shared/sqlite"
)

type mockTagExtractor struct {
	meta *domain.ExtractedAudioMetadata
}

func (m *mockTagExtractor) Extract(r io.ReadSeeker) (*domain.ExtractedAudioMetadata, error) {
	return m.meta, nil
}

func setupAudioServiceTest(t *testing.T) (*application.AudioService, *sql.DB, string) {
	tmpDir, err := os.MkdirTemp("", "audio_service_test_*")
	if err != nil {
		t.Fatalf("create temp dir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(tmpDir) })

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()
	if err := sharedsqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure schemas: %v", err)
	}

	docRepo := sqlite.NewDocumentRepository(db)
	audioRepo := sqlite.NewAudioRepository(db)
	albumRepo := sqlite.NewAlbumRepository(db)
	personRepo := identitysqlite.NewPersonRepository(db)
	entryAudioRepo := sqlite.NewEntryAudioRepository(db)
	resizer := domain.NewDefaultImageResizer()

	extractor := &mockTagExtractor{
		meta: &domain.ExtractedAudioMetadata{
			Title:           "Time",
			Artist:          "Pink Floyd",
			Album:           "The Dark Side of the Moon",
			TrackNumber:     4,
			DurationSeconds: 425,
			Genre:           "Progressive Rock",
			Year:            1973,
		},
	}

	service := application.NewAudioService(
		docRepo,
		audioRepo,
		albumRepo,
		personRepo,
		entryAudioRepo,
		resizer,
		extractor,
		tmpDir,
	)

	return service, db, tmpDir
}

func TestAudioService_UploadAndStream(t *testing.T) {
	service, db, tmpDir := setupAudioServiceTest(t)
	ctx := context.Background()

	// Insert artist person
	_, err := db.ExecContext(ctx, `
		INSERT INTO persons (first_name, last_name, nickname, birth_date, email, tel, adress_first_line, adress_second_line, zip_code, city, country, password)
		VALUES ('David', 'Gilmour', 'Pink Floyd', '1946-03-06', 'david@example.com', '123', 'Street', '', '75000', 'London', 'UK', 'pass');
	`)
	if err != nil {
		t.Fatalf("insert person: %v", err)
	}

	audioContent := []byte("ID3 fake mp3 content data for testing")
	buf := bytes.NewReader(audioContent)

	track, err := service.UploadAudio(ctx, "time.mp3", "audio/mpeg", buf, application.UploadAudioOptions{
		Kind: domain.KindMusic,
	})
	if err != nil {
		t.Fatalf("upload audio: %v", err)
	}

	if track.Title != "Time" || track.Artist != "Pink Floyd" {
		t.Errorf("expected title 'Time' and artist 'Pink Floyd', got %s by %s", track.Title, track.Artist)
	}
	if track.Kind != domain.KindMusic {
		t.Errorf("expected KindMusic, got %s", track.Kind)
	}
	if track.ArtistPersonID == 0 {
		t.Errorf("expected auto-detected ArtistPersonID > 0, got %d", track.ArtistPersonID)
	}
	if track.AlbumID == "" {
		t.Errorf("expected auto-created AlbumID to not be empty")
	}

	retrieved, err := service.GetTrack(ctx, track.ID)
	if err != nil {
		t.Fatalf("get track: %v", err)
	}
	if retrieved.Document == nil || retrieved.Document.FileSize != int64(len(audioContent)) {
		t.Errorf("unexpected document data: %+v", retrieved.Document)
	}

	// Test GetAudioStream
	filePath, mimeType, filename, _, err := service.GetAudioStream(ctx, track.ID)
	if err != nil {
		t.Fatalf("get audio stream: %v", err)
	}
	if mimeType != "audio/mpeg" || filename != "time.mp3" {
		t.Errorf("unexpected stream info: %s, %s", mimeType, filename)
	}
	if _, statErr := os.Stat(filePath); statErr != nil {
		t.Errorf("audio file does not exist at %s", filePath)
	}

	// Test ListAlbums
	albums, err := service.ListAlbums(ctx)
	if err != nil {
		t.Fatalf("list albums: %v", err)
	}
	if len(albums) != 1 {
		t.Fatalf("expected 1 album, got %d", len(albums))
	}

	// Test Hierarchy
	hierarchy, err := service.GetMusicLibraryHierarchy(ctx)
	if err != nil {
		t.Fatalf("get hierarchy: %v", err)
	}
	if len(hierarchy) != 1 {
		t.Fatalf("expected 1 artist group, got %d", len(hierarchy))
	}
	if len(hierarchy[0].Albums) != 1 || len(hierarchy[0].Albums[0].Tracks) != 1 {
		t.Fatalf("unexpected hierarchy: %+v", hierarchy)
	}

	// Test UpdateTrack
	updated, err := service.UpdateTrack(ctx, track.ID, "Time (Remastered)", "Pink Floyd", "Dark Side", track.AlbumID, track.ArtistPersonID, 4, 430, 2011, "Rock", domain.KindMusic)
	if err != nil {
		t.Fatalf("update track: %v", err)
	}
	if updated.Title != "Time (Remastered)" || updated.Album != "Dark Side" {
		t.Errorf("unexpected updated track: %+v", updated)
	}

	// Test Generic Audio Upload
	genericBuf := bytes.NewReader([]byte("fake sample wav"))
	sampleTrack, err := service.UploadAudio(ctx, "laser.wav", "audio/wav", genericBuf, application.UploadAudioOptions{
		Kind: domain.KindGenericAudio,
	})
	if err != nil {
		t.Fatalf("upload generic audio: %v", err)
	}
	if sampleTrack.Kind != domain.KindGenericAudio {
		t.Errorf("expected KindGenericAudio, got %s", sampleTrack.Kind)
	}

	// Test AttachAudioToEntry
	att, err := service.AttachAudioToEntry(ctx, 100, track.DocumentID, "Extrait Guitare Solo", 1)
	if err != nil {
		t.Fatalf("attach audio to entry: %v", err)
	}
	if att.Label != "Extrait Guitare Solo" {
		t.Errorf("unexpected attachment: %+v", att)
	}

	// Test RemoveAttachment
	if err := service.RemoveEntryAttachment(ctx, att.ID); err != nil {
		t.Fatalf("remove attachment: %v", err)
	}

	// Test DeleteTrack
	if err := service.DeleteTrack(ctx, track.ID); err != nil {
		t.Fatalf("delete track: %v", err)
	}

	// Fichier audio physique doit être supprimé
	if _, statErr := os.Stat(filepath.Join(tmpDir, "audio")); statErr != nil {
		t.Errorf("audio directory should still exist")
	}
}
