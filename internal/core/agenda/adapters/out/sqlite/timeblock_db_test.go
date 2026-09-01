package sqlite_test

import (
	"context"
	"testing"
	"time"

	agendasqlite "adytum/internal/core/agenda/adapters/out/sqlite"
	"adytum/internal/core/agenda/domain"
	"adytum/internal/shared/sqlite"
)

func TestTimeBlockRepository_SQLite(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	// Ensure referenced tables
	_, err = db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS projects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			description TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS persons (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			first_name TEXT NOT NULL,
			last_name TEXT NOT NULL,
			nickname TEXT NOT NULL,
			birth_date TEXT NOT NULL,
			email TEXT NOT NULL UNIQUE,
			tel TEXT NOT NULL,
			adress_first_line TEXT NOT NULL,
			adress_second_line TEXT NOT NULL,
			zip_code TEXT NOT NULL,
			city TEXT NOT NULL,
			country TEXT NOT NULL,
			password TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		t.Fatalf("ensure referenced tables: %v", err)
	}

	if err := agendasqlite.EnsureTimeBlockSchema(ctx, db); err != nil {
		t.Fatalf("ensure timeblock schema: %v", err)
	}

	repo := agendasqlite.NewTimeBlockRepository(db)

	now := time.Now().Truncate(time.Second)
	tb := &domain.TimeBlock{
		Title:       "Réunion Conception",
		Description: "Discussion architecture",
		StartTime:   now,
		EndTime:     now.Add(2 * time.Hour),
		IsAllDay:    true,
		IsCompleted: true,
		ProjectID:   0,
		PersonIDs:   []int64{},
	}

	if err := repo.Create(ctx, tb); err != nil {
		t.Fatalf("create timeblock: %v", err)
	}
	if tb.ID <= 0 {
		t.Fatalf("expected timeblock ID > 0, got %d", tb.ID)
	}

	found, err := repo.GetByID(ctx, tb.ID)
	if err != nil {
		t.Fatalf("get timeblock by id: %v", err)
	}
	if found.Title != "Réunion Conception" {
		t.Fatalf("expected title 'Réunion Conception', got %q", found.Title)
	}
	if !found.IsAllDay {
		t.Fatalf("expected IsAllDay=true, got false")
	}
	if !found.IsCompleted {
		t.Fatalf("expected IsCompleted=true, got false")
	}

	list, err := repo.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("expected 1 timeblock, got %d, err: %v", len(list), err)
	}
	if !list[0].IsAllDay || !list[0].IsCompleted {
		t.Fatalf("expected list item to have IsAllDay=true and IsCompleted=true")
	}
}
