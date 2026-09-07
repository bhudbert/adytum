package sqlite

import (
	"context"
	"database/sql"
	"fmt"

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
    organization_id INTEGER REFERENCES organizations(id) ON DELETE SET NULL,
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
	_, _ = db.ExecContext(ctx, "ALTER TABLE persons ADD COLUMN organization_id INTEGER REFERENCES organizations(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_persons_organization ON persons(organization_id);")
	_, _ = db.ExecContext(ctx, "CREATE UNIQUE INDEX IF NOT EXISTS idx_persons_email_unique ON persons(email) WHERE email IS NOT NULL AND email != '';")

	return nil
}

func (r *PersonRepository) List(ctx context.Context) ([]domain.Person, error) {
	const query = `
SELECT p.id, COALESCE(p.organization_id, 0), COALESCE(o.name, ''),
       p.first_name, p.last_name, COALESCE(p.nickname, ''), COALESCE(p.birth_date, ''), COALESCE(p.email, ''), COALESCE(p.tel, ''),
       COALESCE(p.adress_first_line, ''), COALESCE(p.adress_second_line, ''), COALESCE(p.zip_code, ''), COALESCE(p.city, ''), COALESCE(p.country, ''),
       p.created_at, p.updated_at
FROM persons p
LEFT JOIN organizations o ON p.organization_id = o.id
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

func (r *PersonRepository) ListByOrganization(ctx context.Context, orgID int64) ([]domain.Person, error) {
	const query = `
SELECT p.id, COALESCE(p.organization_id, 0), COALESCE(o.name, ''),
       p.first_name, p.last_name, COALESCE(p.nickname, ''), COALESCE(p.birth_date, ''), COALESCE(p.email, ''), COALESCE(p.tel, ''),
       COALESCE(p.adress_first_line, ''), COALESCE(p.adress_second_line, ''), COALESCE(p.zip_code, ''), COALESCE(p.city, ''), COALESCE(p.country, ''),
       p.created_at, p.updated_at
FROM persons p
LEFT JOIN organizations o ON p.organization_id = o.id
WHERE p.organization_id = ?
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
	if input.OrganizationID > 0 {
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
SELECT p.id, COALESCE(p.organization_id, 0), COALESCE(o.name, ''),
       p.first_name, p.last_name, COALESCE(p.nickname, ''), COALESCE(p.birth_date, ''), COALESCE(p.email, ''), COALESCE(p.tel, ''),
       COALESCE(p.adress_first_line, ''), COALESCE(p.adress_second_line, ''), COALESCE(p.zip_code, ''), COALESCE(p.city, ''), COALESCE(p.country, ''),
       p.created_at, p.updated_at
FROM persons p
LEFT JOIN organizations o ON p.organization_id = o.id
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
	if input.OrganizationID > 0 {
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
