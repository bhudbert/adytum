package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"adytum/internal/core/knowledge/domain"
)

type CategoryFieldDefinitionRepository struct {
	db *sql.DB
}

func NewCategoryFieldDefinitionRepository(db *sql.DB) *CategoryFieldDefinitionRepository {
	return &CategoryFieldDefinitionRepository{db: db}
}

func (r *CategoryFieldDefinitionRepository) ListByCategoryID(ctx context.Context, categoryID int64) ([]domain.CategoryFieldDefinition, error) {
	query := `
		SELECT id, category_id, key, label, data_type, enum_options, required, display_order, created_at, updated_at
		FROM category_field_definitions
		WHERE category_id = $1
		ORDER BY display_order ASC, id ASC
	`
	rows, err := r.db.QueryContext(ctx, query, categoryID)
	if err != nil {
		return nil, fmt.Errorf("repo category field def list: %w", err)
	}
	defer rows.Close()

	var defs []domain.CategoryFieldDefinition
	for rows.Next() {
		var fd domain.CategoryFieldDefinition
		if err := rows.Scan(
			&fd.ID,
			&fd.CategoryID,
			&fd.Key,
			&fd.Label,
			&fd.DataType,
			&fd.EnumOptions,
			&fd.Required,
			&fd.DisplayOrder,
			&fd.CreatedAt,
			&fd.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("repo category field def scan: %w", err)
		}
		defs = append(defs, fd)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo category field def rows: %w", err)
	}
	return defs, nil
}

func (r *CategoryFieldDefinitionRepository) GetByID(ctx context.Context, id int64) (*domain.CategoryFieldDefinition, error) {
	query := `
		SELECT id, category_id, key, label, data_type, enum_options, required, display_order, created_at, updated_at
		FROM category_field_definitions
		WHERE id = $1
	`
	fd := &domain.CategoryFieldDefinition{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&fd.ID,
		&fd.CategoryID,
		&fd.Key,
		&fd.Label,
		&fd.DataType,
		&fd.EnumOptions,
		&fd.Required,
		&fd.DisplayOrder,
		&fd.CreatedAt,
		&fd.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repo category field def get: not found: %w", sql.ErrNoRows)
		}
		return nil, fmt.Errorf("repo category field def get: %w", err)
	}
	return fd, nil
}

func (r *CategoryFieldDefinitionRepository) GetByCategoryAndKey(ctx context.Context, categoryID int64, key string) (*domain.CategoryFieldDefinition, error) {
	query := `
		SELECT id, category_id, key, label, data_type, enum_options, required, display_order, created_at, updated_at
		FROM category_field_definitions
		WHERE category_id = $1 AND key = $2
	`
	fd := &domain.CategoryFieldDefinition{}
	err := r.db.QueryRowContext(ctx, query, categoryID, strings.TrimSpace(key)).Scan(
		&fd.ID,
		&fd.CategoryID,
		&fd.Key,
		&fd.Label,
		&fd.DataType,
		&fd.EnumOptions,
		&fd.Required,
		&fd.DisplayOrder,
		&fd.CreatedAt,
		&fd.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repo category field def get by key: not found: %w", sql.ErrNoRows)
		}
		return nil, fmt.Errorf("repo category field def get by key: %w", err)
	}
	return fd, nil
}

func (r *CategoryFieldDefinitionRepository) Save(ctx context.Context, fd *domain.CategoryFieldDefinition) error {
	fd.Key = strings.TrimSpace(fd.Key)
	fd.Label = strings.TrimSpace(fd.Label)
	if fd.Key == "" {
		return fmt.Errorf("repo category field def save: key is required")
	}
	if fd.Label == "" {
		fd.Label = fd.Key
	}
	if !fd.DataType.IsValid() {
		fd.DataType = domain.DataTypeString
	}

	query := `
		INSERT INTO category_field_definitions (category_id, key, label, data_type, enum_options, required, display_order, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		ON CONFLICT (category_id, key) DO UPDATE
		SET label = EXCLUDED.label,
		    data_type = EXCLUDED.data_type,
		    enum_options = EXCLUDED.enum_options,
		    required = EXCLUDED.required,
		    display_order = EXCLUDED.display_order,
		    updated_at = NOW()
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRowContext(ctx, query, fd.CategoryID, fd.Key, fd.Label, string(fd.DataType), fd.EnumOptions, fd.Required, fd.DisplayOrder).
		Scan(&fd.ID, &fd.CreatedAt, &fd.UpdatedAt)
	if err != nil {
		return fmt.Errorf("repo category field def save: %w", err)
	}
	return nil
}

func (r *CategoryFieldDefinitionRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM category_field_definitions WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repo category field def delete: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo category field def delete rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("repo category field def delete: not found: %w", sql.ErrNoRows)
	}
	return nil
}

func (r *CategoryFieldDefinitionRepository) DeleteByCategoryID(ctx context.Context, categoryID int64) error {
	query := `DELETE FROM category_field_definitions WHERE category_id = $1`
	_, err := r.db.ExecContext(ctx, query, categoryID)
	if err != nil {
		return fmt.Errorf("repo category field def delete by category: %w", err)
	}
	return nil
}
