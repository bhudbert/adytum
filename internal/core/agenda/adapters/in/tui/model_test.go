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
	if !strings.Contains(viewAfterValidate, "[✓]") || !strings.Contains(viewAfterValidate, "Pointé / Réalisé") {
		t.Errorf("expected validated timeblock to contain checkmark [✓] and Pointé / Réalisé, got: %s", viewAfterValidate)
	}
}

func TestAgendaCreationAndDigits(t *testing.T) {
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

	model := agendatui.NewModel(service)
	model.SetSize(120, 35)

	if model.IsTyping() {
		t.Errorf("expected IsTyping to be false in normal mode")
	}

	// Appuyer sur 'a' pour passer en mode création
	mUpdated, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	model = mUpdated.(*agendatui.Model)

	if !model.IsTyping() {
		t.Errorf("expected IsTyping to be true in creation mode")
	}

	// Saisir un titre avec des chiffres "Session 1"
	for _, r := range "Session 1" {
		mUpdated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		model = mUpdated.(*agendatui.Model)
	}

	// Tabulation vers heure de début
	mUpdated, _ = model.Update(tea.KeyMsg{Type: tea.KeyTab})
	model = mUpdated.(*agendatui.Model)

	// Saisir "14:00"
	for _, r := range "14:00" {
		mUpdated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		model = mUpdated.(*agendatui.Model)
	}

	// Tabulation vers heure de fin
	mUpdated, _ = model.Update(tea.KeyMsg{Type: tea.KeyTab})
	model = mUpdated.(*agendatui.Model)

	// Saisir "21:30" (commençant par 2)
	for _, r := range "21:30" {
		mUpdated, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		model = mUpdated.(*agendatui.Model)
	}

	// Tabulation vers description
	mUpdated, _ = model.Update(tea.KeyMsg{Type: tea.KeyTab})
	model = mUpdated.(*agendatui.Model)

	// Valider le formulaire avec Entrée
	mUpdated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = mUpdated.(*agendatui.Model)

	if model.IsTyping() {
		t.Errorf("expected IsTyping to be false after creation")
	}

	view := model.View()
	if !strings.Contains(view, "Session 1") {
		t.Errorf("expected view to contain created 'Session 1', got: %s", view)
	}
	if !strings.Contains(view, "14:00") {
		t.Errorf("expected view to contain '14:00', got: %s", view)
	}
}

func TestAgendaDateFormatting(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	_ = sqlite.EnsureAllSchemas(ctx, db)
	repo := agendasqlite.NewTimeBlockRepository(db)
	service := agendaapp.NewTimeBlockService(repo)

	model := agendatui.NewModel(service)
	model.SetSize(120, 35)

	view := model.View()

	// Aujourd'hui (29 août 2026) doit afficher le bon mois en français
	now := time.Now()
	if now.Month() == time.August {
		if !strings.Contains(view, "Août") {
			t.Errorf("expected view to contain 'Août', got: %s", view)
		}
	}
	if strings.Contains(view, "Janvier") && now.Month() != time.January {
		t.Errorf("expected view NOT to contain 'Janvier' in August, got: %s", view)
	}
}

