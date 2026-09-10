package sqlite_test

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"

	"adytum/internal/shared/identity/adapters/out/sqlite"
	"adytum/internal/shared/identity/domain"
)

func setupTestDB(t *testing.T) (*sql.DB, *sqlite.OrganizationRepository) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite db: %v", err)
	}

	ctx := context.Background()
	if err := sqlite.EnsureOrganizationSchema(ctx, db); err != nil {
		t.Fatalf("failed to ensure schema: %v", err)
	}

	return db, sqlite.NewOrganizationRepository(db)
}

func TestSQLiteOrganizationRepository(t *testing.T) {
	db, repo := setupTestDB(t)
	defer db.Close()
	ctx := context.Background()

	// 1. Create root organization
	root, err := repo.Create(ctx, domain.Organization{
		ID:          "org-root",
		Name:        "Global Corp",
		Type:        domain.OrgTypeCompany,
		Description: "Headquarters",
	})
	if err != nil {
		t.Fatalf("failed to create root org: %v", err)
	}
	if root.ID != "org-root" {
		t.Errorf("expected ID org-root, got %s", root.ID)
	}

	// 2. Create child organization
	parentID := "org-root"
	child, err := repo.Create(ctx, domain.Organization{
		ID:          "org-child",
		Name:        "France Subsidiary",
		Type:        domain.OrgTypeSubsidiary,
		ParentID:    &parentID,
		Description: "Paris Office",
	})
	if err != nil {
		t.Fatalf("failed to create child org: %v", err)
	}
	if child.ParentID == nil || *child.ParentID != "org-root" {
		t.Errorf("expected parent org-root, got %v", child.ParentID)
	}

	// 3. List (should return both, with child having ParentName "Global Corp")
	list, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("failed to list orgs: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 orgs, got %d", len(list))
	}

	var foundChild *domain.Organization
	for _, o := range list {
		if o.ID == "org-child" {
			foundChild = &o
			break
		}
	}
	if foundChild == nil {
		t.Fatal("child org not found in list")
	}
	if foundChild.ParentName != "Global Corp" {
		t.Errorf("expected ParentName Global Corp, got %s", foundChild.ParentName)
	}

	// 4. ListParentsEligible
	eligibleForChild, err := repo.ListParentsEligible(ctx, "org-child")
	if err != nil {
		t.Fatalf("failed to list eligible parents: %v", err)
	}
	if len(eligibleForChild) != 1 || eligibleForChild[0].ID != "org-root" {
		t.Errorf("expected only root org eligible for child, got %v", eligibleForChild)
	}

	// 5. FindByID
	found, err := repo.FindByID(ctx, "org-child")
	if err != nil {
		t.Fatalf("failed to find child by ID: %v", err)
	}
	if found.Name != "France Subsidiary" {
		t.Errorf("expected France Subsidiary, got %s", found.Name)
	}
	if found.ParentName != "Global Corp" {
		t.Errorf("expected ParentName Global Corp, got %s", found.ParentName)
	}

	// 6. Update
	found.Name = "France & Benelux Subsidiary"
	found.Type = domain.OrgTypeSubsidiary
	updated, err := repo.Update(ctx, found)
	if err != nil {
		t.Fatalf("failed to update org: %v", err)
	}
	if updated.Name != "France & Benelux Subsidiary" {
		t.Errorf("expected updated name, got %s", updated.Name)
	}

	// 7. Delete (Soft delete)
	if err := repo.Delete(ctx, "org-child"); err != nil {
		t.Fatalf("failed to delete child org: %v", err)
	}

	// 8. FindByID after delete should return ErrOrganizationNotFound
	_, err = repo.FindByID(ctx, "org-child")
	if err != domain.ErrOrganizationNotFound {
		t.Fatalf("expected ErrOrganizationNotFound, got %v", err)
	}

	// 9. List after delete should only have root
	remaining, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("failed to list remaining: %v", err)
	}
	if len(remaining) != 1 || remaining[0].ID != "org-root" {
		t.Errorf("expected only root org remaining, got %v", remaining)
	}
}
