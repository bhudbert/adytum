package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	classificationdomain "adytum/internal/shared/classification/domain"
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
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    applicable_entity_types TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure metadata_types schema: %w", err)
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
		return nil, fmt.Errorf("list metadata types: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataType, 0)
	for rows.Next() {
		var item classificationdomain.MetadataType
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata type: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata types: %w", err)
	}

	return items, nil
}

func (r *MetadataTypeRepository) ListForEntity(ctx context.Context, entityType string) ([]classificationdomain.MetadataType, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_types
WHERE applicable_entity_types LIKE $1
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, "%"+entityType+"%")
	if err != nil {
		return nil, fmt.Errorf("list metadata types for entity: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataType, 0)
	for rows.Next() {
		var item classificationdomain.MetadataType
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata type: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata types: %w", err)
	}

	return items, nil
}

func (r *MetadataTypeRepository) Create(ctx context.Context, mt classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
	mt.Name = strings.TrimSpace(mt.Name)
	mt.Description = strings.TrimSpace(mt.Description)
	mt.ApplicableEntityTypes = strings.TrimSpace(mt.ApplicableEntityTypes)
	if mt.Name == "" || mt.ApplicableEntityTypes == "" {
		return classificationdomain.MetadataType{}, fmt.Errorf("metadata type name and applicable_entity_types are required")
	}

	const query = `
INSERT INTO metadata_types (name, description, applicable_entity_types)
VALUES ($1, $2, $3)
RETURNING id, name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataType
	if err := r.db.QueryRowContext(ctx, query, mt.Name, mt.Description, mt.ApplicableEntityTypes).Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return classificationdomain.MetadataType{}, fmt.Errorf("create metadata type: %w", err)
	}

	return item, nil
}

func (r *MetadataTypeRepository) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataType, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_types
WHERE id = $1;
`
	var item classificationdomain.MetadataType
	if err := r.db.QueryRowContext(ctx, query, id).Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return classificationdomain.MetadataType{}, err
		}
		return classificationdomain.MetadataType{}, fmt.Errorf("find metadata type: %w", err)
	}

	return item, nil
}

func (r *MetadataTypeRepository) Update(ctx context.Context, mt classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
	mt.Name = strings.TrimSpace(mt.Name)
	mt.Description = strings.TrimSpace(mt.Description)
	mt.ApplicableEntityTypes = strings.TrimSpace(mt.ApplicableEntityTypes)
	if mt.ID == 0 || mt.Name == "" || mt.ApplicableEntityTypes == "" {
		return classificationdomain.MetadataType{}, fmt.Errorf("metadata type id, name and applicable_entity_types are required")
	}

	const query = `
UPDATE metadata_types
SET name = $1,
    description = $2,
    applicable_entity_types = $3,
    updated_at = NOW()
WHERE id = $4
RETURNING id, name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataType
	if err := r.db.QueryRowContext(ctx, query, mt.Name, mt.Description, mt.ApplicableEntityTypes, mt.ID).Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return classificationdomain.MetadataType{}, err
		}
		return classificationdomain.MetadataType{}, fmt.Errorf("update metadata type: %w", err)
	}

	return item, nil
}

func (r *MetadataTypeRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM metadata_types WHERE id = $1;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete metadata type: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted metadata type rows: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
