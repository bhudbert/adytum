package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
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
    parent_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    applicable_entity_types TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
ALTER TABLE metadata_categories ADD COLUMN IF NOT EXISTS parent_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_metadata_categories_parent ON metadata_categories(parent_id);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure metadata_categories schema: %w", err)
	}
	return nil
}

func parseParentID(parentID *string) int64 {
	if parentID == nil {
		return 0
	}
	val := strings.TrimSpace(*parentID)
	if val == "" || val == "0" {
		return 0
	}
	id, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return 0
	}
	return id
}

func formatParentID(id int64) *string {
	if id <= 0 {
		return nil
	}
	s := strconv.FormatInt(id, 10)
	return &s
}

func (r *MetadataCategoryRepository) List(ctx context.Context) ([]classificationdomain.MetadataCategory, error) {
	const query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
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
		var rawParentID int64
		if err := rows.Scan(&item.ID, &rawParentID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata category: %w", err)
		}
		item.ParentID = formatParentID(rawParentID)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata categories: %w", err)
	}

	return items, nil
}

func normalizeEntityFilter(entityType string) string {
	et := strings.TrimSpace(strings.ToLower(entityType))
	switch et {
	case "tasks", "task":
		return "%task%"
	case "projects", "project":
		return "%project%"
	case "persons", "person":
		return "%person%"
	case "organizations", "organization", "org", "orgs":
		return "%org%"
	case "notes", "note":
		return "%note%"
	case "documents", "document", "doc", "docs":
		return "%doc%"
	case "agendas", "agenda":
		return "%agenda%"
	case "timeblocks", "timeblock":
		return "%timeblock%"
	case "knowledge":
		return "%knowledge%"
	default:
		return "%" + et + "%"
	}
}

func (r *MetadataCategoryRepository) ListForEntity(ctx context.Context, entityType string) ([]classificationdomain.MetadataCategory, error) {
	const query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE applicable_entity_types LIKE $1
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, normalizeEntityFilter(entityType))
	if err != nil {
		return nil, fmt.Errorf("list metadata categories for entity: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataCategory, 0)
	for rows.Next() {
		var item classificationdomain.MetadataCategory
		var rawParentID int64
		if err := rows.Scan(&item.ID, &rawParentID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata category: %w", err)
		}
		item.ParentID = formatParentID(rawParentID)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata categories: %w", err)
	}

	return items, nil
}

func (r *MetadataCategoryRepository) ListByParent(ctx context.Context, parentID int64) ([]classificationdomain.MetadataCategory, error) {
	const query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE ($1 = 0 AND parent_id IS NULL) OR parent_id = $1
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, parentID)
	if err != nil {
		return nil, fmt.Errorf("list metadata categories by parent: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataCategory, 0)
	for rows.Next() {
		var item classificationdomain.MetadataCategory
		var rawParentID int64
		if err := rows.Scan(&item.ID, &rawParentID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata category: %w", err)
		}
		item.ParentID = formatParentID(rawParentID)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata categories: %w", err)
	}

	return items, nil
}

func (r *MetadataCategoryRepository) ListChildren(ctx context.Context, parentID *string, entityType string) ([]classificationdomain.MetadataCategory, error) {
	pID := parseParentID(parentID)
	entityFilter := strings.TrimSpace(entityType)
	var query string
	var args []any

	if pID > 0 {
		if entityFilter != "" {
			query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE parent_id = $1 AND applicable_entity_types LIKE $2
ORDER BY name ASC;
`
			args = []any{pID, normalizeEntityFilter(entityFilter)}
		} else {
			query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE parent_id = $1
ORDER BY name ASC;
`
			args = []any{pID}
		}
	} else {
		if entityFilter != "" {
			query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE parent_id IS NULL AND applicable_entity_types LIKE $1
ORDER BY name ASC;
`
			args = []any{normalizeEntityFilter(entityFilter)}
		} else {
			query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE parent_id IS NULL
ORDER BY name ASC;
`
			args = []any{}
		}
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list metadata categories children: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataCategory, 0)
	for rows.Next() {
		var item classificationdomain.MetadataCategory
		var rawParentID int64
		if err := rows.Scan(&item.ID, &rawParentID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata category: %w", err)
		}
		item.ParentID = formatParentID(rawParentID)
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
INSERT INTO metadata_categories (name, description, applicable_entity_types, parent_id)
VALUES ($1, $2, $3, NULLIF($4, 0))
RETURNING id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataCategory
	var rawParentID int64
	if err := r.db.QueryRowContext(ctx, query, mc.Name, mc.Description, mc.ApplicableEntityTypes, parseParentID(mc.ParentID)).Scan(&item.ID, &rawParentID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return classificationdomain.MetadataCategory{}, fmt.Errorf("create metadata category: %w", err)
	}
	item.ParentID = formatParentID(rawParentID)

	return item, nil
}

func (r *MetadataCategoryRepository) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataCategory, error) {
	const query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE id = $1;
`
	var item classificationdomain.MetadataCategory
	var rawParentID int64
	if err := r.db.QueryRowContext(ctx, query, id).Scan(&item.ID, &rawParentID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return classificationdomain.MetadataCategory{}, err
		}
		return classificationdomain.MetadataCategory{}, fmt.Errorf("find metadata category: %w", err)
	}
	item.ParentID = formatParentID(rawParentID)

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
    parent_id = NULLIF($4, 0),
    updated_at = NOW()
WHERE id = $5
RETURNING id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataCategory
	var rawParentID int64
	if err := r.db.QueryRowContext(ctx, query, mc.Name, mc.Description, mc.ApplicableEntityTypes, parseParentID(mc.ParentID), mc.ID).Scan(&item.ID, &rawParentID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return classificationdomain.MetadataCategory{}, err
		}
		return classificationdomain.MetadataCategory{}, fmt.Errorf("update metadata category: %w", err)
	}
	item.ParentID = formatParentID(rawParentID)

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
