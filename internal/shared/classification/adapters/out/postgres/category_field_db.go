package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	classificationdomain "adytum/internal/shared/classification/domain"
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
    id BIGSERIAL PRIMARY KEY,
    category_id BIGINT NOT NULL REFERENCES metadata_categories(id) ON DELETE CASCADE,
    field_key VARCHAR(50) NOT NULL,
    label VARCHAR(100) NOT NULL,
    field_type VARCHAR(20) NOT NULL,
    options JSONB DEFAULT '[]'::jsonb,
    is_required BOOLEAN NOT NULL DEFAULT FALSE,
    display_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_category_field_key UNIQUE(category_id, field_key)
);

CREATE INDEX IF NOT EXISTS idx_category_field_order ON category_field_definitions(category_id, display_order);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure category_field_definitions schema: %w", err)
	}
	return nil
}

func (r *CategoryFieldRepository) Create(ctx context.Context, fd *classificationdomain.FieldDefinition) error {
	if err := fd.Validate(); err != nil {
		return fmt.Errorf("repo create field def: validation: %w", err)
	}

	optionsJSON, err := json.Marshal(fd.Options)
	if err != nil {
		return fmt.Errorf("repo create field def: marshal options: %w", err)
	}

	const query = `
INSERT INTO category_field_definitions (category_id, field_key, label, field_type, options, is_required, display_order, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
RETURNING id, created_at, updated_at;
`
	err = r.db.QueryRowContext(ctx, query,
		fd.CategoryID,
		fd.FieldKey,
		fd.Label,
		string(fd.FieldType),
		optionsJSON,
		fd.IsRequired,
		fd.DisplayOrder,
	).Scan(&fd.ID, &fd.CreatedAt, &fd.UpdatedAt)

	if err != nil {
		return fmt.Errorf("repo create field def: %w", err)
	}
	return nil
}

func (r *CategoryFieldRepository) Update(ctx context.Context, fd *classificationdomain.FieldDefinition) error {
	if fd.ID <= 0 {
		return fmt.Errorf("repo update field def: ID is required")
	}
	if err := fd.Validate(); err != nil {
		return fmt.Errorf("repo update field def: validation: %w", err)
	}

	optionsJSON, err := json.Marshal(fd.Options)
	if err != nil {
		return fmt.Errorf("repo update field def: marshal options: %w", err)
	}

	const query = `
UPDATE category_field_definitions
SET field_key = $1,
    label = $2,
    field_type = $3,
    options = $4,
    is_required = $5,
    display_order = $6,
    updated_at = NOW()
WHERE id = $7
RETURNING updated_at;
`
	err = r.db.QueryRowContext(ctx, query,
		fd.FieldKey,
		fd.Label,
		string(fd.FieldType),
		optionsJSON,
		fd.IsRequired,
		fd.DisplayOrder,
		fd.ID,
	).Scan(&fd.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return classificationdomain.ErrFieldNotFound
		}
		return fmt.Errorf("repo update field def: %w", err)
	}
	return nil
}

func (r *CategoryFieldRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM category_field_definitions WHERE id = $1;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repo delete field def: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo delete field def: %w", err)
	}
	if rows == 0 {
		return classificationdomain.ErrFieldNotFound
	}
	return nil
}

func (r *CategoryFieldRepository) FindByID(ctx context.Context, id int64) (*classificationdomain.FieldDefinition, error) {
	const query = `
SELECT id, category_id, field_key, label, field_type, COALESCE(options, '[]'::jsonb), is_required, display_order, created_at, updated_at
FROM category_field_definitions
WHERE id = $1;
`
	fd := &classificationdomain.FieldDefinition{}
	var optionsRaw []byte
	var fieldType string

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&fd.ID,
		&fd.CategoryID,
		&fd.FieldKey,
		&fd.Label,
		&fieldType,
		&optionsRaw,
		&fd.IsRequired,
		&fd.DisplayOrder,
		&fd.CreatedAt,
		&fd.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, classificationdomain.ErrFieldNotFound
		}
		return nil, fmt.Errorf("repo find field def by id: %w", err)
	}

	fd.FieldType = classificationdomain.FieldType(fieldType)
	if len(optionsRaw) > 0 {
		_ = json.Unmarshal(optionsRaw, &fd.Options)
	}
	if fd.Options == nil {
		fd.Options = []string{}
	}

	return fd, nil
}

func (r *CategoryFieldRepository) ListByCategoryID(ctx context.Context, categoryID int64) ([]classificationdomain.FieldDefinition, error) {
	const query = `
SELECT id, category_id, field_key, label, field_type, COALESCE(options, '[]'::jsonb), is_required, display_order, created_at, updated_at
FROM category_field_definitions
WHERE category_id = $1
ORDER BY display_order ASC, id ASC;
`
	rows, err := r.db.QueryContext(ctx, query, categoryID)
	if err != nil {
		return nil, fmt.Errorf("repo list field defs: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.FieldDefinition, 0)
	for rows.Next() {
		var fd classificationdomain.FieldDefinition
		var optionsRaw []byte
		var fieldType string

		if err := rows.Scan(
			&fd.ID,
			&fd.CategoryID,
			&fd.FieldKey,
			&fd.Label,
			&fieldType,
			&optionsRaw,
			&fd.IsRequired,
			&fd.DisplayOrder,
			&fd.CreatedAt,
			&fd.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("repo scan field def: %w", err)
		}

		fd.FieldType = classificationdomain.FieldType(fieldType)
		if len(optionsRaw) > 0 {
			_ = json.Unmarshal(optionsRaw, &fd.Options)
		}
		if fd.Options == nil {
			fd.Options = []string{}
		}

		items = append(items, fd)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo iterate field defs: %w", err)
	}

	return items, nil
}

func (r *CategoryFieldRepository) Reorder(ctx context.Context, categoryID int64, fieldIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("repo reorder field defs: begin tx: %w", err)
	}
	defer tx.Rollback()

	const query = `UPDATE category_field_definitions SET display_order = $1, updated_at = NOW() WHERE id = $2 AND category_id = $3;`
	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return fmt.Errorf("repo reorder field defs: prepare stmt: %w", err)
	}
	defer stmt.Close()

	for order, id := range fieldIDs {
		if _, err := stmt.ExecContext(ctx, order+1, id, categoryID); err != nil {
			return fmt.Errorf("repo reorder field defs: exec update id=%d: %w", id, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("repo reorder field defs: commit: %w", err)
	}
	return nil
}
