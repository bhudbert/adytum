package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	identitydomain "adytum/internal/shared/identity/domain"
)

type PersonRepository struct {
	db *sql.DB
}

func NewPersonRepository(db *sql.DB) *PersonRepository {
	return &PersonRepository{db: db}
}

func EnsurePersonSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS persons (
    id BIGSERIAL PRIMARY KEY,
	first_name TEXT NOT NULL,
	last_name TEXT NOT NULL,
	nickname TEXT NOT NULL,
	birth_date DATE NOT NULL,
    email TEXT NOT NULL UNIQUE,
	tel TEXT NOT NULL,
	adress_first_line TEXT NOT NULL,
	adress_second_line TEXT NOT NULL,
	zip_code TEXT NOT NULL,
	city TEXT NOT NULL,
	country TEXT NOT NULL,
	password TEXT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure persons schema: %w", err)
	}

	const migrate = `
ALTER TABLE persons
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
	ADD COLUMN IF NOT EXISTS password TEXT,
	ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
`

	if _, err := db.ExecContext(ctx, migrate); err != nil {
		return fmt.Errorf("migrate persons schema: %w", err)
	}
	return nil
}

func (r *PersonRepository) List(ctx context.Context) ([]identitydomain.Person, error) {
	const query = `
SELECT id, first_name, last_name, nickname, birth_date, email, tel,
       adress_first_line, adress_second_line, zip_code, city, country, password,
       created_at, updated_at
FROM persons
ORDER BY created_at DESC, id DESC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list persons: %w", err)
	}
	defer rows.Close()

	items := make([]identitydomain.Person, 0)
	for rows.Next() {
		var item identitydomain.Person
		if err := rows.Scan(
			&item.ID,
			&item.FirstName,
			&item.LastName,
			&item.NickName,
			&item.BirthDate,
			&item.Email,
			&item.Tel,
			&item.AdressFirstLine,
			&item.AdressSecondLine,
			&item.ZipCode,
			&item.City,
			&item.Country,
			&item.Password,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan person: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate persons: %w", err)
	}

	return items, nil
}

func (r *PersonRepository) Create(ctx context.Context, input identitydomain.Person) (identitydomain.Person, error) {
	input.FirstName = strings.TrimSpace(input.FirstName)
	input.LastName = strings.TrimSpace(input.LastName)
	input.NickName = strings.TrimSpace(input.NickName)
	input.Email = strings.TrimSpace(input.Email)
	input.Tel = strings.TrimSpace(input.Tel)
	input.AdressFirstLine = strings.TrimSpace(input.AdressFirstLine)
	input.AdressSecondLine = strings.TrimSpace(input.AdressSecondLine)
	input.ZipCode = strings.TrimSpace(input.ZipCode)
	input.City = strings.TrimSpace(input.City)
	input.Country = strings.TrimSpace(input.Country)
	input.Password = strings.TrimSpace(input.Password)

	if input.FirstName == "" {
		return identitydomain.Person{}, identitydomain.ErrInvalidPersonInput
	}
	if input.LastName == "" || input.NickName == "" || input.BirthDate.IsZero() {
		return identitydomain.Person{}, identitydomain.ErrInvalidPersonInput
	}
	if input.Email == "" {
		return identitydomain.Person{}, identitydomain.ErrInvalidPersonInput
	}
	if input.Tel == "" || input.AdressFirstLine == "" || input.ZipCode == "" || input.City == "" || input.Country == "" || input.Password == "" {
		return identitydomain.Person{}, identitydomain.ErrInvalidPersonInput
	}

	const query = `
INSERT INTO persons (
    first_name, last_name, nickname, birth_date, email, tel,
    adress_first_line, adress_second_line, zip_code, city, country, password
)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
RETURNING id, first_name, last_name, nickname, birth_date, email, tel,
          adress_first_line, adress_second_line, zip_code, city, country, password,
          created_at, updated_at;
`
	var item identitydomain.Person
	if err := r.db.QueryRowContext(
		ctx,
		query,
		input.FirstName,
		input.LastName,
		input.NickName,
		input.BirthDate,
		input.Email,
		input.Tel,
		input.AdressFirstLine,
		input.AdressSecondLine,
		input.ZipCode,
		input.City,
		input.Country,
		input.Password,
	).Scan(
		&item.ID,
		&item.FirstName,
		&item.LastName,
		&item.NickName,
		&item.BirthDate,
		&item.Email,
		&item.Tel,
		&item.AdressFirstLine,
		&item.AdressSecondLine,
		&item.ZipCode,
		&item.City,
		&item.Country,
		&item.Password,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return identitydomain.Person{}, fmt.Errorf("create person: %w", err)
	}

	return item, nil
}

func (r *PersonRepository) FindByID(ctx context.Context, id int64) (identitydomain.Person, error) {
	const query = `
SELECT id, first_name, last_name, nickname, birth_date, email, tel,
       adress_first_line, adress_second_line, zip_code, city, country, password,
       created_at, updated_at
FROM persons
WHERE id = $1;
`
	var item identitydomain.Person
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.FirstName,
		&item.LastName,
		&item.NickName,
		&item.BirthDate,
		&item.Email,
		&item.Tel,
		&item.AdressFirstLine,
		&item.AdressSecondLine,
		&item.ZipCode,
		&item.City,
		&item.Country,
		&item.Password,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return identitydomain.Person{}, fmt.Errorf("find person by id: %w", err)
	}

	return item, nil
}

func (r *PersonRepository) Update(ctx context.Context, input identitydomain.Person) (identitydomain.Person, error) {
	input.FirstName = strings.TrimSpace(input.FirstName)
	input.LastName = strings.TrimSpace(input.LastName)
	input.NickName = strings.TrimSpace(input.NickName)
	input.Email = strings.TrimSpace(input.Email)
	input.Tel = strings.TrimSpace(input.Tel)
	input.AdressFirstLine = strings.TrimSpace(input.AdressFirstLine)
	input.AdressSecondLine = strings.TrimSpace(input.AdressSecondLine)
	input.ZipCode = strings.TrimSpace(input.ZipCode)
	input.City = strings.TrimSpace(input.City)
	input.Country = strings.TrimSpace(input.Country)
	input.Password = strings.TrimSpace(input.Password)

	if input.ID == 0 || input.FirstName == "" || input.LastName == "" || input.NickName == "" || input.BirthDate.IsZero() || input.Email == "" || input.Tel == "" || input.AdressFirstLine == "" || input.ZipCode == "" || input.City == "" || input.Country == "" || input.Password == "" {
		return identitydomain.Person{}, identitydomain.ErrInvalidPersonInput
	}

	const query = `
UPDATE persons
SET first_name = $1,
    last_name = $2,
    nickname = $3,
    birth_date = $4,
    email = $5,
    tel = $6,
    adress_first_line = $7,
    adress_second_line = $8,
    zip_code = $9,
    city = $10,
    country = $11,
    password = $12,
    updated_at = NOW()
WHERE id = $13
RETURNING id, first_name, last_name, nickname, birth_date, email, tel,
          adress_first_line, adress_second_line, zip_code, city, country, password,
          created_at, updated_at;
`
	var item identitydomain.Person
	if err := r.db.QueryRowContext(
		ctx,
		query,
		input.FirstName,
		input.LastName,
		input.NickName,
		input.BirthDate,
		input.Email,
		input.Tel,
		input.AdressFirstLine,
		input.AdressSecondLine,
		input.ZipCode,
		input.City,
		input.Country,
		input.Password,
		input.ID,
	).Scan(
		&item.ID,
		&item.FirstName,
		&item.LastName,
		&item.NickName,
		&item.BirthDate,
		&item.Email,
		&item.Tel,
		&item.AdressFirstLine,
		&item.AdressSecondLine,
		&item.ZipCode,
		&item.City,
		&item.Country,
		&item.Password,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return identitydomain.Person{}, err
		}
		return identitydomain.Person{}, fmt.Errorf("update person: %w", err)
	}

	return item, nil
}

func (r *PersonRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM persons WHERE id = $1;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete person: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted person rows: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
