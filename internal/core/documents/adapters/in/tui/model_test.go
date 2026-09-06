package tui_test

import (
	"context"
	"testing"
	"time"

	documentstui "adytum/internal/core/documents/adapters/in/tui"
	documentsaudio "adytum/internal/core/documents/adapters/out/audio"
	documentsqlite "adytum/internal/core/documents/adapters/out/sqlite"
	documentsapp "adytum/internal/core/documents/application"
	documentsdomain "adytum/internal/core/documents/domain"
	identitysqlite "adytum/internal/shared/identity/adapters/out/sqlite"
	sharedsqlite "adytum/internal/shared/sqlite"

	tea "github.com/charmbracelet/bubbletea"
)

func TestDocumentsTUIModel(t *testing.T) {
	ctx := context.Background()
	db, err := sharedsqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	if err := sharedsqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure schemas: %v", err)
	}

	repo := documentsqlite.NewDocumentRepository(db)
	audioRepo := documentsqlite.NewAudioRepository(db)
	albumRepo := documentsqlite.NewAlbumRepository(db)
	personRepo := identitysqlite.NewPersonRepository(db)
	entryAudioRepo := documentsqlite.NewEntryAudioRepository(db)
	resizer := documentsdomain.NewDefaultImageResizer()
	tagExtractor := documentsaudio.NewTagExtractor()
	service := documentsapp.NewDocumentService(repo, resizer, t.TempDir())
	audioService := documentsapp.NewAudioService(repo, audioRepo, albumRepo, personRepo, entryAudioRepo, resizer, tagExtractor, t.TempDir())

	// Add dummy documents
	docPDF := &documentsdomain.Document{
		ID:               "doc-pdf-1",
		Title:            "Manuel Technique",
		OriginalFilename: "manuel.pdf",
		FileType:         documentsdomain.FileTypePDF,
		MimeType:         "application/pdf",
		FilePath:         "/uploads/manuel.pdf",
		FileSize:         4096,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	if err := repo.Create(ctx, docPDF); err != nil {
		t.Fatalf("create doc: %v", err)
	}

	docAudio := &documentsdomain.Document{
		ID:               "doc-audio-1",
		Title:            "Morceau Audio",
		OriginalFilename: "track.mp3",
		FileType:         documentsdomain.FileTypeAudio,
		MimeType:         "audio/mpeg",
		FilePath:         "/uploads/track.mp3",
		FileSize:         10240,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	if err := repo.Create(ctx, docAudio); err != nil {
		t.Fatalf("create doc audio: %v", err)
	}

	track := &documentsdomain.AudioTrack{
		ID:              "track-1",
		DocumentID:      "doc-audio-1",
		Title:           "Symphonie n°5",
		Artist:          "Beethoven",
		Album:           "Classiques",
		DurationSeconds: 420,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	if err := audioRepo.CreateTrack(ctx, track); err != nil {
		t.Fatalf("create track: %v", err)
	}

	model := documentstui.NewModel(service, audioService)

	// Test Bubbletea contract
	model.SetSize(80, 24)
	if len(model.Shortcuts()) == 0 {
		t.Error("expected shortcuts to be defined")
	}
	if model.IsTyping() {
		t.Error("expected IsTyping to be false")
	}
	_ = model.StatusMsg()

	view := model.View()
	if view == "" {
		t.Error("expected non-empty view")
	}

	// Test key navigation
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	_ = updated.View()

	// Switch tab to Galeries
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyTab})
	_ = updated.View()

	// Add a gallery to test gallery view
	gal, err := service.CreateGallery(ctx, "Galerie TUI", "Description TUI", 0)
	if err != nil {
		t.Fatalf("create gallery: %v", err)
	}
	model.Reload()
	_ = model.View()

	// Enter gallery
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	_ = updated.View()

	// Esc to go back to galleries list
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEscape})
	_ = updated.View()
	_ = gal

	// Switch to Audio subTab
	model.SetSubTab(2)
	if model.SubTab() != 2 {
		t.Errorf("expected subTab 2, got %d", model.SubTab())
	}
	audioView := model.View()
	if audioView == "" {
		t.Error("expected non-empty audio view")
	}

	// Navigate in audio
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	_ = updated.View()
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	_ = updated.View()

	// Test delete track in audio tab
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	_ = updated.View()

	// Reload
	model.Reload()
}
