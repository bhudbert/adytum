package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"adytum/internal/shared/identity/domain"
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
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'organizations' AND column_name = 'id' AND data_type IN ('bigint', 'integer')
    ) THEN
        ALTER TABLE persons DROP CONSTRAINT IF EXISTS persons_organization_id_fkey;
        ALTER TABLE organizations ALTER COLUMN id TYPE TEXT;
        ALTER TABLE persons ALTER COLUMN organization_id TYPE TEXT;
        ALTER TABLE persons ADD CONSTRAINT persons_organization_id_fkey FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE SET NULL;
    END IF;
END $$;

ALTER TABLE organizations ADD COLUMN IF NOT EXISTS type TEXT NOT NULL DEFAULT 'COMPANY';
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS parent_id TEXT REFERENCES organizations(id) ON DELETE SET NULL;
ALTER TABLE organizations ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP;

CREATE INDEX IF NOT EXISTS idx_organizations_parent ON organizations(parent_id);
CREATE INDEX IF NOT EXISTS idx_organizations_type ON organizations(type);
CREATE INDEX IF NOT EXISTS idx_organizations_updated ON organizations(updated_at);
CREATE INDEX IF NOT EXISTS idx_organizations_deleted ON organizations(deleted_at);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure organizations postgres schema: %w", err)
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
		return nil, fmt.Errorf("list organizations postgres: %w", err)
	}
	defer rows.Close()

	var orgs []domain.Organization
	for rows.Next() {
		var o domain.Organization
		var oType string
		if err := rows.Scan(
			&o.ID, &o.Name, &oType, &o.ParentID, &o.ParentName,
			&o.Description, &o.CreatedAt, &o.UpdatedAt, &o.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan organization postgres: %w", err)
		}
		o.Type = domain.OrganizationType(oType)
		orgs = append(orgs, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error organizations postgres: %w", err)
	}
	return orgs, nil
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
WHERE o.deleted_at IS NULL AND o.id != $1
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
		return nil, fmt.Errorf("list eligible parents postgres: %w", err)
	}
	defer rows.Close()

	var orgs []domain.Organization
	for rows.Next() {
		var o domain.Organization
		var oType string
		if err := rows.Scan(
			&o.ID, &o.Name, &oType, &o.ParentID, &o.ParentName,
			&o.Description, &o.CreatedAt, &o.UpdatedAt, &o.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan eligible parent postgres: %w", err)
		}
		o.Type = domain.OrganizationType(oType)
		orgs = append(orgs, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error eligible parents postgres: %w", err)
	}
	return orgs, nil
}

func (r *OrganizationRepository) FindByID(ctx context.Context, id string) (domain.Organization, error) {
	const query = `
SELECT o.id, o.name, o.type, o.parent_id, COALESCE(p.name, '') AS parent_name,
       COALESCE(o.description, ''), o.created_at, o.updated_at, o.deleted_at
FROM organizations o
LEFT JOIN organizations p ON o.parent_id = p.id
WHERE o.id = $1 AND o.deleted_at IS NULL;
`
	var o domain.Organization
	var oType string
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&o.ID, &o.Name, &oType, &o.ParentID, &o.ParentName,
		&o.Description, &o.CreatedAt, &o.UpdatedAt, &o.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Organization{}, domain.ErrOrganizationNotFound
		}
		return domain.Organization{}, fmt.Errorf("find organization by id postgres: %w", err)
	}
	o.Type = domain.OrganizationType(oType)
	return o, nil
}

func (r *OrganizationRepository) Create(ctx context.Context, org domain.Organization) (domain.Organization, error) {
	const query = `
INSERT INTO organizations (id, name, type, parent_id, description, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING created_at, updated_at;
`
	err := r.db.QueryRowContext(
		ctx,
		query,
		org.ID,
		org.Name,
		string(org.Type),
		org.ParentID,
		org.Description,
	).Scan(&org.CreatedAt, &org.UpdatedAt)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("create organization postgres: %w", err)
	}
	return org, nil
}

func (r *OrganizationRepository) Update(ctx context.Context, org domain.Organization) (domain.Organization, error) {
	const query = `
UPDATE organizations
SET name = $1, type = $2, parent_id = $3, description = $4, updated_at = CURRENT_TIMESTAMP
WHERE id = $5 AND deleted_at IS NULL
RETURNING created_at, updated_at;
`
	err := r.db.QueryRowContext(
		ctx,
		query,
		org.Name,
		string(org.Type),
		org.ParentID,
		org.Description,
		org.ID,
	).Scan(&org.CreatedAt, &org.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Organization{}, domain.ErrOrganizationNotFound
		}
		return domain.Organization{}, fmt.Errorf("update organization postgres: %w", err)
	}
	return org, nil
}

func (r *OrganizationRepository) Delete(ctx context.Context, id string) error {
	const query = `
UPDATE organizations
SET deleted_at = CURRENT_TIMESTAMP
WHERE id = $1 AND deleted_at IS NULL;
`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete organization postgres: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete organization rows affected postgres: %w", err)
	}
	if rows == 0 {
		return domain.ErrOrganizationNotFound
	}
	return nil
}
