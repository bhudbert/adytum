package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"adytum/internal/shared/identity/domain"
	"adytum/internal/shared/sqlite"
)

type OrganizationRepository struct {
	db *sql.DB
}

func NewOrganizationRepository(db *sql.DB) *OrganizationRepository {
	return &OrganizationRepository{db: db}
}

func EnsureOrganizationSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS organizations (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    type TEXT NOT NULL DEFAULT 'COMPANY',
    parent_id TEXT REFERENCES organizations(id) ON DELETE SET NULL,
    kind TEXT NOT NULL DEFAULT 'COMPANY' CHECK (kind IN ('COMPANY', 'TEAM', 'GROUP', 'OTHER')),
    email TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    website TEXT NOT NULL DEFAULT '',
    address_first_line TEXT NOT NULL DEFAULT '',
    address_second_line TEXT NOT NULL DEFAULT '',
    zip_code TEXT NOT NULL DEFAULT '',
    city TEXT NOT NULL DEFAULT '',
    country TEXT NOT NULL DEFAULT '',
    description TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_organizations_parent ON organizations(parent_id);
CREATE INDEX IF NOT EXISTS idx_organizations_type ON organizations(type);
CREATE INDEX IF NOT EXISTS idx_organizations_updated ON organizations(updated_at);
CREATE INDEX IF NOT EXISTS idx_organizations_deleted ON organizations(deleted_at);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure organizations sqlite schema: %w", err)
	}

	// S'assurer que les colonnes type, parent_id et deleted_at existent si la table existait déjà
	rows, err := db.QueryContext(ctx, "PRAGMA table_info(organizations);")
	if err == nil {
		defer rows.Close()
		hasType := false
		hasParent := false
		hasDeleted := false

		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull, pk int
			var dfltValue any
			if err := rows.Scan(&cid, &name, &ctype, &notnull, &dfltValue, &pk); err == nil {
				switch name {
				case "type":
					hasType = true
				case "parent_id":
					hasParent = true
				case "deleted_at":
					hasDeleted = true
				}
			}
		}

		if !hasType {
			_, _ = db.ExecContext(ctx, "ALTER TABLE organizations ADD COLUMN type TEXT NOT NULL DEFAULT 'COMPANY';")
		}
		if !hasParent {
			_, _ = db.ExecContext(ctx, "ALTER TABLE organizations ADD COLUMN parent_id TEXT REFERENCES organizations(id) ON DELETE SET NULL;")
		}
		if !hasDeleted {
			_, _ = db.ExecContext(ctx, "ALTER TABLE organizations ADD COLUMN deleted_at DATETIME;")
		}
	}

	return nil
}

