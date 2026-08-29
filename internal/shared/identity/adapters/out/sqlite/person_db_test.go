package sqlite_test

import (
	"context"
	"testing"
	"time"

	identitydomain "adytum/internal/shared/identity/domain"
	identitysqlite "adytum/internal/shared/identity/adapters/out/sqlite"
	"adytum/internal/shared/sqlite"
)

func TestPersonRepository_SQLite(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	if err := identitysqlite.EnsurePersonSchema(ctx, db); err != nil {
		t.Fatalf("failed to ensure person schema: %v", err)
	}

	repo := identitysqlite.NewPersonRepository(db)

	// Create
	person := identitydomain.Person{
		FirstName:       "John",
		LastName:        "Doe",
		NickName:        "JD",
		BirthDate:       time.Date(1990, 5, 12, 0, 0, 0, 0, time.UTC),
		Email:           "john.doe@example.com",
		Tel:             "0102030405",
		AdressFirstLine: "123 Rue de Test",
		ZipCode:         "75001",
		City:            "Paris",
		Country:         "France",
		Password:        "hashed_pass",
	}

	created, err := repo.Create(ctx, person)
	if err != nil {
		t.Fatalf("failed to create person: %v", err)
	}
	if created.ID <= 0 {
		t.Fatalf("expected ID > 0, got %d", created.ID)
	}
	if created.FirstName != "John" {
		t.Fatalf("expected FirstName 'John', got %q", created.FirstName)
	}

	// FindByID
	found, err := repo.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("failed to find person by id: %v", err)
	}
	if found.Email != "john.doe@example.com" {
		t.Fatalf("expected email 'john.doe@example.com', got %q", found.Email)
	}

	// List
	list, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("failed to list persons: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 person, got %d", len(list))
	}

	// Update
	found.FirstName = "Johnny"
	updated, err := repo.Update(ctx, found)
	if err != nil {
		t.Fatalf("failed to update person: %v", err)
	}
	if updated.FirstName != "Johnny" {
		t.Fatalf("expected FirstName 'Johnny', got %q", updated.FirstName)
	}

	// Delete
	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("failed to delete person: %v", err)
	}

	// Verify not found
	_, err = repo.FindByID(ctx, created.ID)
	if err == nil {
		t.Fatalf("expected error finding deleted person, got nil")
	}
}
