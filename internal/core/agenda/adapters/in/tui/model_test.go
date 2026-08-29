package tui_test

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	agendatui "adytum/internal/core/agenda/adapters/in/tui"
	agendasqlite "adytum/internal/core/agenda/adapters/out/sqlite"
	agendaapp "adytum/internal/core/agenda/application"
	agendadomain "adytum/internal/core/agenda/domain"
	"adytum/internal/shared/sqlite"
)

func TestAgendaCLIModel(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure schemas: %v", err)
	}

	repo := agendasqlite.NewTimeBlockRepository(db)
	service := agendaapp.NewTimeBlockService(repo)

	now := time.Now()
	startTime := time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, now.Location())
	endTime := startTime.Add(1 * time.Hour)

	if err := service.Create(ctx, &agendadomain.TimeBlock{
		Title:       "Test Créneau 1",
		Description: "Notes de test",
		StartTime:   startTime,
		EndTime:     endTime,
	}); err != nil {
		t.Fatalf("create timeblock: %v", err)
	}

	model := agendatui.NewModel(service)
	model.SetSize(120, 35)

	view := model.View()
	if !strings.Contains(view, "PLANNING DU JOUR") {
		t.Errorf("expected view to contain PLANNING DU JOUR, got: %s", view)
	}
	if !strings.Contains(view, "Test Créneau 1") {
		t.Errorf("expected view to contain 'Test Créneau 1', got: %s", view)
	}

	// Pointer / valider avec v
	_, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	viewAfterValidate := model.View()
	if !strings.Contains(viewAfterValidate, "✓ Test Créneau 1") {
		t.Errorf("expected validated timeblock to contain checkmark, got: %s", viewAfterValidate)
	}
}
