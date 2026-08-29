package sqlite_test

import (
	"context"
	"testing"

	projectssqlite "adytum/internal/core/projects/adapters/out/sqlite"
	projectsdomain "adytum/internal/core/projects/domain"
	"adytum/internal/shared/sqlite"
)

func TestProjectsRepositories_SQLite(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	_, err = db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS metadata_types (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			description TEXT,
			applicable_entity_types TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS metadata_categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			description TEXT,
			applicable_entity_types TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		t.Fatalf("ensure metadata tables: %v", err)
	}

	if err := projectssqlite.EnsureProjectSchema(ctx, db); err != nil {
		t.Fatalf("ensure project schema: %v", err)
	}
	if err := projectssqlite.EnsureTaskSchema(ctx, db); err != nil {
		t.Fatalf("ensure task schema: %v", err)
	}

	projectRepo := projectssqlite.NewProjectRepository(db)
	taskRepo := projectssqlite.NewTaskRepository(db)

	// Create Project
	proj, err := projectRepo.Create(ctx, projectsdomain.Project{
		Name:        "Projet Synthétiseur",
		Description: "Conception d'un synthétiseur modulaire",
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	if proj.ID <= 0 {
		t.Fatalf("expected project ID > 0, got %d", proj.ID)
	}

	// Create Task
	task, err := taskRepo.Create(ctx, "Concevoir le filtre VCF", proj.ID)
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	if task.ID <= 0 {
		t.Fatalf("expected task ID > 0, got %d", task.ID)
	}
	if task.ProjectID != proj.ID {
		t.Fatalf("expected project ID %d, got %d", proj.ID, task.ProjectID)
	}

	// List tasks by project
	tasks, err := taskRepo.ListByProject(ctx, proj.ID)
	if err != nil || len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d, err: %v", len(tasks), err)
	}
}
