package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	projectsdomain "adytum/internal/core/projects/domain"
	"adytum/internal/shared/sqlite"
)

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func EnsureTaskSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    project_id INTEGER REFERENCES projects(id) ON DELETE CASCADE,
    type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL,
    category_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure tasks schema sqlite: %w", err)
	}
	return nil
}

func (r *TaskRepository) List(ctx context.Context) ([]projectsdomain.Task, error) {
	const query = `
SELECT id, title, COALESCE(project_id, 0), COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at
FROM tasks
ORDER BY created_at DESC, id DESC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list tasks sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]projectsdomain.Task, 0)
	for rows.Next() {
		var item projectsdomain.Task
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &item.Title, &item.ProjectID, &item.TypeID, &item.CategoryID, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan task sqlite: %w", err)
		}
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks sqlite: %w", err)
	}

	return items, nil
}

func (r *TaskRepository) ListByProject(ctx context.Context, projectID int64) ([]projectsdomain.Task, error) {
	const query = `
SELECT id, title, COALESCE(project_id, 0), COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at
FROM tasks
WHERE project_id = ?
ORDER BY created_at DESC, id DESC;
`
	rows, err := r.db.QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("list tasks by project sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]projectsdomain.Task, 0)
	for rows.Next() {
		var item projectsdomain.Task
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &item.Title, &item.ProjectID, &item.TypeID, &item.CategoryID, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan task sqlite: %w", err)
		}
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks by project sqlite: %w", err)
	}

	return items, nil
}

func (r *TaskRepository) Create(ctx context.Context, title string, projectID int64) (projectsdomain.Task, error) {
	title = strings.TrimSpace(title)

	if title == "" {
		return projectsdomain.Task{}, projectsdomain.ErrInvalidTitle
	}

	const query = `
INSERT INTO tasks (title, project_id, created_at, updated_at)
VALUES (?, NULLIF(?, 0), CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, title, COALESCE(project_id, 0), COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at;
`
	var item projectsdomain.Task
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, title, projectID).Scan(
		&item.ID,
		&item.Title,
		&item.ProjectID,
		&item.TypeID,
		&item.CategoryID,
		&createdAt,
		&updatedAt,
	); err != nil {
		return projectsdomain.Task{}, fmt.Errorf("create task sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *TaskRepository) FindByID(ctx context.Context, id int64) (projectsdomain.Task, error) {
	const query = `
SELECT id, title, COALESCE(project_id, 0), COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at
FROM tasks
WHERE id = ?;
`
	var item projectsdomain.Task
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.Title,
		&item.ProjectID,
		&item.TypeID,
		&item.CategoryID,
		&createdAt,
		&updatedAt,
	); err != nil {
		return projectsdomain.Task{}, fmt.Errorf("find task by id sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *TaskRepository) Update(ctx context.Context, input projectsdomain.Task) (projectsdomain.Task, error) {
	input.Title = strings.TrimSpace(input.Title)

	if input.ID == 0 || input.Title == "" {
		return projectsdomain.Task{}, projectsdomain.ErrInvalidTitle
	}

	const query = `
UPDATE tasks
SET title = ?,
    project_id = NULLIF(?, 0),
    type_id = NULLIF(?, 0),
    category_id = NULLIF(?, 0),
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING id, title, COALESCE(project_id, 0), COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at;
`
	var item projectsdomain.Task
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, input.Title, input.ProjectID, input.TypeID, input.CategoryID, input.ID).Scan(
		&item.ID,
		&item.Title,
		&item.ProjectID,
		&item.TypeID,
		&item.CategoryID,
		&createdAt,
		&updatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return projectsdomain.Task{}, err
		}
		return projectsdomain.Task{}, fmt.Errorf("update task sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *TaskRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = ?;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete task sqlite: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted task rows sqlite: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