func (r *OrganizationRepository) List(ctx context.Context) ([]domain.Organization, error) {
	const query = `
SELECT o.id, o.name, o.type, o.parent_id, COALESCE(p.name, '') AS parent_name,
       COALESCE(o.description, ''), o.created_at, o.updated_at, o.deleted_at
FROM organizations o
LEFT JOIN organizations p ON o.parent_id = p.id
WHERE o.deleted_at IS NULL
ORDER BY o.name ASC, o.id ASC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list organizations sqlite: %w", err)
	}
	defer rows.Close()

	var orgs []domain.Organization
	for rows.Next() {
		var o domain.Organization
		var oType string
		var parentID sql.NullString
		var createdAtRaw, updatedAtRaw, deletedAtRaw any

		if err := rows.Scan(
			&o.ID, &o.Name, &oType, &parentID, &o.ParentName,
			&o.Description, &createdAtRaw, &updatedAtRaw, &deletedAtRaw,
		); err != nil {
			return nil, fmt.Errorf("scan organization sqlite: %w", err)
		}

		o.Type = domain.OrganizationType(oType)
		if parentID.Valid {
			val := parentID.String
			o.ParentID = &val
		}
		o.CreatedAt = sqlite.ParseTime(createdAtRaw)
		o.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
		if deletedAtRaw != nil {
			del := sqlite.ParseTime(deletedAtRaw)
			if !del.IsZero() {
				o.DeletedAt = &del
			}
		}

		orgs = append(orgs, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error organizations sqlite: %w", err)
	}
	return enrichOrganizationsWithBreadcrumbs(orgs), nil
}

func (r *OrganizationRepository) ListParentsEligible(ctx context.Context, currentOrgID string) ([]domain.Organization, error) {
	var query string
	var args []any

	if currentOrgID != "" {
		query = `
SELECT o.id, o.name, o.type, o.parent_id, COALESCE(p.name, '') AS parent_name,
       COALESCE(o.description, ''), o.created_at, o.updated_at, o.deleted_at
FROM organizations o
LEFT JOIN organizations p ON o.parent_id = p.id
WHERE o.deleted_at IS NULL AND o.id != ?
ORDER BY o.name ASC, o.id ASC;
`
		args = append(args, currentOrgID)
	} else {
		query = `
SELECT o.id, o.name, o.type, o.parent_id, COALESCE(p.name, '') AS parent_name,
       COALESCE(o.description, ''), o.created_at, o.updated_at, o.deleted_at
FROM organizations o
LEFT JOIN organizations p ON o.parent_id = p.id
WHERE o.deleted_at IS NULL
ORDER BY o.name ASC, o.id ASC;
`
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list eligible parents sqlite: %w", err)
	}
	defer rows.Close()

	var orgs []domain.Organization
	for rows.Next() {
		var o domain.Organization
		var oType string
		var parentID sql.NullString
		var createdAtRaw, updatedAtRaw, deletedAtRaw any

		if err := rows.Scan(
			&o.ID, &o.Name, &oType, &parentID, &o.ParentName,
			&o.Description, &createdAtRaw, &updatedAtRaw, &deletedAtRaw,
		); err != nil {
			return nil, fmt.Errorf("scan eligible parent sqlite: %w", err)
		}

		o.Type = domain.OrganizationType(oType)
		if parentID.Valid {
			val := parentID.String
			o.ParentID = &val
		}
		o.CreatedAt = sqlite.ParseTime(createdAtRaw)
		o.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
		if deletedAtRaw != nil {
			del := sqlite.ParseTime(deletedAtRaw)
			if !del.IsZero() {
				o.DeletedAt = &del
			}
		}

		orgs = append(orgs, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error eligible parents sqlite: %w", err)
	}
	return orgs, nil
}

func (r *OrganizationRepository) FindByID(ctx context.Context, id string) (domain.Organization, error) {
	const query = `
SELECT o.id, o.name, o.type, o.parent_id, COALESCE(p.name, '') AS parent_name,
       COALESCE(o.description, ''), o.created_at, o.updated_at, o.deleted_at
FROM organizations o
LEFT JOIN organizations p ON o.parent_id = p.id
WHERE o.id = ? AND o.deleted_at IS NULL;
`
	var o domain.Organization
	var oType string
	var parentID sql.NullString
	var createdAtRaw, updatedAtRaw, deletedAtRaw any

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&o.ID, &o.Name, &oType, &parentID, &o.ParentName,
		&o.Description, &createdAtRaw, &updatedAtRaw, &deletedAtRaw,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Organization{}, domain.ErrOrganizationNotFound
		}
		return domain.Organization{}, fmt.Errorf("find organization by id sqlite: %w", err)
	}

	o.Type = domain.OrganizationType(oType)
	if parentID.Valid {
		val := parentID.String
		o.ParentID = &val
	}
	o.CreatedAt = sqlite.ParseTime(createdAtRaw)
	o.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
	if deletedAtRaw != nil {
		del := sqlite.ParseTime(deletedAtRaw)
		if !del.IsZero() {
			o.DeletedAt = &del
		}
	}

	return o, nil
}

func (r *OrganizationRepository) Create(ctx context.Context, org domain.Organization) (domain.Organization, error) {
	const query = `
INSERT INTO organizations (id, name, type, parent_id, description, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?);
`
	now := time.Now().UTC()
	if org.CreatedAt.IsZero() {
		org.CreatedAt = now
	}
	if org.UpdatedAt.IsZero() {
		org.UpdatedAt = now
	}

	var parentVal any
	if org.ParentID != nil {
		parentVal = *org.ParentID
	}

	_, err := r.db.ExecContext(
		ctx,
		query,
		org.ID,
		org.Name,
		string(org.Type),
		parentVal,
		org.Description,
		org.CreatedAt.Format(time.RFC3339),
		org.UpdatedAt.Format(time.RFC3339),
	)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("create organization sqlite: %w", err)
	}

	return org, nil
}

func (r *OrganizationRepository) Update(ctx context.Context, org domain.Organization) (domain.Organization, error) {
	const query = `
UPDATE organizations
SET name = ?, type = ?, parent_id = ?, description = ?, updated_at = ?
WHERE id = ? AND deleted_at IS NULL;
`
	org.UpdatedAt = time.Now().UTC()
	var parentVal any
	if org.ParentID != nil {
		parentVal = *org.ParentID
	}

	res, err := r.db.ExecContext(
		ctx,
		query,
		org.Name,
		string(org.Type),
		parentVal,
		org.Description,
		org.UpdatedAt.Format(time.RFC3339),
		org.ID,
	)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("update organization sqlite: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return domain.Organization{}, fmt.Errorf("update organization rows affected sqlite: %w", err)
	}
	if rows == 0 {
		return domain.Organization{}, domain.ErrOrganizationNotFound
	}

	return org, nil
}

func (r *OrganizationRepository) Delete(ctx context.Context, id string) error {
	const query = `
UPDATE organizations
SET deleted_at = ?
WHERE id = ? AND deleted_at IS NULL;
`
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := r.db.ExecContext(ctx, query, now, id)
	if err != nil {
		return fmt.Errorf("delete organization sqlite: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete organization rows affected sqlite: %w", err)
	}
	if rows == 0 {
		return domain.ErrOrganizationNotFound
	}

	return nil
}

func (r *OrganizationRepository) GetBreadcrumb(ctx context.Context, orgID string) (domain.OrgBreadcrumb, error) {
	orgID = strings.TrimSpace(orgID)
	if orgID == "" {
		return nil, domain.ErrOrganizationNotFound
	}

	const query = `
WITH RECURSIVE org_tree AS (
    SELECT id, name, type, parent_id, 0 AS depth
    FROM organizations
    WHERE id = ? AND deleted_at IS NULL
    UNION ALL
    SELECT o.id, o.name, o.type, o.parent_id, ot.depth + 1
    FROM organizations o
    INNER JOIN org_tree ot ON o.id = ot.parent_id
    WHERE o.deleted_at IS NULL AND ot.depth < 50
)
SELECT id, name, type
FROM org_tree
ORDER BY depth DESC;
`
	rows, err := r.db.QueryContext(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("get breadcrumb sqlite: %w", err)
	}
	defer rows.Close()

	var items domain.OrgBreadcrumb
	for rows.Next() {
		var item domain.OrgBreadcrumbItem
		var typeStr string
		if err := rows.Scan(&item.ID, &item.Name, &typeStr); err != nil {
			return nil, fmt.Errorf("scan breadcrumb item sqlite: %w", err)
		}
		item.Type = domain.OrganizationType(typeStr)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows breadcrumb sqlite: %w", err)
	}
	if len(items) == 0 {
		return nil, domain.ErrOrganizationNotFound
	}
	return items, nil
}

func (r *OrganizationRepository) ListOrganizations(ctx context.Context) ([]domain.Organization, error) {
	orgs, err := r.List(ctx)
	if err != nil {
		return nil, err
	}
	return enrichOrganizationsWithBreadcrumbs(orgs), nil
}

func enrichOrganizationsWithBreadcrumbs(orgs []domain.Organization) []domain.Organization {
	byID := make(map[string]domain.Organization, len(orgs))
	for _, o := range orgs {
		byID[o.ID] = o
	}

	result := make([]domain.Organization, len(orgs))
	for i, o := range orgs {
		var chain []domain.OrgBreadcrumbItem
		curr := &o
		visited := make(map[string]bool)
		for curr != nil && !visited[curr.ID] {
			visited[curr.ID] = true
			chain = append([]domain.OrgBreadcrumbItem{{
				ID:   curr.ID,
				Name: curr.Name,
				Type: curr.Type,
			}}, chain...)

			if curr.ParentID == nil || *curr.ParentID == "" {
				break
			}
			parent, exists := byID[*curr.ParentID]
			if !exists {
				break
			}
			curr = &parent
		}
		o.Breadcrumb = chain
		result[i] = o
	}
	return result
}
