package sqlite_test

import (
	"context"
	"database/sql"
	"testing"

	contactssqlite "adytum/internal/shared/contacts/adapters/out/sqlite"
	"adytum/internal/shared/contacts/domain"
	_ "modernc.org/sqlite"
)

func TestOrganizationRepository_SQLite(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite in-memory: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	if err := contactssqlite.EnsureOrganizationSchema(ctx, db); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}

	repo := contactssqlite.NewOrganizationRepository(db)

	t.Run("Create and List", func(t *testing.T) {
		org := domain.Organization{
			Name: "Wayne Enterprises",
			Kind: domain.OrganizationKindCompany,
			City: "Gotham",
		}
		created, err := repo.Create(ctx, org)
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}
		if created.ID != 1 || created.Name != "Wayne Enterprises" {
			t.Fatalf("unexpected created org: %#v", created)
		}

		list, err := repo.List(ctx)
		if err != nil {
			t.Fatalf("list failed: %v", err)
		}
		if len(list) != 1 {
			t.Fatalf("expected 1 item, got %d", len(list))
		}
	})

	t.Run("FindByID and Update", func(t *testing.T) {
		found, err := repo.FindByID(ctx, 1)
		if err != nil {
			t.Fatalf("find failed: %v", err)
		}
		found.City = "Metropolis"
		updated, err := repo.Update(ctx, found)
		if err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if updated.City != "Metropolis" {
			t.Fatalf("expected Metropolis, got %s", updated.City)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		if err := repo.Delete(ctx, 1); err != nil {
			t.Fatalf("delete failed: %v", err)
		}
		_, err := repo.FindByID(ctx, 1)
		if err == nil {
			t.Fatal("expected error finding deleted org")
		}
	})
}
