package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	classificationdomain "adytum/internal/shared/classification/domain"
	"adytum/internal/shared/sqlite"
)

type MetadataTypeRepository struct {
	db *sql.DB
}

func NewMetadataTypeRepository(db *sql.DB) *MetadataTypeRepository {
	return &MetadataTypeRepository{db: db}
}

func EnsureMetadataTypeSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS metadata_types (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    applicable_entity_types TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure metadata_types schema sqlite: %w", err)
	}
	return nil
}

func (r *MetadataTypeRepository) List(ctx context.Context) ([]classificationdomain.MetadataType, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_types
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list metadata types sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataType, 0)
	for rows.Next() {
		var item classificationdomain.MetadataType
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata type sqlite: %w", err)
		}
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata types sqlite: %w", err)
	}

	return items, nil
}

func (r *MetadataTypeRepository) ListForEntity(ctx context.Context, entityType string) ([]classificationdomain.MetadataType, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_types
WHERE applicable_entity_types LIKE '%' || ? || '%'
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, entityType)
	if err != nil {
		return nil, fmt.Errorf("list metadata types for entity sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataType, 0)
	for rows.Next() {
		var item classificationdomain.MetadataType
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata type sqlite: %w", err)
		}
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata types for entity sqlite: %w", err)
	}

	return items, nil
}

func (r *MetadataTypeRepository) Create(ctx context.Context, input classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	input.ApplicableEntityTypes = strings.TrimSpace(input.ApplicableEntityTypes)

	if input.Name == "" || input.ApplicableEntityTypes == "" {
		return classificationdomain.MetadataType{}, fmt.Errorf("metadata type name and applicable_entity_types are required")
	}

	const query = `
INSERT INTO metadata_types (name, description, applicable_entity_types, created_at, updated_at)
VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataType
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, input.Name, input.Description, input.ApplicableEntityTypes).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.ApplicableEntityTypes,
		&createdAt,
		&updatedAt,
	); err != nil {
		return classificationdomain.MetadataType{}, fmt.Errorf("create metadata type sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *MetadataTypeRepository) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataType, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_types
WHERE id = ?;
`
	var item classificationdomain.MetadataType
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.ApplicableEntityTypes,
		&createdAt,
		&updatedAt,
	); err != nil {
		return classificationdomain.MetadataType{}, fmt.Errorf("find metadata type by id sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *MetadataTypeRepository) Update(ctx context.Context, input classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	input.ApplicableEntityTypes = strings.TrimSpace(input.ApplicableEntityTypes)

	if input.ID == 0 || input.Name == "" || input.ApplicableEntityTypes == "" {
		return classificationdomain.MetadataType{}, fmt.Errorf("metadata type name and applicable_entity_types are required")
	}

	const query = `
UPDATE metadata_types
SET name = ?,
    description = ?,
    applicable_entity_types = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING id, name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataType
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
			return classificationdomain.MetadataType{}, err
		}
		return classificationdomain.MetadataType{}, fmt.Errorf("update metadata type sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *MetadataTypeRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM metadata_types WHERE id = ?;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete metadata type sqlite: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted metadata type rows sqlite: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
