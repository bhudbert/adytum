package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"adytum/internal/domain"
)

type userRepository struct {
	db *sql.DB
}

func ensureUserSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS users (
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
		return fmt.Errorf("ensure users schema: %w", err)
	}

	const migrate = `
ALTER TABLE users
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
		return fmt.Errorf("migrate users schema: %w", err)
	}
	return nil
}

func (r *userRepository) List(ctx context.Context) ([]domain.User, error) {
	const query = `
SELECT id, first_name, last_name, nickname, birth_date, email, tel,
       adress_first_line, adress_second_line, zip_code, city, country, password,
       created_at, updated_at
FROM users
ORDER BY created_at DESC, id DESC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	items := make([]domain.User, 0)
	for rows.Next() {
		var item domain.User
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
			return nil, fmt.Errorf("scan user: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return items, nil
}

func (r *userRepository) Create(ctx context.Context, input domain.User) (domain.User, error) {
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
		return domain.User{}, domain.ErrInvalidUserInput
	}
	if input.LastName == "" || input.NickName == "" || input.BirthDate.IsZero() {
		return domain.User{}, domain.ErrInvalidUserInput
	}
	if input.Email == "" {
		return domain.User{}, domain.ErrInvalidUserInput
	}
	if input.Tel == "" || input.AdressFirstLine == "" || input.ZipCode == "" || input.City == "" || input.Country == "" || input.Password == "" {
		return domain.User{}, domain.ErrInvalidUserInput
	}

	const query = `
INSERT INTO users (
    first_name, last_name, nickname, birth_date, email, tel,
    adress_first_line, adress_second_line, zip_code, city, country, password
)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
RETURNING id, first_name, last_name, nickname, birth_date, email, tel,
          adress_first_line, adress_second_line, zip_code, city, country, password,
          created_at, updated_at;
`
	var item domain.User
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
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	return item, nil
}

func (r *userRepository) FindByID(ctx context.Context, id int64) (domain.User, error) {
	const query = `
SELECT id, first_name, last_name, nickname, birth_date, email, tel,
       adress_first_line, adress_second_line, zip_code, city, country, password,
       created_at, updated_at
FROM users
WHERE id = $1;
`
	var item domain.User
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
		return domain.User{}, fmt.Errorf("find user by id: %w", err)
	}

	return item, nil
}

func (r *userRepository) Update(ctx context.Context, input domain.User) (domain.User, error) {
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
		return domain.User{}, domain.ErrInvalidUserInput
	}

	const query = `
UPDATE users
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
	var item domain.User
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
			return domain.User{}, err
		}
		return domain.User{}, fmt.Errorf("update user: %w", err)
	}

	return item, nil
}

func (r *userRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM users WHERE id = $1;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted user rows: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
