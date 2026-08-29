package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	classificationdomain "adytum/internal/shared/classification/domain"
	"adytum/internal/shared/sqlite"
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
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    applicable_entity_types TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure metadata_categories schema sqlite: %w", err)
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
		return nil, fmt.Errorf("list metadata categories sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataCategory, 0)
	for rows.Next() {
		var item classificationdomain.MetadataCategory
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata category sqlite: %w", err)
		}
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata categories sqlite: %w", err)
	}

	return items, nil
}

func (r *MetadataCategoryRepository) ListForEntity(ctx context.Context, entityType string) ([]classificationdomain.MetadataCategory, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE applicable_entity_types LIKE '%' || ? || '%'
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, entityType)
	if err != nil {
		return nil, fmt.Errorf("list metadata categories for entity sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataCategory, 0)
	for rows.Next() {
		var item classificationdomain.MetadataCategory
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata category sqlite: %w", err)
		}
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata categories for entity sqlite: %w", err)
	}

	return items, nil
}

func (r *MetadataCategoryRepository) Create(ctx context.Context, input classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	input.ApplicableEntityTypes = strings.TrimSpace(input.ApplicableEntityTypes)

	if input.Name == "" || input.ApplicableEntityTypes == "" {
		return classificationdomain.MetadataCategory{}, fmt.Errorf("metadata category name and applicable_entity_types are required")
	}

	const query = `
INSERT INTO metadata_categories (name, description, applicable_entity_types, created_at, updated_at)
VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataCategory
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, input.Name, input.Description, input.ApplicableEntityTypes).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.ApplicableEntityTypes,
		&createdAt,
		&updatedAt,
	); err != nil {
		return classificationdomain.MetadataCategory{}, fmt.Errorf("create metadata category sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *MetadataCategoryRepository) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataCategory, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE id = ?;
`
	var item classificationdomain.MetadataCategory
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.ApplicableEntityTypes,
		&createdAt,
		&updatedAt,
	); err != nil {
		return classificationdomain.MetadataCategory{}, fmt.Errorf("find metadata category by id sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *MetadataCategoryRepository) Update(ctx context.Context, input classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	input.ApplicableEntityTypes = strings.TrimSpace(input.ApplicableEntityTypes)

	if input.ID == 0 || input.Name == "" || input.ApplicableEntityTypes == "" {
		return classificationdomain.MetadataCategory{}, fmt.Errorf("metadata category name and applicable_entity_types are required")
	}

	const query = `
UPDATE metadata_categories
SET name = ?,
    description = ?,
    applicable_entity_types = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING id, name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataCategory
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, input.Name, input.Description, input.ApplicableEntityTypes, input.ID).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.ApplicableEntityTypes,
		&createdAt,
		&updatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return classificationdomain.MetadataCategory{}, err
		}
		return classificationdomain.MetadataCategory{}, fmt.Errorf("update metadata category sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *MetadataCategoryRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM metadata_categories WHERE id = ?;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete metadata category sqlite: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted metadata category rows sqlite: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
