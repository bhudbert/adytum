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
    parent_id INTEGER REFERENCES metadata_types(id) ON DELETE CASCADE,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    applicable_entity_types TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_metadata_types_parent ON metadata_types(parent_id);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure metadata_types schema sqlite: %w", err)
	}
	_, _ = db.ExecContext(ctx, "ALTER TABLE metadata_types ADD COLUMN parent_id INTEGER REFERENCES metadata_types(id) ON DELETE CASCADE;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_metadata_types_parent ON metadata_types(parent_id);")
	return nil
}

func (r *MetadataTypeRepository) List(ctx context.Context) ([]classificationdomain.MetadataType, error) {
	const query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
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
		var rawParentID int64
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &rawParentID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata type sqlite: %w", err)
		}
		item.ParentID = formatParentID(rawParentID)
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
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_types
WHERE applicable_entity_types LIKE ?
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, normalizeEntityFilter(entityType))
	if err != nil {
		return nil, fmt.Errorf("list metadata types for entity sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataType, 0)
	for rows.Next() {
		var item classificationdomain.MetadataType
		var rawParentID int64
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &rawParentID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata type sqlite: %w", err)
		}
		item.ParentID = formatParentID(rawParentID)
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata types for entity sqlite: %w", err)
	}

	return items, nil
}

func (r *MetadataTypeRepository) ListChildren(ctx context.Context, parentID *string, entityType string) ([]classificationdomain.MetadataType, error) {
	pID := parseParentID(parentID)
	entityFilter := strings.TrimSpace(entityType)
	var query string
	var args []any

	if pID > 0 {
		if entityFilter != "" {
			query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_types
WHERE parent_id = ? AND applicable_entity_types LIKE ?
ORDER BY name ASC;
`
			args = []any{pID, normalizeEntityFilter(entityFilter)}
		} else {
			query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_types
WHERE parent_id = ?
ORDER BY name ASC;
`
			args = []any{pID}
		}
	} else {
		if entityFilter != "" {
			query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_types
WHERE parent_id IS NULL AND applicable_entity_types LIKE ?
ORDER BY name ASC;
`
			args = []any{normalizeEntityFilter(entityFilter)}
		} else {
			query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_types
WHERE parent_id IS NULL
ORDER BY name ASC;
`
			args = []any{}
		}
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list metadata types children sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataType, 0)
	for rows.Next() {
		var item classificationdomain.MetadataType
		var rawParentID int64
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &rawParentID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata type sqlite: %w", err)
		}
		item.ParentID = formatParentID(rawParentID)
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata types children sqlite: %w", err)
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
INSERT INTO metadata_types (name, description, applicable_entity_types, parent_id, created_at, updated_at)
VALUES (?, ?, ?, NULLIF(?, 0), CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataType
	var rawParentID int64
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, input.Name, input.Description, input.ApplicableEntityTypes, parseParentID(input.ParentID)).Scan(
		&item.ID,
		&rawParentID,
		&item.Name,
		&item.Description,
		&item.ApplicableEntityTypes,
		&createdAt,
		&updatedAt,
	); err != nil {
		return classificationdomain.MetadataType{}, fmt.Errorf("create metadata type sqlite: %w", err)
	}

	item.ParentID = formatParentID(rawParentID)
	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *MetadataTypeRepository) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataType, error) {
	const query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_types
WHERE id = ?;
`
	var item classificationdomain.MetadataType
	var rawParentID int64
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&rawParentID,
		&item.Name,
		&item.Description,
		&item.ApplicableEntityTypes,
		&createdAt,
		&updatedAt,
	); err != nil {
		return classificationdomain.MetadataType{}, fmt.Errorf("find metadata type by id sqlite: %w", err)
	}

	item.ParentID = formatParentID(rawParentID)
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
    parent_id = NULLIF(?, 0),
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataType
	var rawParentID int64
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, input.Name, input.Description, input.ApplicableEntityTypes, parseParentID(input.ParentID), input.ID).Scan(
		&item.ID,
		&rawParentID,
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

	item.ParentID = formatParentID(rawParentID)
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
