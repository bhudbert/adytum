package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	classificationdomain "adytum/internal/shared/classification/domain"
)

type MetadataCategoryRepository struct {
	db *sql.DB
}

func NewMetadataCategoryRepository(db *sql.DB) *MetadataCategoryRepository {
	return &MetadataCategoryRepository{db: db}
}

func EnsureMetadataCategorySchema(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS metadata_categories (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    applicable_entity_types TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure metadata_categories schema: %w", err)
	}
	return nil
}

func (r *MetadataCategoryRepository) List(ctx context.Context) ([]classificationdomain.MetadataCategory, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list metadata categories: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataCategory, 0)
	for rows.Next() {
		var item classificationdomain.MetadataCategory
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata category: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata categories: %w", err)
	}

	return items, nil
}

func (r *MetadataCategoryRepository) ListForEntity(ctx context.Context, entityType string) ([]classificationdomain.MetadataCategory, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE applicable_entity_types LIKE $1
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, "%"+entityType+"%")
	if err != nil {
		return nil, fmt.Errorf("list metadata categories for entity: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataCategory, 0)
	for rows.Next() {
		var item classificationdomain.MetadataCategory
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata category: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata categories: %w", err)
	}

	return items, nil
}

func (r *MetadataCategoryRepository) Create(ctx context.Context, mc classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error) {
	mc.Name = strings.TrimSpace(mc.Name)
	mc.Description = strings.TrimSpace(mc.Description)
	mc.ApplicableEntityTypes = strings.TrimSpace(mc.ApplicableEntityTypes)
	if mc.Name == "" || mc.ApplicableEntityTypes == "" {
		return classificationdomain.MetadataCategory{}, fmt.Errorf("metadata category name and applicable_entity_types are required")
	}

	const query = `
INSERT INTO metadata_categories (name, description, applicable_entity_types)
VALUES ($1, $2, $3)
RETURNING id, name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataCategory
	if err := r.db.QueryRowContext(ctx, query, mc.Name, mc.Description, mc.ApplicableEntityTypes).Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return classificationdomain.MetadataCategory{}, fmt.Errorf("create metadata category: %w", err)
	}

	return item, nil
}

func (r *MetadataCategoryRepository) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataCategory, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE id = $1;
`
	var item classificationdomain.MetadataCategory
	if err := r.db.QueryRowContext(ctx, query, id).Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return classificationdomain.MetadataCategory{}, err
		}
		return classificationdomain.MetadataCategory{}, fmt.Errorf("find metadata category: %w", err)
	}

	return item, nil
}

func (r *MetadataCategoryRepository) Update(ctx context.Context, mc classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error) {
	mc.Name = strings.TrimSpace(mc.Name)
	mc.Description = strings.TrimSpace(mc.Description)
	mc.ApplicableEntityTypes = strings.TrimSpace(mc.ApplicableEntityTypes)
	if mc.ID == 0 || mc.Name == "" || mc.ApplicableEntityTypes == "" {
		return classificationdomain.MetadataCategory{}, fmt.Errorf("metadata category id, name and applicable_entity_types are required")
	}

	const query = `
UPDATE metadata_categories
SET name = $1,
    description = $2,
    applicable_entity_types = $3,
    updated_at = NOW()
WHERE id = $4
RETURNING id, name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataCategory
	if err := r.db.QueryRowContext(ctx, query, mc.Name, mc.Description, mc.ApplicableEntityTypes, mc.ID).Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return classificationdomain.MetadataCategory{}, err
		}
		return classificationdomain.MetadataCategory{}, fmt.Errorf("update metadata category: %w", err)
	}

	return item, nil
}

func (r *MetadataCategoryRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM metadata_categories WHERE id = $1;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete metadata category: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted metadata category rows: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
