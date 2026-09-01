package tui_test

import (
	"context"
	"strings"
	"testing"
	"time"

	synctui "adytum/internal/core/sync/adapters/in/tui"
	syncsqlite "adytum/internal/core/sync/adapters/out/sqlite"
	syncapp "adytum/internal/core/sync/application"
	"adytum/internal/core/sync/domain"
	"adytum/internal/shared/sqlite"
	tea "github.com/charmbracelet/bubbletea"
)

func TestSyncTUIModel(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure schemas: %v", err)
	}

	repo := syncsqlite.NewSyncRepository(db)

	log1 := domain.NewSyncLog(domain.SyncTypeManual, domain.SyncDirectionFull)
	log1.MarkSuccess(12, 4, 150*time.Millisecond)
	_ = repo.Create(ctx, log1)

	cfg := syncapp.SyncConfig{
		HubURL: "https://sync.example.com",
		APIKey: "secret",
		Mode:   "client",
	}

	svc := syncapp.NewSyncService(repo, repo, repo, nil, cfg)
	model := synctui.NewModel(svc)
	model.SetSize(120, 35)

	if model.IsTyping() {
		t.Error("expected IsTyping to be false")
	}

	view := model.View()
	if !strings.Contains(view, "https://sync.example.com") {
		t.Errorf("expected view to contain Hub URL, got:\n%s", view)
	}
	if !strings.Contains(view, "SUCCESS") {
		t.Errorf("expected view to contain 'SUCCESS', got:\n%s", view)
	}

	// Test navigation j / k
	newModel, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	if newModel == nil {
		t.Error("expected valid updated model")
	}
}
