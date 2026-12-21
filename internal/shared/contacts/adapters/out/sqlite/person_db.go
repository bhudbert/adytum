package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"adytum/internal/shared/contacts/domain"
	"adytum/internal/shared/sqlite"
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
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    organization_id TEXT,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    nickname TEXT NOT NULL DEFAULT '',
    birth_date TEXT NOT NULL DEFAULT '',
    email TEXT,
    tel TEXT NOT NULL DEFAULT '',
    adress_first_line TEXT NOT NULL DEFAULT '',
    adress_second_line TEXT NOT NULL DEFAULT '',
    zip_code TEXT NOT NULL DEFAULT '',
    city TEXT NOT NULL DEFAULT '',
    country TEXT NOT NULL DEFAULT '',
    password TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_persons_organization ON persons(organization_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_persons_email_unique ON persons(email) WHERE email IS NOT NULL AND email != '';
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure persons schema sqlite: %w", err)
	}

	// Migrations idempotentes au cas où la table existait déjà
	_, _ = db.ExecContext(ctx, "ALTER TABLE persons ADD COLUMN organization_id TEXT;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_persons_organization ON persons(organization_id);")
	_, _ = db.ExecContext(ctx, "CREATE UNIQUE INDEX IF NOT EXISTS idx_persons_email_unique ON persons(email) WHERE email IS NOT NULL AND email != '';")

	// 3. Table person_organizations
	const personOrgsSchema = `
CREATE TABLE IF NOT EXISTS person_organizations (
    id TEXT PRIMARY KEY,
    person_id INTEGER NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    role_or_title TEXT NOT NULL DEFAULT '',
    context_notes TEXT NOT NULL DEFAULT '',
    start_date TEXT,
    end_date TEXT,
    is_current INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);
CREATE INDEX IF NOT EXISTS idx_person_org_person ON person_organizations(person_id);
CREATE INDEX IF NOT EXISTS idx_person_org_organization ON person_organizations(organization_id);
CREATE INDEX IF NOT EXISTS idx_person_org_current ON person_organizations(is_current);
CREATE INDEX IF NOT EXISTS idx_person_org_deleted ON person_organizations(deleted_at);
`
	if _, err := db.ExecContext(ctx, personOrgsSchema); err != nil {
		return fmt.Errorf("ensure person_organizations schema sqlite: %w", err)
	}

	return nil
}

