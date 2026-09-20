package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"adytum/internal/shared/contacts/domain"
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
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_organizations_name ON organizations(name);
CREATE INDEX IF NOT EXISTS idx_organizations_kind ON organizations(kind);
CREATE INDEX IF NOT EXISTS idx_organizations_parent ON organizations(parent_id);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure organizations postgres schema: %w", err)
	}
	return nil
}

func (r *OrganizationRepository) List(ctx context.Context) ([]domain.Organization, error) {
	const query = `
SELECT id, name, kind, email, phone, website,
       address_first_line, address_second_line, zip_code, city, country,
       description, created_at, updated_at
FROM organizations
ORDER BY name ASC, id ASC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list organizations postgres: %w", err)
	}
	defer rows.Close()

	var orgs []domain.Organization
	for rows.Next() {
		var o domain.Organization
		var idStr string
		if err := rows.Scan(
			&idStr, &o.Name, &o.Kind, &o.Email, &o.Phone, &o.Website,
			&o.AddressFirstLine, &o.AddressSecondLine, &o.ZipCode, &o.City, &o.Country,
			&o.Description, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan organization postgres: %w", err)
		}
		if parsed, err := strconv.ParseInt(idStr, 10, 64); err == nil {
			o.ID = parsed
		}
		orgs = append(orgs, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organizations postgres: %w", err)
	}
	return orgs, nil
}

func (r *OrganizationRepository) Create(ctx context.Context, o domain.Organization) (domain.Organization, error) {
	if err := o.Validate(); err != nil {
		return domain.Organization{}, err
	}
	const query = `
INSERT INTO organizations (
    name, kind, email, phone, website,
    address_first_line, address_second_line, zip_code, city, country,
    description, created_at, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), NOW())
RETURNING id, created_at, updated_at;
`
	var idStr string
	err := r.db.QueryRowContext(ctx, query,
		o.Name, o.Kind, o.Email, o.Phone, o.Website,
		o.AddressFirstLine, o.AddressSecondLine, o.ZipCode, o.City, o.Country,
		o.Description,
	).Scan(&idStr, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("create organization postgres: %w", err)
	}
	if parsed, err := strconv.ParseInt(idStr, 10, 64); err == nil {
		o.ID = parsed
	}
	return o, nil
}

func (r *OrganizationRepository) FindByID(ctx context.Context, id int64) (domain.Organization, error) {
	const query = `
SELECT id, name, kind, email, phone, website,
       address_first_line, address_second_line, zip_code, city, country,
       description, created_at, updated_at
FROM organizations
WHERE id = $1;
`
	var o domain.Organization
	var idStr string
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&idStr, &o.Name, &o.Kind, &o.Email, &o.Phone, &o.Website,
		&o.AddressFirstLine, &o.AddressSecondLine, &o.ZipCode, &o.City, &o.Country,
		&o.Description, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("find organization by id postgres: %w", err)
	}
	if parsed, err := strconv.ParseInt(idStr, 10, 64); err == nil {
		o.ID = parsed
	}
	return o, nil
}

func (r *OrganizationRepository) Update(ctx context.Context, o domain.Organization) (domain.Organization, error) {
	if err := o.Validate(); err != nil {
		return domain.Organization{}, err
	}
	const query = `
UPDATE organizations
SET name = $2, kind = $3, email = $4, phone = $5, website = $6,
    address_first_line = $7, address_second_line = $8, zip_code = $9, city = $10, country = $11,
    description = $12, updated_at = NOW()
WHERE id = $1
RETURNING updated_at;
`
	err := r.db.QueryRowContext(ctx, query,
		o.ID, o.Name, o.Kind, o.Email, o.Phone, o.Website,
		o.AddressFirstLine, o.AddressSecondLine, o.ZipCode, o.City, o.Country,
		o.Description,
	).Scan(&o.UpdatedAt)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("update organization postgres: %w", err)
	}
	return o, nil
}

func (r *OrganizationRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM organizations WHERE id = $1;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete organization postgres: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete organization rows affected postgres: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
