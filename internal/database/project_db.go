package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"adytum/internal/domain"
)

type projectRepository struct {
	db *sql.DB
}

func ensureProjectSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS projects (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
	type_id BIGINT REFERENCES metadata_types(id) ON DELETE SET NULL,
	category_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure projects schema: %w", err)
	}
	return nil
}

func (r *projectRepository) List(ctx context.Context) ([]domain.Project, error) {
	const query = `
SELECT id, name, description, COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at
FROM projects
ORDER BY created_at DESC, id DESC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Project, 0)
	for rows.Next() {
		var item domain.Project
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.TypeID, &item.CategoryID, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate projects: %w", err)
	}

	return items, nil
}

func (r *projectRepository) Create(ctx context.Context, proj domain.Project) (domain.Project, error) {
	proj.Name = strings.TrimSpace(proj.Name)
	proj.Description = strings.TrimSpace(proj.Description)
	if proj.Name == "" {
		return domain.Project{}, domain.ErrInvalidProject
	}

	const query = `
INSERT INTO projects (name, description, type_id, category_id)
VALUES ($1, $2, NULLIF($3, 0), NULLIF($4, 0))
RETURNING id, name, description, COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at;
`
	var item domain.Project
	if err := r.db.QueryRowContext(ctx, query, proj.Name, proj.Description, proj.TypeID, proj.CategoryID).Scan(&item.ID, &item.Name, &item.Description, &item.TypeID, &item.CategoryID, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return domain.Project{}, fmt.Errorf("create project: %w", err)
	}

	return item, nil
}

func (r *projectRepository) FindByID(ctx context.Context, id int64) (domain.Project, error) {
	const query = `
SELECT id, name, description, COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at
FROM projects
WHERE id = $1;
`
	var item domain.Project
	if err := r.db.QueryRowContext(ctx, query, id).Scan(&item.ID, &item.Name, &item.Description, &item.TypeID, &item.CategoryID, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return domain.Project{}, err
		}
		return domain.Project{}, fmt.Errorf("find project: %w", err)
	}

	return item, nil
}

func (r *projectRepository) Update(ctx context.Context, proj domain.Project) (domain.Project, error) {
	proj.Name = strings.TrimSpace(proj.Name)
	proj.Description = strings.TrimSpace(proj.Description)
	if proj.Name == "" {
		return domain.Project{}, domain.ErrInvalidProject
	}

	const query = `
UPDATE projects
SET name = $1, description = $2, type_id = NULLIF($3, 0), category_id = NULLIF($4, 0), updated_at = NOW()
WHERE id = $5
RETURNING id, name, description, COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at;
`
	var item domain.Project
	if err := r.db.QueryRowContext(ctx, query, proj.Name, proj.Description, proj.TypeID, proj.CategoryID, proj.ID).Scan(&item.ID, &item.Name, &item.Description, &item.TypeID, &item.CategoryID, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return domain.Project{}, err
		}
		return domain.Project{}, fmt.Errorf("update project: %w", err)
	}

	return item, nil
}

func (r *projectRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM projects WHERE id = $1;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete project: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted project rows: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