func (r *PersonRepository) List(ctx context.Context) ([]domain.Person, error) {
	const query = `
SELECT p.id,
       COALESCE((
           SELECT po.organization_id
           FROM person_organizations po
           WHERE po.person_id = p.id AND po.is_current = 1 AND po.deleted_at IS NULL
           ORDER BY po.start_date DESC, po.created_at DESC
           LIMIT 1
       ), ''),
       COALESCE((
           SELECT o.name
           FROM person_organizations po
           INNER JOIN organizations o ON po.organization_id = o.id AND o.deleted_at IS NULL
           WHERE po.person_id = p.id AND po.is_current = 1 AND po.deleted_at IS NULL
           ORDER BY po.start_date DESC, po.created_at DESC
           LIMIT 1
       ), ''),
       p.first_name, p.last_name, COALESCE(p.nickname, ''), COALESCE(p.birth_date, ''), COALESCE(p.email, ''), COALESCE(p.tel, ''),
       COALESCE(p.adress_first_line, ''), COALESCE(p.adress_second_line, ''), COALESCE(p.zip_code, ''), COALESCE(p.city, ''), COALESCE(p.country, ''),
       p.created_at, p.updated_at
FROM persons p
ORDER BY p.created_at DESC, p.id DESC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list persons sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Person, 0)
	for rows.Next() {
		var item domain.Person
		var birthDateStr string
		var createdAt, updatedAt any
		if err := rows.Scan(
			&item.ID,
			&item.OrganizationID,
			&item.OrganizationName,
			&item.FirstName,
			&item.LastName,
			&item.NickName,
			&birthDateStr,
			&item.Email,
			&item.Tel,
			&item.AdressFirstLine,
			&item.AdressSecondLine,
			&item.ZipCode,
			&item.City,
			&item.Country,
			&createdAt,
			&updatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan person sqlite: %w", err)
		}
		item.BirthDate = sqlite.ParseDate(birthDateStr)
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate persons sqlite: %w", err)
	}

	return items, nil
}

func (r *PersonRepository) ListByOrganization(ctx context.Context, orgID string) ([]domain.Person, error) {
	const query = `
WITH RECURSIVE sub_orgs AS (
    SELECT id, 0 AS depth
    FROM organizations
    WHERE id = ? AND deleted_at IS NULL
    UNION ALL
    SELECT o.id, so.depth + 1
    FROM organizations o
    INNER JOIN sub_orgs so ON o.parent_id = so.id
    WHERE o.deleted_at IS NULL AND so.depth < 50
)
SELECT p.id,
       COALESCE((
           SELECT po.organization_id
           FROM person_organizations po
           WHERE po.person_id = p.id AND po.is_current = 1 AND po.deleted_at IS NULL
           ORDER BY po.start_date DESC, po.created_at DESC
           LIMIT 1
       ), ''),
       COALESCE((
           SELECT o.name
           FROM person_organizations po
           INNER JOIN organizations o ON po.organization_id = o.id AND o.deleted_at IS NULL
           WHERE po.person_id = p.id AND po.is_current = 1 AND po.deleted_at IS NULL
           ORDER BY po.start_date DESC, po.created_at DESC
           LIMIT 1
       ), ''),
       p.first_name, p.last_name, COALESCE(p.nickname, ''), COALESCE(p.birth_date, ''), COALESCE(p.email, ''), COALESCE(p.tel, ''),
       COALESCE(p.adress_first_line, ''), COALESCE(p.adress_second_line, ''), COALESCE(p.zip_code, ''), COALESCE(p.city, ''), COALESCE(p.country, ''),
       p.created_at, p.updated_at
FROM persons p
WHERE p.id IN (
    SELECT po.person_id FROM person_organizations po
    WHERE po.organization_id IN (SELECT id FROM sub_orgs) AND po.deleted_at IS NULL AND po.is_current = 1
)
ORDER BY p.last_name ASC, p.first_name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("list persons by organization sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Person, 0)
	for rows.Next() {
		var item domain.Person
		var birthDateStr string
		var createdAt, updatedAt any
		if err := rows.Scan(
			&item.ID,
			&item.OrganizationID,
			&item.OrganizationName,
			&item.FirstName,
			&item.LastName,
			&item.NickName,
			&birthDateStr,
			&item.Email,
			&item.Tel,
			&item.AdressFirstLine,
			&item.AdressSecondLine,
			&item.ZipCode,
			&item.City,
			&item.Country,
			&createdAt,
			&updatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan person sqlite: %w", err)
		}
		item.BirthDate = sqlite.ParseDate(birthDateStr)
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate persons by organization sqlite: %w", err)
	}

	return items, nil
}

func (r *PersonRepository) Create(ctx context.Context, input domain.Person) (domain.Person, error) {
	if err := input.Validate(); err != nil {
		return domain.Person{}, err
	}

	var orgID any
	if input.OrganizationID != "" {
		orgID = input.OrganizationID
	}
	var birthDateStr string
	if !input.BirthDate.IsZero() {
		birthDateStr = input.BirthDate.Format("2006-01-02")
	}
	var emailVal any
	if input.Email != "" {
		emailVal = input.Email
	}

	const query = `
INSERT INTO persons (
    organization_id, first_name, last_name, nickname, birth_date, email, tel,
    adress_first_line, adress_second_line, zip_code, city, country, password,
    created_at, updated_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
`
	res, err := r.db.ExecContext(
		ctx,
		query,
		orgID,
		input.FirstName,
		input.LastName,
		input.NickName,
		birthDateStr,
		emailVal,
		input.Tel,
		input.AdressFirstLine,
		input.AdressSecondLine,
		input.ZipCode,
		input.City,
		input.Country,
	)
	if err != nil {
		return domain.Person{}, fmt.Errorf("create person sqlite: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return domain.Person{}, fmt.Errorf("create person last insert id sqlite: %w", err)
	}

	return r.FindByID(ctx, id)
}

func (r *PersonRepository) FindByID(ctx context.Context, id int64) (domain.Person, error) {
	const query = `
SELECT p.id,
       COALESCE((
           SELECT po.organization_id
           FROM person_organizations po
           WHERE po.person_id = p.id AND po.is_current = 1 AND po.deleted_at IS NULL
           ORDER BY po.start_date DESC, po.created_at DESC
           LIMIT 1
       ), ''),
       COALESCE((
           SELECT o.name
           FROM person_organizations po
           INNER JOIN organizations o ON po.organization_id = o.id AND o.deleted_at IS NULL
           WHERE po.person_id = p.id AND po.is_current = 1 AND po.deleted_at IS NULL
           ORDER BY po.start_date DESC, po.created_at DESC
           LIMIT 1
       ), ''),
       p.first_name, p.last_name, COALESCE(p.nickname, ''), COALESCE(p.birth_date, ''), COALESCE(p.email, ''), COALESCE(p.tel, ''),
       COALESCE(p.adress_first_line, ''), COALESCE(p.adress_second_line, ''), COALESCE(p.zip_code, ''), COALESCE(p.city, ''), COALESCE(p.country, ''),
       p.created_at, p.updated_at
FROM persons p
WHERE p.id = ?;
`
	var item domain.Person
	var birthDateStr string
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.OrganizationID,
		&item.OrganizationName,
		&item.FirstName,
		&item.LastName,
		&item.NickName,
		&birthDateStr,
		&item.Email,
		&item.Tel,
		&item.AdressFirstLine,
		&item.AdressSecondLine,
		&item.ZipCode,
		&item.City,
		&item.Country,
		&createdAt,
		&updatedAt,
	); err != nil {
		return domain.Person{}, fmt.Errorf("find person by id sqlite: %w", err)
	}

	item.BirthDate = sqlite.ParseDate(birthDateStr)
	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)

	return item, nil
}

