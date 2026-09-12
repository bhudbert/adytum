package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	classificationdomain "adytum/internal/shared/classification/domain"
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
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    applicable_entity_types TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS entity_tag_associations (
    entity_type VARCHAR(64) NOT NULL,
    entity_id BIGINT NOT NULL,
    tag_id BIGINT NOT NULL REFERENCES metadata_tags(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (entity_type, entity_id, tag_id)
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure metadata_tags schema: %w", err)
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
		return nil, fmt.Errorf("list metadata tags: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataTag, 0)
	for rows.Next() {
		var item classificationdomain.MetadataTag
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata tag: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata tags: %w", err)
	}

	return items, nil
}

func (r *MetadataTagRepository) ListForEntity(ctx context.Context, entityType string) ([]classificationdomain.MetadataTag, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_tags
WHERE applicable_entity_types LIKE $1
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, normalizeEntityFilter(entityType))
	if err != nil {
		return nil, fmt.Errorf("list metadata tags for entity: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataTag, 0)
	for rows.Next() {
		var item classificationdomain.MetadataTag
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata tag: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata tags: %w", err)
	}

	return items, nil
}

func (r *MetadataTagRepository) Create(ctx context.Context, mt classificationdomain.MetadataTag) (classificationdomain.MetadataTag, error) {
	mt.Name = strings.TrimSpace(mt.Name)
	mt.Description = strings.TrimSpace(mt.Description)
	mt.ApplicableEntityTypes = strings.TrimSpace(mt.ApplicableEntityTypes)
	if mt.Name == "" || mt.ApplicableEntityTypes == "" {
		return classificationdomain.MetadataTag{}, fmt.Errorf("metadata tag name and applicable_entity_types are required")
	}

	const query = `
INSERT INTO metadata_tags (name, description, applicable_entity_types)
VALUES ($1, $2, $3)
RETURNING id, name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataTag
	if err := r.db.QueryRowContext(ctx, query, mt.Name, mt.Description, mt.ApplicableEntityTypes).Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return classificationdomain.MetadataTag{}, fmt.Errorf("create metadata tag: %w", err)
	}

	return item, nil
}

func (r *MetadataTagRepository) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataTag, error) {
	const query = `
SELECT id, name, description, applicable_entity_types, created_at, updated_at
FROM metadata_tags
WHERE id = $1;
`
	var item classificationdomain.MetadataTag
	if err := r.db.QueryRowContext(ctx, query, id).Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return classificationdomain.MetadataTag{}, err
		}
		return classificationdomain.MetadataTag{}, fmt.Errorf("find metadata tag: %w", err)
	}

	return item, nil
}

func (r *MetadataTagRepository) Update(ctx context.Context, mt classificationdomain.MetadataTag) (classificationdomain.MetadataTag, error) {
	mt.Name = strings.TrimSpace(mt.Name)
	mt.Description = strings.TrimSpace(mt.Description)
	mt.ApplicableEntityTypes = strings.TrimSpace(mt.ApplicableEntityTypes)
	if mt.ID == 0 || mt.Name == "" || mt.ApplicableEntityTypes == "" {
		return classificationdomain.MetadataTag{}, fmt.Errorf("metadata tag id, name and applicable_entity_types are required")
	}

	const query = `
UPDATE metadata_tags
SET name = $1,
    description = $2,
    applicable_entity_types = $3,
    updated_at = NOW()
WHERE id = $4
RETURNING id, name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataTag
	if err := r.db.QueryRowContext(ctx, query, mt.Name, mt.Description, mt.ApplicableEntityTypes, mt.ID).Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return classificationdomain.MetadataTag{}, err
		}
		return classificationdomain.MetadataTag{}, fmt.Errorf("update metadata tag: %w", err)
	}

	return item, nil
}

func (r *MetadataTagRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM metadata_tags WHERE id = $1;`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete metadata tag: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count deleted metadata tag rows: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *MetadataTagRepository) AddTagToEntity(ctx context.Context, entityType string, entityID, tagID int64) error {
	const query = `
INSERT INTO entity_tag_associations (entity_type, entity_id, tag_id)
VALUES ($1, $2, $3)
ON CONFLICT (entity_type, entity_id, tag_id) DO NOTHING;
`
	if _, err := r.db.ExecContext(ctx, query, entityType, entityID, tagID); err != nil {
		return fmt.Errorf("add tag to entity: %w", err)
	}
	return nil
}

func (r *MetadataTagRepository) RemoveTagFromEntity(ctx context.Context, entityType string, entityID, tagID int64) error {
	const query = `
DELETE FROM entity_tag_associations
WHERE entity_type = $1 AND entity_id = $2 AND tag_id = $3;
`
	result, err := r.db.ExecContext(ctx, query, entityType, entityID, tagID)
	if err != nil {
		return fmt.Errorf("remove tag from entity: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count removed tags: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *MetadataTagRepository) FindEntityTags(ctx context.Context, entityType string, entityID int64) ([]classificationdomain.MetadataTag, error) {
	const query = `
SELECT mt.id, mt.name, mt.description, mt.applicable_entity_types, mt.created_at, mt.updated_at
FROM metadata_tags mt
INNER JOIN entity_tag_associations eta ON mt.id = eta.tag_id
WHERE eta.entity_type = $1 AND eta.entity_id = $2
ORDER BY mt.name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, entityType, entityID)
	if err != nil {
		return nil, fmt.Errorf("find entity tags: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataTag, 0)
	for rows.Next() {
		var item classificationdomain.MetadataTag
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan tag: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate entity tags: %w", err)
	}

	return items, nil
}

func (r *MetadataTagRepository) FindEntitiesWithTag(ctx context.Context, entityType string, tagID int64) ([]int64, error) {
	const query = `
SELECT entity_id
FROM entity_tag_associations
WHERE entity_type = $1 AND tag_id = $2
ORDER BY entity_id;
`
	rows, err := r.db.QueryContext(ctx, query, entityType, tagID)
	if err != nil {
		return nil, fmt.Errorf("find entities with tag: %w", err)
	}
	defer rows.Close()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan entity id: %w", err)
		}
		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate entity ids: %w", err)
	}

	return ids, nil
}
