package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	projectsdomain "adytum/internal/core/projects/domain"
	"adytum/internal/shared/sqlite"
)

type ProjectRepository struct {
	db *sql.DB
}

func NewProjectRepository(db *sql.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func EnsureProjectSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS projects (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL,
    category_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure projects schema sqlite: %w", err)
	}
	return nil
}

func (r *ProjectRepository) List(ctx context.Context) ([]projectsdomain.Project, error) {
	const query = `
SELECT id, name, description, COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at
FROM projects
ORDER BY created_at DESC, id DESC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list projects sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]projectsdomain.Project, 0)
	for rows.Next() {
		var item projectsdomain.Project
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.TypeID, &item.CategoryID, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan project sqlite: %w", err)
		}
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate projects sqlite: %w", err)
	}

	return items, nil
}

func (r *ProjectRepository) Create(ctx context.Context, input projectsdomain.Project) (projectsdomain.Project, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	if input.Name == "" {
		return projectsdomain.Project{}, projectsdomain.ErrInvalidProject
	}

	const query = `
INSERT INTO projects (name, description, type_id, category_id, created_at, updated_at)
VALUES (?, ?, NULLIF(?, 0), NULLIF(?, 0), CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, name, description, COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at;
`
	var item projectsdomain.Project
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, input.Name, input.Description, input.TypeID, input.CategoryID).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.TypeID,
		&item.CategoryID,
		&createdAt,
		&updatedAt,
	); err != nil {
		return projectsdomain.Project{}, fmt.Errorf("create project sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *ProjectRepository) FindByID(ctx context.Context, id int64) (projectsdomain.Project, error) {
	const query = `
SELECT id, name, description, COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at
FROM projects
WHERE id = ?;
`
	var item projectsdomain.Project
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.TypeID,
		&item.CategoryID,
		&createdAt,
		&updatedAt,
	); err != nil {
		return projectsdomain.Project{}, fmt.Errorf("find project by id sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *ProjectRepository) Update(ctx context.Context, input projectsdomain.Project) (projectsdomain.Project, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)

	if input.ID == 0 || input.Name == "" {
		return projectsdomain.Project{}, projectsdomain.ErrInvalidProject
	}

	const query = `
UPDATE projects
SET name = ?,
    description = ?,
    type_id = NULLIF(?, 0),
    category_id = NULLIF(?, 0),
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING id, name, description, COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at;
`
	var item projectsdomain.Project
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, input.Name, input.Description, input.TypeID, input.CategoryID, input.ID).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.TypeID,
		&item.CategoryID,
		&createdAt,
		&updatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return projectsdomain.Project{}, err
		}
		return projectsdomain.Project{}, fmt.Errorf("update project sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *ProjectRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM projects WHERE id = ?;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete project sqlite: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted project rows sqlite: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
