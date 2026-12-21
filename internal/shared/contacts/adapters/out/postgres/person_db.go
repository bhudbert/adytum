package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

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

	// 4. Table person_organizations
	const personOrgsSchema = `
CREATE TABLE IF NOT EXISTS person_organizations (
    id TEXT PRIMARY KEY,
    person_id BIGINT NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    role_or_title TEXT NOT NULL DEFAULT '',
    context_notes TEXT NOT NULL DEFAULT '',
    start_date DATE,
    end_date DATE,
    is_current BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_person_org_person ON person_organizations(person_id);
CREATE INDEX IF NOT EXISTS idx_person_org_organization ON person_organizations(organization_id);
CREATE INDEX IF NOT EXISTS idx_person_org_current ON person_organizations(is_current);
CREATE INDEX IF NOT EXISTS idx_person_org_deleted ON person_organizations(deleted_at);
`
	if _, err := db.ExecContext(ctx, personOrgsSchema); err != nil {
		return fmt.Errorf("ensure person_organizations schema postgres: %w", err)
	}

	return nil
}

func (r *PersonRepository) List(ctx context.Context) ([]domain.Person, error) {
	const query = `
SELECT p.id, COALESCE(curr.organization_id, ''), COALESCE(o.name, ''),
       p.first_name, p.last_name, COALESCE(p.nickname, ''), p.birth_date, COALESCE(p.email, ''), COALESCE(p.tel, ''),
       COALESCE(p.adress_first_line, ''), COALESCE(p.adress_second_line, ''), COALESCE(p.zip_code, ''), COALESCE(p.city, ''), COALESCE(p.country, ''),
       p.created_at, p.updated_at
FROM persons p
LEFT JOIN LATERAL (
    SELECT po.organization_id
    FROM person_organizations po
    WHERE po.person_id = p.id AND po.is_current = TRUE AND po.deleted_at IS NULL
    ORDER BY po.start_date DESC NULLS LAST, po.created_at DESC
    LIMIT 1
) curr ON TRUE
LEFT JOIN organizations o ON curr.organization_id = o.id AND o.deleted_at IS NULL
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
WITH RECURSIVE sub_orgs AS (
    SELECT id, 0 AS depth
    FROM organizations
    WHERE id = $1 AND deleted_at IS NULL
    UNION ALL
    SELECT o.id, so.depth + 1
    FROM organizations o
    INNER JOIN sub_orgs so ON o.parent_id = so.id
    WHERE o.deleted_at IS NULL AND so.depth < 50
)
SELECT p.id, COALESCE(curr.organization_id, ''), COALESCE(o.name, ''),
       p.first_name, p.last_name, COALESCE(p.nickname, ''), p.birth_date, COALESCE(p.email, ''), COALESCE(p.tel, ''),
       COALESCE(p.adress_first_line, ''), COALESCE(p.adress_second_line, ''),
       COALESCE(p.zip_code, ''), COALESCE(p.city, ''), COALESCE(p.country, ''),
       p.created_at, p.updated_at
FROM persons p
LEFT JOIN LATERAL (
    SELECT po.organization_id
    FROM person_organizations po
    WHERE po.person_id = p.id AND po.is_current = TRUE AND po.deleted_at IS NULL
    ORDER BY po.start_date DESC NULLS LAST, po.created_at DESC
    LIMIT 1
) curr ON TRUE
LEFT JOIN organizations o ON curr.organization_id = o.id AND o.deleted_at IS NULL
WHERE p.id IN (
    SELECT po.person_id FROM person_organizations po
    WHERE po.organization_id IN (SELECT id FROM sub_orgs) AND po.deleted_at IS NULL AND po.is_current = TRUE
)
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
SELECT p.id, COALESCE(curr.organization_id, ''), COALESCE(o.name, ''),
       p.first_name, p.last_name, COALESCE(p.nickname, ''), p.birth_date, COALESCE(p.email, ''), COALESCE(p.tel, ''),
       COALESCE(p.adress_first_line, ''), COALESCE(p.adress_second_line, ''), COALESCE(p.zip_code, ''), COALESCE(p.city, ''), COALESCE(p.country, ''),
       p.created_at, p.updated_at
FROM persons p
LEFT JOIN LATERAL (
    SELECT po.organization_id
    FROM person_organizations po
    WHERE po.person_id = p.id AND po.is_current = TRUE AND po.deleted_at IS NULL
    ORDER BY po.start_date DESC NULLS LAST, po.created_at DESC
    LIMIT 1
) curr ON TRUE
LEFT JOIN organizations o ON curr.organization_id = o.id AND o.deleted_at IS NULL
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

func (r *PersonRepository) GetAffiliationsByPerson(ctx context.Context, personID int64) ([]domain.PersonAffiliation, error) {
	const query = `
SELECT po.id, po.person_id, po.organization_id, COALESCE(o.name, ''), COALESCE(o.type, 'COMPANY'),
       po.role_or_title, po.context_notes, po.start_date, po.end_date, po.is_current,
       po.created_at, po.updated_at, po.deleted_at
FROM person_organizations po
LEFT JOIN organizations o ON po.organization_id = o.id
WHERE po.person_id = $1 AND po.deleted_at IS NULL
ORDER BY po.is_current DESC, po.start_date DESC NULLS LAST, po.created_at DESC;
`
	rows, err := r.db.QueryContext(ctx, query, personID)
	if err != nil {
		return nil, fmt.Errorf("get affiliations by person postgres: %w", err)
	}
	defer rows.Close()

	items := make([]domain.PersonAffiliation, 0)
	for rows.Next() {
		var aff domain.PersonAffiliation
		var startDate, endDate, deletedAt sql.NullTime
		if err := rows.Scan(
			&aff.ID,
			&aff.PersonID,
			&aff.OrganizationID,
			&aff.OrganizationName,
			&aff.OrganizationType,
			&aff.RoleOrTitle,
			&aff.ContextNotes,
			&startDate,
			&endDate,
			&aff.IsCurrent,
			&aff.CreatedAt,
			&aff.UpdatedAt,
			&deletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan affiliation postgres: %w", err)
		}
		if startDate.Valid {
			t := startDate.Time
			aff.StartDate = &t
		}
		if endDate.Valid {
			t := endDate.Time
			aff.EndDate = &t
		}
		if deletedAt.Valid {
			t := deletedAt.Time
			aff.DeletedAt = &t
		}
		items = append(items, aff)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows affiliations postgres: %w", err)
	}
	return items, nil
}

func (r *PersonRepository) GetMembersByOrganization(ctx context.Context, orgID string, currentOnly bool) ([]domain.OrganizationMember, error) {
	poCurrentCond := ""
	pCurrentCond := ""
	if currentOnly {
		poCurrentCond = " AND po.is_current = TRUE"
		pCurrentCond = " AND TRUE"
	}

	query := `
WITH RECURSIVE sub_orgs AS (
    SELECT id, name, 0 AS depth
    FROM organizations
    WHERE id = $1 AND deleted_at IS NULL
    UNION ALL
    SELECT o.id, o.name, so.depth + 1
    FROM organizations o
    INNER JOIN sub_orgs so ON o.parent_id = so.id
    WHERE o.deleted_at IS NULL AND so.depth < 50
)
SELECT po.id, po.person_id, so.id AS org_id, so.name AS org_name,
       p.first_name, p.last_name, COALESCE(p.nickname, ''),
       COALESCE(p.email, ''), COALESCE(p.tel, ''),
       po.role_or_title, po.context_notes, po.start_date, po.end_date, po.is_current
FROM person_organizations po
INNER JOIN sub_orgs so ON po.organization_id = so.id
INNER JOIN persons p ON po.person_id = p.id
WHERE po.deleted_at IS NULL` + poCurrentCond + `
UNION ALL
SELECT '' AS id, p.id AS person_id, so.id AS org_id, so.name AS org_name,
       p.first_name, p.last_name, COALESCE(p.nickname, ''),
       COALESCE(p.email, ''), COALESCE(p.tel, ''),
       '' AS role_or_title, '' AS context_notes, NULL AS start_date, NULL AS end_date, TRUE AS is_current
FROM persons p
INNER JOIN sub_orgs so ON p.organization_id = so.id
WHERE 1=1` + pCurrentCond + `
  AND NOT EXISTS (
      SELECT 1 FROM person_organizations po2
      WHERE po2.person_id = p.id AND po2.organization_id = so.id AND po2.deleted_at IS NULL
  )
ORDER BY is_current DESC, start_date DESC NULLS LAST, last_name ASC, first_name ASC;
`

	rows, err := r.db.QueryContext(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("get members by organization postgres: %w", err)
	}
	defer rows.Close()

	items := make([]domain.OrganizationMember, 0)
	for rows.Next() {
		var m domain.OrganizationMember
		var startDate, endDate sql.NullTime
		if err := rows.Scan(
			&m.AffiliationID,
			&m.PersonID,
			&m.OrganizationID,
			&m.OrganizationName,
			&m.FirstName,
			&m.LastName,
			&m.NickName,
			&m.Email,
			&m.Tel,
			&m.RoleOrTitle,
			&m.ContextNotes,
			&startDate,
			&endDate,
			&m.IsCurrent,
		); err != nil {
			return nil, fmt.Errorf("scan organization member postgres: %w", err)
		}
		if startDate.Valid {
			t := startDate.Time
			m.StartDate = &t
		}
		if endDate.Valid {
			t := endDate.Time
			m.EndDate = &t
		}
		items = append(items, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows organization members postgres: %w", err)
	}
	return items, nil
}

func (r *PersonRepository) AddAffiliation(ctx context.Context, aff domain.PersonAffiliation) error {
	if strings.TrimSpace(aff.ID) == "" {
		aff.ID = uuid.NewString()
	}
	const query = `
INSERT INTO person_organizations (
    id, person_id, organization_id, role_or_title, context_notes,
    start_date, end_date, is_current, created_at, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW());
`
	var startVal, endVal any
	if aff.StartDate != nil {
		startVal = *aff.StartDate
	}
	if aff.EndDate != nil {
		endVal = *aff.EndDate
	}

	if _, err := r.db.ExecContext(ctx, query,
		aff.ID,
		aff.PersonID,
		aff.OrganizationID,
		aff.RoleOrTitle,
		aff.ContextNotes,
		startVal,
		endVal,
		aff.IsCurrent,
	); err != nil {
		return fmt.Errorf("add affiliation postgres: %w", err)
	}
	return nil
}

func (r *PersonRepository) UpdateAffiliation(ctx context.Context, aff domain.PersonAffiliation) error {
	const query = `
UPDATE person_organizations
SET organization_id = $1,
    role_or_title = $2,
    context_notes = $3,
    start_date = $4,
    end_date = $5,
    is_current = $6,
    updated_at = NOW()
WHERE id = $7 AND person_id = $8 AND deleted_at IS NULL;
`
	var startVal, endVal any
	if aff.StartDate != nil {
		startVal = *aff.StartDate
	}
	if aff.EndDate != nil {
		endVal = *aff.EndDate
	}

	res, err := r.db.ExecContext(ctx, query,
		aff.OrganizationID,
		aff.RoleOrTitle,
		aff.ContextNotes,
		startVal,
		endVal,
		aff.IsCurrent,
		aff.ID,
		aff.PersonID,
	)
	if err != nil {
		return fmt.Errorf("update affiliation postgres: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update affiliation rows affected postgres: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *PersonRepository) DeleteAffiliation(ctx context.Context, personID int64, affID string) error {
	const query = `
UPDATE person_organizations
SET deleted_at = NOW(), is_current = FALSE, updated_at = NOW()
WHERE id = $1 AND person_id = $2 AND deleted_at IS NULL;
`
	res, err := r.db.ExecContext(ctx, query, affID, personID)
	if err != nil {
		return fmt.Errorf("delete affiliation postgres: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete affiliation rows affected postgres: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *PersonRepository) EndCurrentAffiliation(ctx context.Context, personID int64, endDate time.Time) error {
	const query = `
UPDATE person_organizations
SET is_current = FALSE, end_date = COALESCE(end_date, $1), updated_at = NOW()
WHERE person_id = $2 AND is_current = TRUE AND deleted_at IS NULL;
`
	if _, err := r.db.ExecContext(ctx, query, endDate, personID); err != nil {
		return fmt.Errorf("end current affiliation postgres: %w", err)
	}
	return nil
}

