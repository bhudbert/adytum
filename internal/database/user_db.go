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
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure users schema: %w", err)
	}
	return nil
}

func (r *userRepository) List(ctx context.Context) ([]domain.User, error) {
	const query = `
SELECT id, name, email, created_at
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
		if err := rows.Scan(&item.ID, &item.Name, &item.Email, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return items, nil
}

func (r *userRepository) Create(ctx context.Context, name, email string) (domain.User, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)

	if name == "" {
		return domain.User{}, domain.ErrInvalidUserName
	}
	if email == "" {
		return domain.User{}, domain.ErrInvalidUserEmail
	}

	const query = `
INSERT INTO users (name, email)
VALUES ($1, $2)
RETURNING id, name, email, created_at;
`
	var item domain.User
	if err := r.db.QueryRowContext(ctx, query, name, email).Scan(&item.ID, &item.Name, &item.Email, &item.CreatedAt); err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	return item, nil
}

func (r *userRepository) FindByID(ctx context.Context, id int64) (domain.User, error) {
	const query = `
SELECT id, name, email, created_at
FROM users
WHERE id = $1;
`
	var item domain.User
	if err := r.db.QueryRowContext(ctx, query, id).Scan(&item.ID, &item.Name, &item.Email, &item.CreatedAt); err != nil {
		return domain.User{}, fmt.Errorf("find user by id: %w", err)
	}

	return item, nil
}
