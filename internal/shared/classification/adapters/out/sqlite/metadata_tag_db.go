package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	classificationdomain "adytum/internal/shared/classification/domain"
	"adytum/internal/shared/sqlite"
)

type MetadataTagRepository struct {
	db *sql.DB
}

func NewMetadataTagRepository(db *sql.DB) *MetadataTagRepository {
	return &MetadataTagRepository{db: db}
}

func EnsureMetadataTagSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS metadata_tags (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    applicable_entity_types TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS entity_tag_associations (
    entity_type TEXT NOT NULL,
    entity_id INTEGER NOT NULL,
    tag_id INTEGER NOT NULL REFERENCES metadata_tags(id) ON DELETE CASCADE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (entity_type, entity_id, tag_id)
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure metadata_tags schema sqlite: %w", err)
	}
	return nil
}

func (r *MetadataTagRepository) List(ctx context.Context) ([]classificationdomain.MetadataTag, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_tags
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list metadata tags sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataTag, 0)
	for rows.Next() {
		var item classificationdomain.MetadataTag
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata tag sqlite: %w", err)
		}
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata tags sqlite: %w", err)
	}

	return items, nil
}

func (r *MetadataTagRepository) ListForEntity(ctx context.Context, entityType string) ([]classificationdomain.MetadataTag, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_tags
WHERE applicable_entity_types LIKE ?
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, normalizeEntityFilter(entityType))
	if err != nil {
		return nil, fmt.Errorf("list metadata tags for entity sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataTag, 0)
	for rows.Next() {
		var item classificationdomain.MetadataTag
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata tag sqlite: %w", err)
		}
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata tags for entity sqlite: %w", err)
	}

	return items, nil
}

func (r *MetadataTagRepository) Create(ctx context.Context, input classificationdomain.MetadataTag) (classificationdomain.MetadataTag, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	input.ApplicableEntityTypes = strings.TrimSpace(input.ApplicableEntityTypes)

	if input.Name == "" || input.ApplicableEntityTypes == "" {
		return classificationdomain.MetadataTag{}, fmt.Errorf("metadata tag name and applicable_entity_types are required")
	}

	const query = `
INSERT INTO metadata_tags (name, description, applicable_entity_types, created_at, updated_at)
VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataTag
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, input.Name, input.Description, input.ApplicableEntityTypes).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.ApplicableEntityTypes,
		&createdAt,
		&updatedAt,
	); err != nil {
		return classificationdomain.MetadataTag{}, fmt.Errorf("create metadata tag sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *MetadataTagRepository) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataTag, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_tags
WHERE id = ?;
`
	var item classificationdomain.MetadataTag
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.ApplicableEntityTypes,
		&createdAt,
		&updatedAt,
	); err != nil {
		return classificationdomain.MetadataTag{}, fmt.Errorf("find metadata tag by id sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *MetadataTagRepository) Update(ctx context.Context, input classificationdomain.MetadataTag) (classificationdomain.MetadataTag, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	input.ApplicableEntityTypes = strings.TrimSpace(input.ApplicableEntityTypes)

	if input.ID == 0 || input.Name == "" || input.ApplicableEntityTypes == "" {
		return classificationdomain.MetadataTag{}, fmt.Errorf("metadata tag name and applicable_entity_types are required")
	}

	const query = `
UPDATE metadata_tags
SET name = ?,
    description = ?,
    applicable_entity_types = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING id, name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataTag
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
			return classificationdomain.MetadataTag{}, err
		}
		return classificationdomain.MetadataTag{}, fmt.Errorf("update metadata tag sqlite: %w", err)
	}

	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *MetadataTagRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM metadata_tags WHERE id = ?;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete metadata tag sqlite: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted metadata tag rows sqlite: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *MetadataTagRepository) AddTagToEntity(ctx context.Context, entityType string, entityID, tagID int64) error {
	const query = `
INSERT INTO entity_tag_associations (entity_type, entity_id, tag_id, created_at)
VALUES (?, ?, ?, CURRENT_TIMESTAMP)
ON CONFLICT (entity_type, entity_id, tag_id) DO NOTHING;
`
	if _, err := r.db.ExecContext(ctx, query, entityType, entityID, tagID); err != nil {
		return fmt.Errorf("add tag to entity sqlite: %w", err)
	}
	return nil
}

func (r *MetadataTagRepository) RemoveTagFromEntity(ctx context.Context, entityType string, entityID, tagID int64) error {
	const query = `
DELETE FROM entity_tag_associations
WHERE entity_type = ? AND entity_id = ? AND tag_id = ?;
`
	if _, err := r.db.ExecContext(ctx, query, entityType, entityID, tagID); err != nil {
		return fmt.Errorf("remove tag from entity sqlite: %w", err)
	}
	return nil
}

func (r *MetadataTagRepository) FindEntityTags(ctx context.Context, entityType string, entityID int64) ([]classificationdomain.MetadataTag, error) {
	const query = `
SELECT t.id, t.name, t.description, t.applicable_entity_types, t.created_at, t.updated_at
FROM metadata_tags t
JOIN entity_tag_associations eta ON t.id = eta.tag_id
WHERE eta.entity_type = ? AND eta.entity_id = ?
ORDER BY t.name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, entityType, entityID)
	if err != nil {
		return nil, fmt.Errorf("find entity tags sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataTag, 0)
	for rows.Next() {
		var item classificationdomain.MetadataTag
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan entity tag sqlite: %w", err)
		}
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate entity tags sqlite: %w", err)
	}

	return items, nil
}

func (r *MetadataTagRepository) FindEntitiesWithTag(ctx context.Context, entityType string, tagID int64) ([]int64, error) {
	const query = `
SELECT entity_id
FROM entity_tag_associations
WHERE entity_type = ? AND tag_id = ?
ORDER BY entity_id ASC;
`
	rows, err := r.db.QueryContext(ctx, query, entityType, tagID)
	if err != nil {
		return nil, fmt.Errorf("find entities with tag sqlite: %w", err)
	}
	defer rows.Close()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan entity id sqlite: %w", err)
		}
		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate entity ids sqlite: %w", err)
	}

	return ids, nil
}
