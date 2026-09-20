package sqlite

import (
	"context"
	"database/sql"
	"fmt"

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
    id INTEGER PRIMARY KEY AUTOINCREMENT,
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
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_organizations_name ON organizations(name);
CREATE INDEX IF NOT EXISTS idx_organizations_kind ON organizations(kind);
CREATE INDEX IF NOT EXISTS idx_organizations_parent ON organizations(parent_id);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure organizations sqlite schema: %w", err)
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
		return nil, fmt.Errorf("list organizations sqlite: %w", err)
	}
	defer rows.Close()

	var orgs []domain.Organization
	for rows.Next() {
		var o domain.Organization
		if err := rows.Scan(
			&o.ID, &o.Name, &o.Kind, &o.Email, &o.Phone, &o.Website,
			&o.AddressFirstLine, &o.AddressSecondLine, &o.ZipCode, &o.City, &o.Country,
			&o.Description, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan organization sqlite: %w", err)
		}
		orgs = append(orgs, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organizations sqlite: %w", err)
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
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
`
	res, err := r.db.ExecContext(ctx, query,
		o.Name, o.Kind, o.Email, o.Phone, o.Website,
		o.AddressFirstLine, o.AddressSecondLine, o.ZipCode, o.City, o.Country,
		o.Description,
	)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("create organization sqlite: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Organization{}, fmt.Errorf("create organization last insert id sqlite: %w", err)
	}
	return r.FindByID(ctx, id)
}

func (r *OrganizationRepository) FindByID(ctx context.Context, id int64) (domain.Organization, error) {
	const query = `
SELECT id, name, kind, email, phone, website,
       address_first_line, address_second_line, zip_code, city, country,
       description, created_at, updated_at
FROM organizations
WHERE id = ?;
`
	var o domain.Organization
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&o.ID, &o.Name, &o.Kind, &o.Email, &o.Phone, &o.Website,
		&o.AddressFirstLine, &o.AddressSecondLine, &o.ZipCode, &o.City, &o.Country,
		&o.Description, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("find organization by id sqlite: %w", err)
	}
	return o, nil
}

func (r *OrganizationRepository) Update(ctx context.Context, o domain.Organization) (domain.Organization, error) {
	if err := o.Validate(); err != nil {
		return domain.Organization{}, err
	}
	const query = `
UPDATE organizations
SET name = ?, kind = ?, email = ?, phone = ?, website = ?,
    address_first_line = ?, address_second_line = ?, zip_code = ?, city = ?, country = ?,
    description = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?;
`
	res, err := r.db.ExecContext(ctx, query,
		o.Name, o.Kind, o.Email, o.Phone, o.Website,
		o.AddressFirstLine, o.AddressSecondLine, o.ZipCode, o.City, o.Country,
		o.Description, o.ID,
	)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("update organization sqlite: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return domain.Organization{}, fmt.Errorf("update organization rows affected sqlite: %w", err)
	}
	if rowsAffected == 0 {
		return domain.Organization{}, sql.ErrNoRows
	}
	return r.FindByID(ctx, o.ID)
}

func (r *OrganizationRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM organizations WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete organization sqlite: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete organization rows affected sqlite: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