func (r *PersonRepository) Update(ctx context.Context, input domain.Person) (domain.Person, error) {
	if input.ID <= 0 {
		return domain.Person{}, domain.ErrInvalidPersonInput
	}
	if err := input.Validate(); err != nil {
		return domain.Person{}, err
	}

	var orgID any
	if input.OrganizationID != "" {
		orgID = input.OrganizationID
	}
	var birthDateStr string
	if !input.BirthDate.IsZero() {
		birthDateStr = input.BirthDate.Format("2006-01-02")
	}
	var emailVal any
	if input.Email != "" {
		emailVal = input.Email
	}

	const query = `
UPDATE persons
SET organization_id = ?,
    first_name = ?,
    last_name = ?,
    nickname = ?,
    birth_date = ?,
    email = ?,
    tel = ?,
    adress_first_line = ?,
    adress_second_line = ?,
    zip_code = ?,
    city = ?,
    country = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;
`
	res, err := r.db.ExecContext(
		ctx,
		query,
		orgID,
		input.FirstName,
		input.LastName,
		input.NickName,
		birthDateStr,
		emailVal,
		input.Tel,
		input.AdressFirstLine,
		input.AdressSecondLine,
		input.ZipCode,
		input.City,
		input.Country,
		input.ID,
	)
	if err != nil {
		return domain.Person{}, fmt.Errorf("update person sqlite: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return domain.Person{}, fmt.Errorf("update person rows affected sqlite: %w", err)
	}
	if rows == 0 {
		return domain.Person{}, sql.ErrNoRows
	}

	return r.FindByID(ctx, input.ID)
}

func (r *PersonRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM persons WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete person sqlite: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete person rows affected sqlite: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *PersonRepository) GetAffiliationsByPerson(ctx context.Context, personID int64) ([]domain.PersonAffiliation, error) {
	const query = `
SELECT po.id, po.person_id, po.organization_id, COALESCE(o.name, ''), COALESCE(o.type, 'COMPANY'),
       po.role_or_title, po.context_notes, COALESCE(po.start_date, ''), COALESCE(po.end_date, ''), po.is_current,
       po.created_at, po.updated_at, po.deleted_at
FROM person_organizations po
LEFT JOIN organizations o ON po.organization_id = o.id
WHERE po.person_id = ? AND po.deleted_at IS NULL
ORDER BY po.is_current DESC, po.start_date DESC, po.created_at DESC;
`
	rows, err := r.db.QueryContext(ctx, query, personID)
	if err != nil {
		return nil, fmt.Errorf("get affiliations by person sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]domain.PersonAffiliation, 0)
	for rows.Next() {
		var aff domain.PersonAffiliation
		var startDateStr, endDateStr string
		var isCurrent int
		var createdAt, updatedAt, deletedAt any
		if err := rows.Scan(
			&aff.ID,
			&aff.PersonID,
			&aff.OrganizationID,
			&aff.OrganizationName,
			&aff.OrganizationType,
			&aff.RoleOrTitle,
			&aff.ContextNotes,
			&startDateStr,
			&endDateStr,
			&isCurrent,
			&createdAt,
			&updatedAt,
			&deletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan affiliation sqlite: %w", err)
		}
		aff.IsCurrent = (isCurrent != 0)
		if startDateStr != "" {
			t := sqlite.ParseTime(startDateStr)
			aff.StartDate = &t
		}
		if endDateStr != "" {
			t := sqlite.ParseTime(endDateStr)
			aff.EndDate = &t
		}
		aff.CreatedAt = sqlite.ParseTime(createdAt)
		aff.UpdatedAt = sqlite.ParseTime(updatedAt)
		if deletedAt != nil {
			t := sqlite.ParseTime(deletedAt)
			aff.DeletedAt = &t
		}
		items = append(items, aff)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows affiliations sqlite: %w", err)
	}
	return items, nil
}

func (r *PersonRepository) GetMembersByOrganization(ctx context.Context, orgID string, currentOnly bool) ([]domain.OrganizationMember, error) {
	poCurrentCond := ""
	pCurrentCond := ""
	if currentOnly {
		poCurrentCond = " AND po.is_current = 1"
		pCurrentCond = " AND 1=1"
	}

	query := `
WITH RECURSIVE sub_orgs AS (
    SELECT id, name, 0 AS depth
    FROM organizations
    WHERE id = ? AND deleted_at IS NULL
    UNION ALL
    SELECT o.id, o.name, so.depth + 1
    FROM organizations o
    INNER JOIN sub_orgs so ON o.parent_id = so.id
    WHERE o.deleted_at IS NULL AND so.depth < 50
)
SELECT po.id, po.person_id, so.id AS org_id, so.name AS org_name,
       p.first_name, p.last_name, COALESCE(p.nickname, ''),
       COALESCE(p.email, ''), COALESCE(p.tel, ''),
       po.role_or_title, po.context_notes, COALESCE(po.start_date, ''), COALESCE(po.end_date, ''), po.is_current
FROM person_organizations po
INNER JOIN sub_orgs so ON po.organization_id = so.id
INNER JOIN persons p ON po.person_id = p.id
WHERE po.deleted_at IS NULL` + poCurrentCond + `
UNION ALL
SELECT '' AS id, p.id AS person_id, so.id AS org_id, so.name AS org_name,
       p.first_name, p.last_name, COALESCE(p.nickname, ''),
       COALESCE(p.email, ''), COALESCE(p.tel, ''),
       '' AS role_or_title, '' AS context_notes, '' AS start_date, '' AS end_date, 1 AS is_current
FROM persons p
INNER JOIN sub_orgs so ON p.organization_id = so.id
WHERE 1=1` + pCurrentCond + `
  AND NOT EXISTS (
      SELECT 1 FROM person_organizations po2
      WHERE po2.person_id = p.id AND po2.organization_id = so.id AND po2.deleted_at IS NULL
  )
ORDER BY is_current DESC, start_date DESC, last_name ASC, first_name ASC;
`

	rows, err := r.db.QueryContext(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("get members by organization sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]domain.OrganizationMember, 0)
	for rows.Next() {
		var m domain.OrganizationMember
		var startDateStr, endDateStr string
		var isCurrent int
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
			&startDateStr,
			&endDateStr,
			&isCurrent,
		); err != nil {
			return nil, fmt.Errorf("scan organization member sqlite: %w", err)
		}
		m.IsCurrent = (isCurrent != 0)
		if startDateStr != "" {
			t := sqlite.ParseTime(startDateStr)
			m.StartDate = &t
		}
		if endDateStr != "" {
			t := sqlite.ParseTime(endDateStr)
			m.EndDate = &t
		}
		items = append(items, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows organization members sqlite: %w", err)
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
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'));
`
	var startVal, endVal any
	if aff.StartDate != nil {
		startVal = aff.StartDate.Format("2006-01-02")
	}
	if aff.EndDate != nil {
		endVal = aff.EndDate.Format("2006-01-02")
	}

	isCurrentInt := 0
	if aff.IsCurrent {
		isCurrentInt = 1
	}

	if _, err := r.db.ExecContext(ctx, query,
		aff.ID,
		aff.PersonID,
		aff.OrganizationID,
		aff.RoleOrTitle,
		aff.ContextNotes,
		startVal,
		endVal,
		isCurrentInt,
	); err != nil {
		return fmt.Errorf("add affiliation sqlite: %w", err)
	}
	return nil
}

func (r *PersonRepository) UpdateAffiliation(ctx context.Context, aff domain.PersonAffiliation) error {
	const query = `
UPDATE person_organizations
SET organization_id = ?,
    role_or_title = ?,
    context_notes = ?,
    start_date = ?,
    end_date = ?,
    is_current = ?,
    updated_at = datetime('now')
WHERE id = ? AND person_id = ? AND deleted_at IS NULL;
`
	var startVal, endVal any
	if aff.StartDate != nil {
		startVal = aff.StartDate.Format("2006-01-02")
	}
	if aff.EndDate != nil {
		endVal = aff.EndDate.Format("2006-01-02")
	}

	isCurrentInt := 0
	if aff.IsCurrent {
		isCurrentInt = 1
	}

	res, err := r.db.ExecContext(ctx, query,
		aff.OrganizationID,
		aff.RoleOrTitle,
		aff.ContextNotes,
		startVal,
		endVal,
		isCurrentInt,
		aff.ID,
		aff.PersonID,
	)
	if err != nil {
		return fmt.Errorf("update affiliation sqlite: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update affiliation rows affected sqlite: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *PersonRepository) DeleteAffiliation(ctx context.Context, personID int64, affID string) error {
	const query = `
UPDATE person_organizations
SET deleted_at = datetime('now'), is_current = 0, updated_at = datetime('now')
WHERE id = ? AND person_id = ? AND deleted_at IS NULL;
`
	res, err := r.db.ExecContext(ctx, query, affID, personID)
	if err != nil {
		return fmt.Errorf("delete affiliation sqlite: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete affiliation rows affected sqlite: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *PersonRepository) EndCurrentAffiliation(ctx context.Context, personID int64, endDate time.Time) error {
	const query = `
UPDATE person_organizations
SET is_current = 0,
    end_date = CASE WHEN end_date IS NULL OR end_date = '' THEN ? ELSE end_date END,
    updated_at = datetime('now')
WHERE person_id = ? AND is_current = 1 AND deleted_at IS NULL;
`
	if _, err := r.db.ExecContext(ctx, query, endDate.Format("2006-01-02"), personID); err != nil {
		return fmt.Errorf("end current affiliation sqlite: %w", err)
	}
	return nil
}

