package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"adytum/internal/shared/contacts/domain"
)

type PersonRepository struct {
	db *sql.DB
}

func NewPersonRepository(db *sql.DB) *PersonRepository {
	return &PersonRepository{db: db}
}

func EnsurePersonSchema(ctx context.Context, db *sql.DB) error {
	// 1. Assurer que la table organizations existe en premier
	if err := EnsureOrganizationSchema(ctx, db); err != nil {
		return err
	}

	// 2. Table persons
	const schema = `
CREATE TABLE IF NOT EXISTS persons (
    id BIGSERIAL PRIMARY KEY,
    organization_id TEXT REFERENCES organizations(id) ON DELETE SET NULL,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    nickname TEXT,
    birth_date DATE,
    email TEXT,
    tel TEXT,
    adress_first_line TEXT,
    adress_second_line TEXT,
    zip_code TEXT,
    city TEXT,
    country TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure persons schema: %w", err)
	}

	// 3. Migrations idempotentes pour bases existantes
	const migrate = `
ALTER TABLE persons
    ADD COLUMN IF NOT EXISTS organization_id TEXT,
    ADD COLUMN IF NOT EXISTS first_name TEXT,
    ADD COLUMN IF NOT EXISTS last_name TEXT,
    ADD COLUMN IF NOT EXISTS nickname TEXT,
    ADD COLUMN IF NOT EXISTS birth_date DATE,
    ADD COLUMN IF NOT EXISTS tel TEXT,
    ADD COLUMN IF NOT EXISTS adress_first_line TEXT,
    ADD COLUMN IF NOT EXISTS adress_second_line TEXT,
    ADD COLUMN IF NOT EXISTS zip_code TEXT,
    ADD COLUMN IF NOT EXISTS city TEXT,
    ADD COLUMN IF NOT EXISTS country TEXT,
    ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'persons' AND column_name = 'organization_id' AND data_type IN ('bigint', 'integer')
    ) THEN
        ALTER TABLE persons DROP CONSTRAINT IF EXISTS persons_organization_id_fkey;
        ALTER TABLE persons ALTER COLUMN organization_id TYPE TEXT;
        ALTER TABLE persons ADD CONSTRAINT persons_organization_id_fkey FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE SET NULL;
    END IF;
END $$;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'persons' AND column_name = 'password') THEN
        ALTER TABLE persons ALTER COLUMN password DROP NOT NULL;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'persons' AND column_name = 'nickname') THEN
        ALTER TABLE persons ALTER COLUMN nickname DROP NOT NULL;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'persons' AND column_name = 'birth_date') THEN
        ALTER TABLE persons ALTER COLUMN birth_date DROP NOT NULL;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'persons' AND column_name = 'email') THEN
        ALTER TABLE persons ALTER COLUMN email DROP NOT NULL;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'persons' AND column_name = 'tel') THEN
        ALTER TABLE persons ALTER COLUMN tel DROP NOT NULL;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'persons' AND column_name = 'adress_first_line') THEN
        ALTER TABLE persons ALTER COLUMN adress_first_line DROP NOT NULL;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'persons' AND column_name = 'adress_second_line') THEN
        ALTER TABLE persons ALTER COLUMN adress_second_line DROP NOT NULL;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'persons' AND column_name = 'zip_code') THEN
        ALTER TABLE persons ALTER COLUMN zip_code DROP NOT NULL;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'persons' AND column_name = 'city') THEN
        ALTER TABLE persons ALTER COLUMN city DROP NOT NULL;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'persons' AND column_name = 'country') THEN
        ALTER TABLE persons ALTER COLUMN country DROP NOT NULL;
    END IF;
