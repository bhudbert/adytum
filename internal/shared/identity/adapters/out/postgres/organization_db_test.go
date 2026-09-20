package postgres_test

import (
	"context"
	"database/sql"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"adytum/internal/shared/identity/adapters/out/postgres"
	"adytum/internal/shared/identity/domain"
)

func TestPostgresOrganizationRepository(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := postgres.NewOrganizationRepository(db)
	ctx := context.Background()
	now := time.Now()
	parentID := "parent-123"

	t.Run("Create", func(t *testing.T) {
		mock.ExpectQuery(regexp.QuoteMeta(`
INSERT INTO organizations (id, name, type, parent_id, description, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING created_at, updated_at;
`)).WithArgs("org-1", "Acme Corp", "COMPANY", &parentID, "Description").
			WillReturnRows(sqlmock.NewRows([]string{"created_at", "updated_at"}).AddRow(now, now))

		created, err := repo.Create(ctx, domain.Organization{
			ID:          "org-1",
			Name:        "Acme Corp",
			Type:        domain.OrgTypeCompany,
			ParentID:    &parentID,
			Description: "Description",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if created.ID != "org-1" {
			t.Errorf("expected ID org-1, got %s", created.ID)
		}
	})

	t.Run("List", func(t *testing.T) {
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT o.id, o.name, o.type, o.parent_id, COALESCE(p.name, '') AS parent_name,
       COALESCE(o.description, ''), o.created_at, o.updated_at, o.deleted_at
FROM organizations o
LEFT JOIN organizations p ON o.parent_id = p.id
WHERE o.deleted_at IS NULL
ORDER BY o.name ASC, o.id ASC;
`)).WillReturnRows(sqlmock.NewRows([]string{
			"id", "name", "type", "parent_id", "parent_name", "description", "created_at", "updated_at", "deleted_at",
		}).AddRow("org-1", "Acme Corp", "COMPANY", nil, "", "Main", now, now, nil).
			AddRow("org-2", "DevSecOps", "TEAM", &parentID, "Acme Corp", "Sec", now, now, nil))

		list, err := repo.List(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(list) != 2 {
			t.Fatalf("expected 2 organizations, got %d", len(list))
		}
		if list[1].ParentName != "Acme Corp" {
			t.Errorf("expected ParentName Acme Corp, got %s", list[1].ParentName)
		}
	})

	t.Run("FindByID", func(t *testing.T) {
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT o.id, o.name, o.type, o.parent_id, COALESCE(p.name, '') AS parent_name,
       COALESCE(o.description, ''), o.created_at, o.updated_at, o.deleted_at
FROM organizations o
LEFT JOIN organizations p ON o.parent_id = p.id
WHERE o.id = $1 AND o.deleted_at IS NULL;
`)).WithArgs("org-1").
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "name", "type", "parent_id", "parent_name", "description", "created_at", "updated_at", "deleted_at",
			}).AddRow("org-1", "Acme Corp", "COMPANY", nil, "", "Main", now, now, nil))

		org, err := repo.FindByID(ctx, "org-1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if org.Name != "Acme Corp" {
			t.Errorf("expected Acme Corp, got %s", org.Name)
		}
	})

	t.Run("FindByID_NotFound", func(t *testing.T) {
		mock.ExpectQuery(regexp.QuoteMeta(`
SELECT o.id, o.name, o.type, o.parent_id, COALESCE(p.name, '') AS parent_name,
       COALESCE(o.description, ''), o.created_at, o.updated_at, o.deleted_at
FROM organizations o
LEFT JOIN organizations p ON o.parent_id = p.id
WHERE o.id = $1 AND o.deleted_at IS NULL;
`)).WithArgs("missing").
			WillReturnError(sql.ErrNoRows)

		_, err := repo.FindByID(ctx, "missing")
		if err != domain.ErrOrganizationNotFound {
			t.Fatalf("expected ErrOrganizationNotFound, got %v", err)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		mock.ExpectExec(regexp.QuoteMeta(`
UPDATE organizations
SET deleted_at = CURRENT_TIMESTAMP
WHERE id = $1 AND deleted_at IS NULL;
`)).WithArgs("org-1").
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := repo.Delete(ctx, "org-1"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("Delete_NotFound", func(t *testing.T) {
		mock.ExpectExec(regexp.QuoteMeta(`
UPDATE organizations
SET deleted_at = CURRENT_TIMESTAMP
WHERE id = $1 AND deleted_at IS NULL;
`)).WithArgs("missing").
			WillReturnResult(sqlmock.NewResult(0, 0))

		if err := repo.Delete(ctx, "missing"); err != domain.ErrOrganizationNotFound {
			t.Fatalf("expected ErrOrganizationNotFound, got %v", err)
		}
	})

	t.Run("GetBreadcrumb", func(t *testing.T) {
		mock.ExpectQuery(regexp.QuoteMeta(`
WITH RECURSIVE org_tree AS (
    SELECT id, name, type, parent_id, 0 AS depth
    FROM organizations
    WHERE id = $1 AND deleted_at IS NULL
    UNION ALL
    SELECT o.id, o.name, o.type, o.parent_id, ot.depth + 1
    FROM organizations o
    INNER JOIN org_tree ot ON o.id = ot.parent_id
    WHERE o.deleted_at IS NULL AND ot.depth < 50
)
SELECT id, name, type
FROM org_tree
ORDER BY depth DESC;
`)).WithArgs("org-team").
			WillReturnRows(sqlmock.NewRows([]string{"id", "name", "type"}).
				AddRow("org-root", "Acme Corp", "COMPANY").
				AddRow("org-sub", "EMEA Subsidiary", "SUBSIDIARY").
				AddRow("org-team", "DevSecOps", "TEAM"))

		bc, err := repo.GetBreadcrumb(ctx, "org-team")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(bc) != 3 {
			t.Fatalf("expected 3 items, got %d", len(bc))
		}
		if bc.String() != "Acme Corp > EMEA Subsidiary > DevSecOps" {
			t.Errorf("expected 'Acme Corp > EMEA Subsidiary > DevSecOps', got %q", bc.String())
		}
	})

	t.Run("GetBreadcrumb_NotFound", func(t *testing.T) {
		mock.ExpectQuery(regexp.QuoteMeta(`
WITH RECURSIVE org_tree AS (
    SELECT id, name, type, parent_id, 0 AS depth
    FROM organizations
    WHERE id = $1 AND deleted_at IS NULL
    UNION ALL
    SELECT o.id, o.name, o.type, o.parent_id, ot.depth + 1
    FROM organizations o
    INNER JOIN org_tree ot ON o.id = ot.parent_id
    WHERE o.deleted_at IS NULL AND ot.depth < 50
)
SELECT id, name, type
FROM org_tree
ORDER BY depth DESC;
`)).WithArgs("missing").
			WillReturnRows(sqlmock.NewRows([]string{"id", "name", "type"}))

		_, err := repo.GetBreadcrumb(ctx, "missing")
		if err != domain.ErrOrganizationNotFound {
			t.Fatalf("expected ErrOrganizationNotFound, got %v", err)
		}
	})
}
