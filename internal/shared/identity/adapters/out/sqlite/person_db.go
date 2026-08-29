package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	identitydomain "adytum/internal/shared/identity/domain"
	"adytum/internal/shared/sqlite"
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
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    nickname TEXT NOT NULL,
    birth_date TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    tel TEXT NOT NULL,
    adress_first_line TEXT NOT NULL,
    adress_second_line TEXT NOT NULL,
    zip_code TEXT NOT NULL,
    city TEXT NOT NULL,
    country TEXT NOT NULL,
    password TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure persons schema sqlite: %w", err)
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
		return nil, fmt.Errorf("list persons sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]identitydomain.Person, 0)
	for rows.Next() {
		var item identitydomain.Person
		var birthDateStr string
		var createdAt, updatedAt any
		if err := rows.Scan(
			&item.ID,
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
			&item.Password,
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

	if input.FirstName == "" || input.LastName == "" || input.NickName == "" || input.BirthDate.IsZero() || input.Email == "" ||
		input.Tel == "" || input.AdressFirstLine == "" || input.ZipCode == "" || input.City == "" || input.Country == "" || input.Password == "" {
		return identitydomain.Person{}, identitydomain.ErrInvalidPersonInput
	}

	const query = `
INSERT INTO persons (
    first_name, last_name, nickname, birth_date, email, tel,
    adress_first_line, adress_second_line, zip_code, city, country, password,
    created_at, updated_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, first_name, last_name, nickname, birth_date, email, tel,
          adress_first_line, adress_second_line, zip_code, city, country, password,
          created_at, updated_at;
`
	var item identitydomain.Person
	var birthDateStr string
	var createdAt, updatedAt any

	birthDateFormatted := input.BirthDate.Format("2006-01-02")
	if err := r.db.QueryRowContext(
		ctx,
		query,
		input.FirstName,
		input.LastName,
		input.NickName,
		birthDateFormatted,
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
		&birthDateStr,
		&item.Email,
		&item.Tel,
		&item.AdressFirstLine,
		&item.AdressSecondLine,
		&item.ZipCode,
		&item.City,
		&item.Country,
		&item.Password,
		&createdAt,
		&updatedAt,
	); err != nil {
		return identitydomain.Person{}, fmt.Errorf("create person sqlite: %w", err)
	}

	item.BirthDate = sqlite.ParseDate(birthDateStr)
	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *PersonRepository) FindByID(ctx context.Context, id int64) (identitydomain.Person, error) {
	const query = `
SELECT id, first_name, last_name, nickname, birth_date, email, tel,
       adress_first_line, adress_second_line, zip_code, city, country, password,
       created_at, updated_at
FROM persons
WHERE id = ?;
`
	var item identitydomain.Person
	var birthDateStr string
	var createdAt, updatedAt any

	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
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
		&item.Password,
		&createdAt,
		&updatedAt,
	); err != nil {
		return identitydomain.Person{}, fmt.Errorf("find person by id sqlite: %w", err)
	}

	item.BirthDate = sqlite.ParseDate(birthDateStr)
	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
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

	if input.ID == 0 || input.FirstName == "" || input.LastName == "" || input.NickName == "" || input.BirthDate.IsZero() ||
		input.Email == "" || input.Tel == "" || input.AdressFirstLine == "" || input.ZipCode == "" || input.City == "" || input.Country == "" || input.Password == "" {
		return identitydomain.Person{}, identitydomain.ErrInvalidPersonInput
	}

	const query = `
UPDATE persons
SET first_name = ?,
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
    password = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING id, first_name, last_name, nickname, birth_date, email, tel,
          adress_first_line, adress_second_line, zip_code, city, country, password,
          created_at, updated_at;
`
	var item identitydomain.Person
	var birthDateStr string
	var createdAt, updatedAt any

	birthDateFormatted := input.BirthDate.Format("2006-01-02")
	if err := r.db.QueryRowContext(
		ctx,
		query,
		input.FirstName,
		input.LastName,
		input.NickName,
		birthDateFormatted,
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
		&birthDateStr,
		&item.Email,
		&item.Tel,
		&item.AdressFirstLine,
		&item.AdressSecondLine,
		&item.ZipCode,
		&item.City,
		&item.Country,
		&item.Password,
		&createdAt,
		&updatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return identitydomain.Person{}, err
		}
		return identitydomain.Person{}, fmt.Errorf("update person sqlite: %w", err)
	}

	item.BirthDate = sqlite.ParseDate(birthDateStr)
	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *PersonRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM persons WHERE id = ?;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete person sqlite: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted person rows sqlite: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
