package tui_test

import (
	"context"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"adytum/internal/core/knowledge/adapters/in/tui"
	"adytum/internal/core/knowledge/adapters/out/sqlite"
	"adytum/internal/core/knowledge/application"
	classificationsqlite "adytum/internal/shared/classification/adapters/out/sqlite"
	sharedsqlite "adytum/internal/shared/sqlite"
)

func TestKnowledgeTUI_Model(t *testing.T) {
	ctx := context.Background()
	db, err := sharedsqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	if err := classificationsqlite.EnsureMetadataTypeSchema(ctx, db); err != nil {
		t.Fatalf("ensure type schema: %v", err)
	}
	if err := classificationsqlite.EnsureMetadataCategorySchema(ctx, db); err != nil {
		t.Fatalf("ensure category schema: %v", err)
	}
	if err := classificationsqlite.EnsureMetadataTagSchema(ctx, db); err != nil {
		t.Fatalf("ensure tag schema: %v", err)
	}
	if err := sqlite.EnsureKnowledgeSchema(ctx, db); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}

	entryRepo := sqlite.NewKnowledgeEntryRepository(db)
	hierRepo := sqlite.NewKnowledgeHierarchyRepository(db)
	svc := application.NewKnowledgeService(entryRepo, hierRepo)

	// Create a sample book
	book, err := svc.CreateBook(ctx, "Manuel TUI", "Livre test pour TUI", 0)
	if err != nil {
		t.Fatalf("create book: %v", err)
	}
	_, err = svc.CreateChapter(ctx, book.ID, "Introduction")
	if err != nil {
		t.Fatalf("create chapter: %v", err)
	}

	model := tui.NewModel(svc, nil)
	model.SetSize(100, 40)

	// Verify contract
	if model.IsTyping() {
		t.Errorf("expected IsTyping to be false in list mode")
	}
	if len(model.Shortcuts()) == 0 {
		t.Errorf("expected shortcuts")
	}

	view := model.View()
	if view == "" {
		t.Errorf("expected non-empty view")
	}

	// Press Enter to open TOC
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m := updated.(*tui.Model)
	tocView := m.View()
	if tocView == "" {
		t.Errorf("expected non-empty TOC view")
	}

	// Press Esc to return to books list
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(*tui.Model)

	// Press 'n' to enter creation mode
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	m = updated.(*tui.Model)
	if !m.IsTyping() {
		t.Errorf("expected IsTyping to be true in creation mode")
	}

	// Cancel creation
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(*tui.Model)
	if m.IsTyping() {
		t.Errorf("expected IsTyping to be false after cancel")
	}

	// Test reload
	m.Reload()
}
