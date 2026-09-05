package tui_test

import (
	"context"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	practicaltui "adytum/internal/core/practical/adapters/in/tui"
	practicalsqlite "adytum/internal/core/practical/adapters/out/sqlite"
	practicalapp "adytum/internal/core/practical/application"
	"adytum/internal/shared/sqlite"
)

func setupTestShoppingService(t *testing.T) *practicalapp.ShoppingService {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}

	if err := practicalsqlite.EnsureShoppingSchema(ctx, db); err != nil {
		t.Fatalf("failed to ensure shopping schema: %v", err)
	}

	repo := practicalsqlite.NewShoppingRepository(db)
	return practicalapp.NewShoppingService(repo)
}

func TestShoppingTUIModel_Basics(t *testing.T) {
	service := setupTestShoppingService(t)
	m := practicaltui.NewModel(service)
	m.SetSize(120, 30)

	// 1. Initial view should be empty
	view := m.View()
	if view == "" {
		t.Error("expected non-empty view")
	}
	if m.IsTyping() {
		t.Error("expected IsTyping to be false initially")
	}

	// 2. Press 'a' to enter adding mode
	newM, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m = newM.(*practicaltui.Model)
	if !m.IsTyping() {
		t.Error("expected IsTyping to be true after pressing 'a'")
	}

	// 3. Press 'esc' to cancel adding mode
	newM, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = newM.(*practicaltui.Model)
	if m.IsTyping() {
		t.Error("expected IsTyping to be false after pressing 'esc'")
	}

	// 4. Add an item through service and reload
	ctx := context.Background()
	_, err := service.AddItem(ctx, "Pommes", "Fruits", 2, "Bio")
	if err != nil {
		t.Fatalf("add item failed: %v", err)
	}
	m.Reload()

	viewWithItem := m.View()
	if viewWithItem == "" {
		t.Error("expected non-empty view with item")
	}

	// 5. Toggle item with space
	newM, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace})
	m = newM.(*practicaltui.Model)

	// 6. Test history toggle with 'h'
	newM, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = newM.(*practicaltui.Model)
	histView := m.View()
	if histView == "" {
		t.Error("expected non-empty history view")
	}

	// 7. Toggle back with 'h'
	newM, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	m = newM.(*practicaltui.Model)

	// 8. Shortcuts check
	shortcuts := m.Shortcuts()
	if len(shortcuts) == 0 {
		t.Error("expected non-empty shortcuts")
	}
}

func TestShoppingTUIModel_TerminalSizes(t *testing.T) {
	service := setupTestShoppingService(t)
	m := practicaltui.NewModel(service)

	sizes := []struct{ w, h int }{
		{80, 24},
		{100, 30},
		{60, 20},
		{0, 0},
	}

	for _, s := range sizes {
		contentWidth := s.w
		contentHeight := max(10, s.h-5)
		m.SetSize(contentWidth, contentHeight)
		v := m.View()
		t.Logf("Size %dx%d rendered lipgloss.Width: %d, lipgloss.Height: %d", s.w, s.h, lipgloss.Width(v), lipgloss.Height(v))
		if s.w > 0 {
			contentAreaHeight := max(5, s.h-4)
			styled := lipgloss.NewStyle().
				Height(contentAreaHeight).
				Width(s.w).
				Padding(1, 1, 0, 1).
				Render(v)
			t.Logf("Size %dx%d styledContent lipgloss.Width: %d, lipgloss.Height: %d (contentAreaHeight: %d)", s.w, s.h, lipgloss.Width(styled), lipgloss.Height(styled), contentAreaHeight)
			if lipgloss.Height(styled) > s.h {
				t.Errorf("styled content height %d exceeds terminal height %d", lipgloss.Height(styled), s.h)
			}
		}
	}
}
