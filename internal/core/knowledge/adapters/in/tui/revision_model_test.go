package tui_test

import (
	"context"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	knowledgetui "adytum/internal/core/knowledge/adapters/in/tui"
	knowledgesqlite "adytum/internal/core/knowledge/adapters/out/sqlite"
	knowledgeapp "adytum/internal/core/knowledge/application"
	knowledgedomain "adytum/internal/core/knowledge/domain"
	"adytum/internal/shared/sqlite"
)

func setupTestRevisionService(t *testing.T) *knowledgeapp.RevisionService {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}

	if err := knowledgesqlite.EnsureKnowledgeSchema(ctx, db); err != nil {
		t.Fatalf("failed to ensure knowledge schema: %v", err)
	}

	subjRepo := knowledgesqlite.NewRevisionSubjectRepository(db)
	cardRepo := knowledgesqlite.NewRevisionCardRepository(db)
	return knowledgeapp.NewRevisionService(subjRepo, cardRepo)
}

func TestRevisionTUIModel_Basics(t *testing.T) {
	service := setupTestRevisionService(t)
	m := knowledgetui.NewRevisionModel(service)
	m.SetSize(120, 30)

	// 1. Initial view should be non-empty
	view := m.View()
	if view == "" {
		t.Error("expected non-empty initial view")
	}
	if m.IsTyping() {
		t.Error("expected IsTyping to be false initially")
	}

	// 2. Press 'a' to enter subject creation mode
	newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = newM.(*knowledgetui.RevisionModel)
	if !m.IsTyping() {
		t.Error("expected IsTyping to be true after pressing 'a'")
	}

	// 3. Press 'esc' to cancel
	newM, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = newM.(*knowledgetui.RevisionModel)
	if m.IsTyping() {
		t.Error("expected IsTyping to be false after pressing 'esc'")
	}

	// 4. Create subject through service and reload
	ctx := context.Background()
	subj, err := service.CreateSubject(ctx, knowledgedomain.RevisionSubject{
		Title: "Informatique",
		Color: "#10b981",
	})
	if err != nil {
		t.Fatalf("create subject failed: %v", err)
	}

	card, err := service.CreateCard(ctx, knowledgedomain.RevisionCard{
		SubjectID:    subj.ID,
		Title:        "Qu'est-ce qu'une goroutine ?",
		Format:       knowledgedomain.CardFormatTwoSteps,
		Step1Content: "Un thread léger géré par le runtime Go",
	})
	if err != nil {
		t.Fatalf("create card failed: %v", err)
	}

	m.Reload()
	v := m.View()
	if v == "" {
		t.Error("expected non-empty view with subject")
	}

	// 5. Enter subject to view cards
	newM, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = newM.(*knowledgetui.RevisionModel)
	cardsView := m.View()
	if cardsView == "" {
		t.Error("expected non-empty cards view")
	}

	// 6. Launch study mode with 'r'
	newM, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m = newM.(*knowledgetui.RevisionModel)
	studyView := m.View()
	if studyView == "" {
		t.Error("expected non-empty study view")
	}

	// 7. Space to reveal
	newM, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace})
	m = newM.(*knowledgetui.RevisionModel)

	// 8. Esc to exit study
	newM, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = newM.(*knowledgetui.RevisionModel)

	// 9. Shortcuts check
	if len(m.Shortcuts()) == 0 {
		t.Error("expected non-empty shortcuts")
	}

	_ = card
}
