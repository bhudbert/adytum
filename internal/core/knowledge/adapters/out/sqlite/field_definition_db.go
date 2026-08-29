package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"adytum/internal/core/knowledge/domain"
	"adytum/internal/shared/sqlite"
)

type CategoryFieldDefinitionRepository struct {
	db *sql.DB
}

func NewCategoryFieldDefinitionRepository(db *sql.DB) *CategoryFieldDefinitionRepository {
	return &CategoryFieldDefinitionRepository{db: db}
}

func (r *CategoryFieldDefinitionRepository) ListByCategoryID(ctx context.Context, categoryID int64) ([]domain.CategoryFieldDefinition, error) {
	const query = `
		SELECT id, category_id, COALESCE(key, field_key), label, COALESCE(data_type, field_type),
		       COALESCE(enum_options, ''), COALESCE(required, is_required, 0), display_order, created_at, updated_at
		FROM category_field_definitions
		WHERE category_id = ?
		ORDER BY display_order ASC, id ASC;
	`
	rows, err := r.db.QueryContext(ctx, query, categoryID)
	if err != nil {
		return nil, fmt.Errorf("repo category field def list sqlite: %w", err)
	}
	defer rows.Close()

	var defs []domain.CategoryFieldDefinition
	for rows.Next() {
		var fd domain.CategoryFieldDefinition
		var reqInt int
		var createdAt, updatedAt any
		if err := rows.Scan(
			&fd.ID,
			&fd.CategoryID,
			&fd.Key,
			&fd.Label,
			&fd.DataType,
			&fd.EnumOptions,
			&reqInt,
			&fd.DisplayOrder,
			&createdAt,
			&updatedAt,
		); err != nil {
			return nil, fmt.Errorf("repo category field def scan sqlite: %w", err)
		}
		fd.Required = reqInt == 1
		fd.CreatedAt = sqlite.ParseTime(createdAt)
		fd.UpdatedAt = sqlite.ParseTime(updatedAt)
		defs = append(defs, fd)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo category field def rows sqlite: %w", err)
	}
	return defs, nil
}

func (r *CategoryFieldDefinitionRepository) GetByID(ctx context.Context, id int64) (*domain.CategoryFieldDefinition, error) {
	const query = `
		SELECT id, category_id, COALESCE(key, field_key), label, COALESCE(data_type, field_type),
		       COALESCE(enum_options, ''), COALESCE(required, is_required, 0), display_order, created_at, updated_at
		FROM category_field_definitions
		WHERE id = ?;
	`
	fd := &domain.CategoryFieldDefinition{}
	var reqInt int
	var createdAt, updatedAt any
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&fd.ID,
		&fd.CategoryID,
		&fd.Key,
		&fd.Label,
		&fd.DataType,
		&fd.EnumOptions,
		&reqInt,
		&fd.DisplayOrder,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repo category field def get sqlite: not found: %w", sql.ErrNoRows)
		}
		return nil, fmt.Errorf("repo category field def get sqlite: %w", err)
	}
	fd.Required = reqInt == 1
	fd.CreatedAt = sqlite.ParseTime(createdAt)
	fd.UpdatedAt = sqlite.ParseTime(updatedAt)
	return fd, nil
}

func (r *CategoryFieldDefinitionRepository) GetByCategoryAndKey(ctx context.Context, categoryID int64, key string) (*domain.CategoryFieldDefinition, error) {
	const query = `
		SELECT id, category_id, COALESCE(key, field_key), label, COALESCE(data_type, field_type),
		       COALESCE(enum_options, ''), COALESCE(required, is_required, 0), display_order, created_at, updated_at
		FROM category_field_definitions
		WHERE category_id = ? AND (key = ? OR field_key = ?);
	`
	cleanKey := strings.TrimSpace(key)
	fd := &domain.CategoryFieldDefinition{}
	var reqInt int
	var createdAt, updatedAt any
	err := r.db.QueryRowContext(ctx, query, categoryID, cleanKey, cleanKey).Scan(
		&fd.ID,
		&fd.CategoryID,
		&fd.Key,
		&fd.Label,
		&fd.DataType,
		&fd.EnumOptions,
		&reqInt,
		&fd.DisplayOrder,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repo category field def get by key sqlite: not found: %w", sql.ErrNoRows)
		}
		return nil, fmt.Errorf("repo category field def get by key sqlite: %w", err)
	}
	fd.Required = reqInt == 1
	fd.CreatedAt = sqlite.ParseTime(createdAt)
	fd.UpdatedAt = sqlite.ParseTime(updatedAt)
	return fd, nil
}

func (r *CategoryFieldDefinitionRepository) Save(ctx context.Context, fd *domain.CategoryFieldDefinition) error {
	fd.Key = strings.TrimSpace(fd.Key)
	fd.Label = strings.TrimSpace(fd.Label)
	if fd.Key == "" {
		return fmt.Errorf("repo category field def save sqlite: key is required")
	}
	if fd.Label == "" {
		fd.Label = fd.Key
	}
	if !fd.DataType.IsValid() {
		fd.DataType = domain.DataTypeString
	}

	reqInt := 0
	if fd.Required {
		reqInt = 1
	}

	const query = `
		INSERT INTO category_field_definitions (category_id, key, field_key, label, data_type, field_type, enum_options, required, is_required, display_order, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (category_id, key) DO UPDATE
		SET label = excluded.label,
		    data_type = excluded.data_type,
		    field_type = excluded.field_type,
		    enum_options = excluded.enum_options,
		    required = excluded.required,
		    is_required = excluded.is_required,
		    display_order = excluded.display_order,
		    updated_at = CURRENT_TIMESTAMP
		RETURNING id, created_at, updated_at;
	`
	var createdAt, updatedAt any
	err := r.db.QueryRowContext(ctx, query,
		fd.CategoryID, fd.Key, fd.Key, fd.Label, string(fd.DataType), string(fd.DataType),
		fd.EnumOptions, reqInt, reqInt, fd.DisplayOrder,
	).Scan(&fd.ID, &createdAt, &updatedAt)
	if err != nil {
		return fmt.Errorf("repo category field def save sqlite: %w", err)
	}

	fd.CreatedAt = sqlite.ParseTime(createdAt)
	fd.UpdatedAt = sqlite.ParseTime(updatedAt)
	return nil
}

func (r *CategoryFieldDefinitionRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM category_field_definitions WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repo category field def delete sqlite: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo category field def delete rows sqlite: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("repo category field def delete sqlite: not found: %w", sql.ErrNoRows)
	}
	return nil
}

func (r *CategoryFieldDefinitionRepository) DeleteByCategoryID(ctx context.Context, categoryID int64) error {
	const query = `DELETE FROM category_field_definitions WHERE category_id = ?;`
	_, err := r.db.ExecContext(ctx, query, categoryID)
	if err != nil {
		return fmt.Errorf("repo category field def delete by category sqlite: %w", err)
	}
	return nil
}
