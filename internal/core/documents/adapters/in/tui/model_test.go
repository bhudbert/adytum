package tui_test

import (
	"context"
	"testing"
	"time"

	documentstui "adytum/internal/core/documents/adapters/in/tui"
	documentsqlite "adytum/internal/core/documents/adapters/out/sqlite"
	documentsapp "adytum/internal/core/documents/application"
	documentsdomain "adytum/internal/core/documents/domain"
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
	resizer := documentsdomain.NewDefaultImageResizer()
	service := documentsapp.NewDocumentService(repo, resizer, t.TempDir())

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

	model := documentstui.NewModel(service)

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

	// Reload
	model.Reload()
}