END $$;
ALTER TABLE persons DROP CONSTRAINT IF EXISTS persons_email_key;
CREATE INDEX IF NOT EXISTS idx_persons_organization ON persons(organization_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_persons_email_unique ON persons(email) WHERE email IS NOT NULL AND email != '';
`
	if _, err := db.ExecContext(ctx, migrate); err != nil {
		return fmt.Errorf("migrate persons schema: %w", err)
	}
	return nil
}

func (r *PersonRepository) List(ctx context.Context) ([]domain.Person, error) {
	const query = `
SELECT p.id, COALESCE(p.organization_id, ''), COALESCE(o.name, ''),
       p.first_name, p.last_name, COALESCE(p.nickname, ''), p.birth_date, COALESCE(p.email, ''), COALESCE(p.tel, ''),
       COALESCE(p.adress_first_line, ''), COALESCE(p.adress_second_line, ''), COALESCE(p.zip_code, ''), COALESCE(p.city, ''), COALESCE(p.country, ''),
       p.created_at, p.updated_at
FROM persons p
LEFT JOIN organizations o ON p.organization_id = o.id
ORDER BY p.created_at DESC, p.id DESC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list persons: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Person, 0)
	for rows.Next() {
		var item domain.Person
		var birthDate sql.NullTime
		if err := rows.Scan(
			&item.ID,
			&item.OrganizationID,
			&item.OrganizationName,
			&item.FirstName,
			&item.LastName,
			&item.NickName,
			&birthDate,
			&item.Email,
			&item.Tel,
			&item.AdressFirstLine,
			&item.AdressSecondLine,
			&item.ZipCode,
			&item.City,
			&item.Country,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan person: %w", err)
		}
		if birthDate.Valid {
			item.BirthDate = birthDate.Time
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate persons: %w", err)
	}

	return items, nil
}

