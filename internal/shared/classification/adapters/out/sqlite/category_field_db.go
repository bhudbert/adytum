package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	classificationdomain "adytum/internal/shared/classification/domain"
	"adytum/internal/shared/sqlite"
)

type CategoryFieldRepository struct {
	db *sql.DB
}

func NewCategoryFieldRepository(db *sql.DB) *CategoryFieldRepository {
	return &CategoryFieldRepository{db: db}
}

func EnsureCategoryFieldDefinitionSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS category_field_definitions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    category_id INTEGER NOT NULL REFERENCES metadata_categories(id) ON DELETE CASCADE,
    field_key TEXT NOT NULL,
    label TEXT NOT NULL,
    field_type TEXT NOT NULL,
    options TEXT DEFAULT '[]',
    is_required INTEGER NOT NULL DEFAULT 0,
    display_order INTEGER NOT NULL DEFAULT 0,
    key TEXT,
    data_type TEXT DEFAULT 'STRING',
    enum_options TEXT DEFAULT '',
    required INTEGER DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_category_field_key UNIQUE(category_id, field_key)
);

CREATE INDEX IF NOT EXISTS idx_category_field_order ON category_field_definitions(category_id, display_order);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure category_field_definitions schema sqlite: %w", err)
	}
	return nil
}

func (r *CategoryFieldRepository) Create(ctx context.Context, fd *classificationdomain.FieldDefinition) error {
	if err := fd.Validate(); err != nil {
		return fmt.Errorf("repo create field def sqlite: validation: %w", err)
	}

	optionsJSON, err := json.Marshal(fd.Options)
	if err != nil {
		return fmt.Errorf("repo create field def sqlite: marshal options: %w", err)
	}

	const query = `
INSERT INTO category_field_definitions (category_id, field_key, label, field_type, options, is_required, display_order, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, created_at, updated_at;
`
	var createdAt, updatedAt any
	isReqInt := 0
	if fd.IsRequired {
		isReqInt = 1
	}

	err = r.db.QueryRowContext(ctx, query,
		fd.CategoryID,
		fd.FieldKey,
		fd.Label,
		string(fd.FieldType),
		string(optionsJSON),
		isReqInt,
		fd.DisplayOrder,
	).Scan(&fd.ID, &createdAt, &updatedAt)

	if err != nil {
		return fmt.Errorf("repo create field def sqlite: %w", err)
	}

	fd.CreatedAt = sqlite.ParseTime(createdAt)
	fd.UpdatedAt = sqlite.ParseTime(updatedAt)
	return nil
}

func (r *CategoryFieldRepository) Update(ctx context.Context, fd *classificationdomain.FieldDefinition) error {
	if fd.ID <= 0 {
		return fmt.Errorf("repo update field def sqlite: ID is required")
	}
	if err := fd.Validate(); err != nil {
		return fmt.Errorf("repo update field def sqlite: validation: %w", err)
	}

	optionsJSON, err := json.Marshal(fd.Options)
	if err != nil {
		return fmt.Errorf("repo update field def sqlite: marshal options: %w", err)
	}

	const query = `
UPDATE category_field_definitions
SET field_key = ?,
    label = ?,
    field_type = ?,
    options = ?,
    is_required = ?,
    display_order = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING updated_at;
`
	isReqInt := 0
	if fd.IsRequired {
		isReqInt = 1
	}

	var updatedAt any
	err = r.db.QueryRowContext(ctx, query,
		fd.FieldKey,
		fd.Label,
		string(fd.FieldType),
		string(optionsJSON),
		isReqInt,
		fd.DisplayOrder,
		fd.ID,
	).Scan(&updatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return classificationdomain.ErrFieldNotFound
		}
		return fmt.Errorf("repo update field def sqlite: %w", err)
	}

	fd.UpdatedAt = sqlite.ParseTime(updatedAt)
	return nil
}

func (r *CategoryFieldRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM category_field_definitions WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repo delete field def sqlite: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo delete field def sqlite: %w", err)
	}
	if rows == 0 {
		return classificationdomain.ErrFieldNotFound
	}
	return nil
}

func (r *CategoryFieldRepository) FindByID(ctx context.Context, id int64) (*classificationdomain.FieldDefinition, error) {
	const query = `
SELECT id, category_id, field_key, label, field_type, COALESCE(options, '[]'), is_required, display_order, created_at, updated_at
FROM category_field_definitions
WHERE id = ?;
`
	var fd classificationdomain.FieldDefinition
	var rawOptions string
	var isReqInt int
	var createdAt, updatedAt any

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&fd.ID,
		&fd.CategoryID,
		&fd.FieldKey,
		&fd.Label,
		&fd.FieldType,
		&rawOptions,
		&isReqInt,
		&fd.DisplayOrder,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, classificationdomain.ErrFieldNotFound
		}
		return nil, fmt.Errorf("repo find field def by id sqlite: %w", err)
	}

	fd.IsRequired = isReqInt == 1
	fd.CreatedAt = sqlite.ParseTime(createdAt)
	fd.UpdatedAt = sqlite.ParseTime(updatedAt)

	if err := json.Unmarshal([]byte(rawOptions), &fd.Options); err != nil {
		fd.Options = []string{}
	}

	return &fd, nil
}

func (r *CategoryFieldRepository) ListByCategoryID(ctx context.Context, categoryID int64) ([]classificationdomain.FieldDefinition, error) {
	const query = `
SELECT id, category_id, field_key, label, field_type, COALESCE(options, '[]'), is_required, display_order, created_at, updated_at
FROM category_field_definitions
WHERE category_id = ?
ORDER BY display_order ASC, id ASC;
`
	rows, err := r.db.QueryContext(ctx, query, categoryID)
	if err != nil {
		return nil, fmt.Errorf("repo list field defs sqlite: %w", err)
	}
	defer rows.Close()

	var fields []classificationdomain.FieldDefinition
	for rows.Next() {
		var fd classificationdomain.FieldDefinition
		var rawOptions string
		var isReqInt int
		var createdAt, updatedAt any

		err := rows.Scan(
			&fd.ID,
			&fd.CategoryID,
			&fd.FieldKey,
			&fd.Label,
			&fd.FieldType,
			&rawOptions,
			&isReqInt,
			&fd.DisplayOrder,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("repo scan field def sqlite: %w", err)
		}

		fd.IsRequired = isReqInt == 1
		fd.CreatedAt = sqlite.ParseTime(createdAt)
		fd.UpdatedAt = sqlite.ParseTime(updatedAt)

		if err := json.Unmarshal([]byte(rawOptions), &fd.Options); err != nil {
			fd.Options = []string{}
		}

		fields = append(fields, fd)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo iterate field defs sqlite: %w", err)
	}

	return fields, nil
}

func (r *CategoryFieldRepository) Reorder(ctx context.Context, categoryID int64, fieldIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("repo reorder field defs sqlite: begin tx: %w", err)
	}
	defer tx.Rollback()

	const query = `
UPDATE category_field_definitions
SET display_order = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND category_id = ?;
`
	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return fmt.Errorf("repo reorder field defs sqlite: prepare: %w", err)
	}
	defer stmt.Close()

	for order, id := range fieldIDs {
		_, err := stmt.ExecContext(ctx, order, id, categoryID)
		if err != nil {
			return fmt.Errorf("repo reorder field defs sqlite: exec order %d for id %d: %w", order, id, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("repo reorder field defs sqlite: commit: %w", err)
	}
	return nil
}
