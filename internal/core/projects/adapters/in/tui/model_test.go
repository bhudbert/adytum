package tui_test

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	projectstui "adytum/internal/core/projects/adapters/in/tui"
	projectssqlite "adytum/internal/core/projects/adapters/out/sqlite"
	projectsapp "adytum/internal/core/projects/application"
	"adytum/internal/shared/sqlite"
)

func TestProjectsCLIModel(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure schemas: %v", err)
	}

	taskRepo := projectssqlite.NewTaskRepository(db)
	projectRepo := projectssqlite.NewProjectRepository(db)
	taskService := projectsapp.NewTaskService(taskRepo)
	projectService := projectsapp.NewProjectService(projectRepo)

	// Create test task
	_, err = taskService.Create(ctx, "Tâche test A")
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	model := projectstui.NewModel(taskService, projectService)
	model.SetSize(120, 35)

	view := model.View()
	if !strings.Contains(view, "KANBAN") {
		t.Errorf("expected view to contain KANBAN, got: %s", view)
	}
	if !strings.Contains(view, "Tâche test A") {
		t.Errorf("expected view to contain 'Tâche test A', got: %s", view)
	}

	// Move task to next column with Space
	_, _ = model.Update(tea.KeyMsg{Type: tea.KeySpace})
	viewAfterMove := model.View()
	if !strings.Contains(viewAfterMove, "EN COURS (1)") {
		t.Errorf("expected task to be moved to EN COURS column, got: %s", viewAfterMove)
	}
}