func (r *PersonRepository) ListByOrganization(ctx context.Context, orgID string) ([]domain.Person, error) {
	const query = `
SELECT p.id, COALESCE(p.organization_id, ''), COALESCE(o.name, ''),
       p.first_name, p.last_name, COALESCE(p.nickname, ''), p.birth_date, COALESCE(p.email, ''), COALESCE(p.tel, ''),
       COALESCE(p.adress_first_line, ''), COALESCE(p.adress_second_line, ''), COALESCE(p.zip_code, ''), COALESCE(p.city, ''), COALESCE(p.country, ''),
       p.created_at, p.updated_at
FROM persons p
LEFT JOIN organizations o ON p.organization_id = o.id
WHERE p.organization_id = $1
ORDER BY p.last_name ASC, p.first_name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("list persons by organization: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Person, 0)
	for rows.Next() {
		var item domain.Person
		var birthDate sql.NullTime
		if err := rows.Scan(
			&item.ID,
			&item.OrganizationID,
			&item.OrganizationName,
			&item.FirstName,
			&item.LastName,
			&item.NickName,
			&birthDate,
			&item.Email,
			&item.Tel,
			&item.AdressFirstLine,
			&item.AdressSecondLine,
			&item.ZipCode,
			&item.City,
			&item.Country,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan person: %w", err)
		}
		if birthDate.Valid {
			item.BirthDate = birthDate.Time
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate persons by organization: %w", err)
	}

	return items, nil
}

func (r *PersonRepository) Create(ctx context.Context, input domain.Person) (domain.Person, error) {
	if err := input.Validate(); err != nil {
		return domain.Person{}, err
	}

	var birthDateVal any
	if !input.BirthDate.IsZero() {
		birthDateVal = input.BirthDate
	}
	var emailVal any
	if input.Email != "" {
		emailVal = input.Email
	}

	const query = `
INSERT INTO persons (
    organization_id, first_name, last_name, nickname, birth_date, email, tel,
    adress_first_line, adress_second_line, zip_code, city, country
)
VALUES (NULLIF($1, ''), $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING id, COALESCE(organization_id, ''), first_name, last_name, COALESCE(nickname, ''), birth_date, COALESCE(email, ''), COALESCE(tel, ''),
          COALESCE(adress_first_line, ''), COALESCE(adress_second_line, ''), COALESCE(zip_code, ''), COALESCE(city, ''), COALESCE(country, ''),
          created_at, updated_at;
`
	var item domain.Person
	var birthDate sql.NullTime
	if err := r.db.QueryRowContext(
		ctx,
		query,
		input.OrganizationID,
		input.FirstName,
		input.LastName,
		input.NickName,
		birthDateVal,
		emailVal,
		input.Tel,
		input.AdressFirstLine,
		input.AdressSecondLine,
		input.ZipCode,
		input.City,
		input.Country,
	).Scan(
		&item.ID,
		&item.OrganizationID,
		&item.FirstName,
		&item.LastName,
		&item.NickName,
		&birthDate,
		&item.Email,
		&item.Tel,
		&item.AdressFirstLine,
		&item.AdressSecondLine,
		&item.ZipCode,
		&item.City,
		&item.Country,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return domain.Person{}, fmt.Errorf("create person: %w", err)
	}
	if birthDate.Valid {
		item.BirthDate = birthDate.Time
	}

	return item, nil
}

func (r *PersonRepository) FindByID(ctx context.Context, id int64) (domain.Person, error) {
	const query = `
SELECT p.id, COALESCE(p.organization_id, ''), COALESCE(o.name, ''),
       p.first_name, p.last_name, COALESCE(p.nickname, ''), p.birth_date, COALESCE(p.email, ''), COALESCE(p.tel, ''),
       COALESCE(p.adress_first_line, ''), COALESCE(p.adress_second_line, ''), COALESCE(p.zip_code, ''), COALESCE(p.city, ''), COALESCE(p.country, ''),
       p.created_at, p.updated_at
FROM persons p
LEFT JOIN organizations o ON p.organization_id = o.id
WHERE p.id = $1;
`
	var item domain.Person
	var birthDate sql.NullTime
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.OrganizationID,
		&item.OrganizationName,
		&item.FirstName,
		&item.LastName,
		&item.NickName,
		&birthDate,
		&item.Email,
		&item.Tel,
		&item.AdressFirstLine,
		&item.AdressSecondLine,
		&item.ZipCode,
		&item.City,
		&item.Country,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return domain.Person{}, fmt.Errorf("find person by id: %w", err)
	}
	if birthDate.Valid {
		item.BirthDate = birthDate.Time
	}

	return item, nil
}

func (r *PersonRepository) Update(ctx context.Context, input domain.Person) (domain.Person, error) {
	if input.ID <= 0 {
		return domain.Person{}, domain.ErrInvalidPersonInput
	}
	if err := input.Validate(); err != nil {
		return domain.Person{}, err
	}

	var birthDateVal any
	if !input.BirthDate.IsZero() {
		birthDateVal = input.BirthDate
	}
	var emailVal any
	if input.Email != "" {
		emailVal = input.Email
	}

	const query = `
UPDATE persons
SET organization_id = NULLIF($1, ''),
    first_name = $2,
    last_name = $3,
    nickname = $4,
    birth_date = $5,
    email = $6,
    tel = $7,
    adress_first_line = $8,
    adress_second_line = $9,
    zip_code = $10,
    city = $11,
    country = $12,
    updated_at = NOW()
WHERE id = $13
RETURNING id, COALESCE(organization_id, ''), first_name, last_name, COALESCE(nickname, ''), birth_date, COALESCE(email, ''), COALESCE(tel, ''),
          COALESCE(adress_first_line, ''), COALESCE(adress_second_line, ''), COALESCE(zip_code, ''), COALESCE(city, ''), COALESCE(country, ''),
          created_at, updated_at;
`
	var item domain.Person
	var birthDate sql.NullTime
	if err := r.db.QueryRowContext(
		ctx,
		query,
		input.OrganizationID,
		input.FirstName,
		input.LastName,
		input.NickName,
		birthDateVal,
		emailVal,
		input.Tel,
		input.AdressFirstLine,
		input.AdressSecondLine,
		input.ZipCode,
		input.City,
		input.Country,
		input.ID,
	).Scan(
		&item.ID,
		&item.OrganizationID,
		&item.FirstName,
		&item.LastName,
		&item.NickName,
		&birthDate,
		&item.Email,
		&item.Tel,
		&item.AdressFirstLine,
		&item.AdressSecondLine,
		&item.ZipCode,
		&item.City,
		&item.Country,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return domain.Person{}, fmt.Errorf("update person: %w", err)
	}
	if birthDate.Valid {
		item.BirthDate = birthDate.Time
	}

	return item, nil
}

func (r *PersonRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM persons WHERE id = $1;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete person: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete person rows affected: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
