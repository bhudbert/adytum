package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	projectsdomain "adytum/internal/core/projects/domain"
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
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    project_id BIGINT REFERENCES projects(id) ON DELETE CASCADE,
	type_id BIGINT REFERENCES metadata_types(id) ON DELETE SET NULL,
	category_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure tasks schema: %w", err)
	}

	const migrate = `
ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS project_id BIGINT REFERENCES projects(id) ON DELETE CASCADE,
	ADD COLUMN IF NOT EXISTS type_id BIGINT REFERENCES metadata_types(id) ON DELETE SET NULL,
	ADD COLUMN IF NOT EXISTS category_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
`
	if _, err := db.ExecContext(ctx, migrate); err != nil {
		return fmt.Errorf("migrate tasks schema: %w", err)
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
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	items := make([]projectsdomain.Task, 0)
	for rows.Next() {
		var item projectsdomain.Task
		if err := rows.Scan(&item.ID, &item.Title, &item.ProjectID, &item.TypeID, &item.CategoryID, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}

	return items, nil
}

func (r *TaskRepository) ListByProject(ctx context.Context, projectID int64) ([]projectsdomain.Task, error) {
	const query = `
SELECT id, title, COALESCE(project_id, 0), COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at
FROM tasks
WHERE project_id = $1
ORDER BY created_at DESC, id DESC;
`
	rows, err := r.db.QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("list tasks by project: %w", err)
	}
	defer rows.Close()

	items := make([]projectsdomain.Task, 0)
	for rows.Next() {
		var item projectsdomain.Task
		if err := rows.Scan(&item.ID, &item.Title, &item.ProjectID, &item.TypeID, &item.CategoryID, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}

	return items, nil
}

func (r *TaskRepository) Create(ctx context.Context, title string, projectID int64) (projectsdomain.Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return projectsdomain.Task{}, projectsdomain.ErrInvalidTitle
	}

	const query = `
INSERT INTO tasks (title, project_id)
VALUES ($1, NULLIF($2, 0))
RETURNING id, title, COALESCE(project_id, 0), COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at;
`
	var item projectsdomain.Task
	if err := r.db.QueryRowContext(ctx, query, title, projectID).Scan(&item.ID, &item.Title, &item.ProjectID, &item.TypeID, &item.CategoryID, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return projectsdomain.Task{}, fmt.Errorf("create task: %w", err)
	}

	return item, nil
}

func (r *TaskRepository) FindByID(ctx context.Context, id int64) (projectsdomain.Task, error) {
	const query = `
SELECT id, title, COALESCE(project_id, 0), COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at
FROM tasks
WHERE id = $1;
`
	var item projectsdomain.Task
	if err := r.db.QueryRowContext(ctx, query, id).Scan(&item.ID, &item.Title, &item.ProjectID, &item.TypeID, &item.CategoryID, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return projectsdomain.Task{}, err
		}
		return projectsdomain.Task{}, fmt.Errorf("find task: %w", err)
	}

	return item, nil
}

func (r *TaskRepository) Update(ctx context.Context, task projectsdomain.Task) (projectsdomain.Task, error) {
	task.Title = strings.TrimSpace(task.Title)
	if task.Title == "" {
		return projectsdomain.Task{}, projectsdomain.ErrInvalidTitle
	}

	const query = `
UPDATE tasks
SET title = $1, project_id = NULLIF($2, 0), type_id = NULLIF($3, 0), category_id = NULLIF($4, 0), updated_at = NOW()
WHERE id = $5
RETURNING id, title, COALESCE(project_id, 0), COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at;
`
	var item projectsdomain.Task
	if err := r.db.QueryRowContext(ctx, query, task.Title, task.ProjectID, task.TypeID, task.CategoryID, task.ID).Scan(&item.ID, &item.Title, &item.ProjectID, &item.TypeID, &item.CategoryID, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return projectsdomain.Task{}, err
		}
		return projectsdomain.Task{}, fmt.Errorf("update task: %w", err)
	}

	return item, nil
}

func (r *TaskRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted task rows: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
