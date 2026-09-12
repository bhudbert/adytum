package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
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
    parent_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    applicable_entity_types TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_metadata_categories_parent ON metadata_categories(parent_id);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure metadata_categories schema sqlite: %w", err)
	}
	_, _ = db.ExecContext(ctx, "ALTER TABLE metadata_categories ADD COLUMN parent_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_metadata_categories_parent ON metadata_categories(parent_id);")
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
		return nil, fmt.Errorf("list metadata categories sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataCategory, 0)
	for rows.Next() {
		var item classificationdomain.MetadataCategory
		var rawParentID int64
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &rawParentID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata category sqlite: %w", err)
		}
		item.ParentID = formatParentID(rawParentID)
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata categories sqlite: %w", err)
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
WHERE applicable_entity_types LIKE ?
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, normalizeEntityFilter(entityType))
	if err != nil {
		return nil, fmt.Errorf("list metadata categories for entity sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataCategory, 0)
	for rows.Next() {
		var item classificationdomain.MetadataCategory
		var rawParentID int64
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &rawParentID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata category sqlite: %w", err)
		}
		item.ParentID = formatParentID(rawParentID)
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata categories for entity sqlite: %w", err)
	}

	return items, nil
}

func (r *MetadataCategoryRepository) ListByParent(ctx context.Context, parentID int64) ([]classificationdomain.MetadataCategory, error) {
	const query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE (? = 0 AND parent_id IS NULL) OR parent_id = ?
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query, parentID, parentID)
	if err != nil {
		return nil, fmt.Errorf("list metadata categories by parent sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataCategory, 0)
	for rows.Next() {
		var item classificationdomain.MetadataCategory
		var rawParentID int64
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &rawParentID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata category sqlite: %w", err)
		}
		item.ParentID = formatParentID(rawParentID)
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata categories by parent sqlite: %w", err)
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
WHERE parent_id = ? AND applicable_entity_types LIKE ?
ORDER BY name ASC;
`
			args = []any{pID, normalizeEntityFilter(entityFilter)}
		} else {
			query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE parent_id = ?
ORDER BY name ASC;
`
			args = []any{pID}
		}
	} else {
		if entityFilter != "" {
			query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE parent_id IS NULL AND applicable_entity_types LIKE ?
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
		return nil, fmt.Errorf("list metadata categories children sqlite: %w", err)
	}
	defer rows.Close()

	items := make([]classificationdomain.MetadataCategory, 0)
	for rows.Next() {
		var item classificationdomain.MetadataCategory
		var rawParentID int64
		var createdAt, updatedAt any
		if err := rows.Scan(&item.ID, &rawParentID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan metadata category sqlite: %w", err)
		}
		item.ParentID = formatParentID(rawParentID)
		item.CreatedAt = sqlite.ParseTime(createdAt)
		item.UpdatedAt = sqlite.ParseTime(updatedAt)
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate metadata categories children sqlite: %w", err)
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
INSERT INTO metadata_categories (name, description, applicable_entity_types, parent_id, created_at, updated_at)
VALUES (?, ?, ?, NULLIF(?, 0), CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataCategory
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
		return classificationdomain.MetadataCategory{}, fmt.Errorf("create metadata category sqlite: %w", err)
	}

	item.ParentID = formatParentID(rawParentID)
	item.CreatedAt = sqlite.ParseTime(createdAt)
	item.UpdatedAt = sqlite.ParseTime(updatedAt)
	return item, nil
}

func (r *MetadataCategoryRepository) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataCategory, error) {
	const query = `
SELECT id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at
FROM metadata_categories
WHERE id = ?;
`
	var item classificationdomain.MetadataCategory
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
		return classificationdomain.MetadataCategory{}, fmt.Errorf("find metadata category by id sqlite: %w", err)
	}

	item.ParentID = formatParentID(rawParentID)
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
    parent_id = NULLIF(?, 0),
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING id, COALESCE(parent_id, 0), name, description, applicable_entity_types, created_at, updated_at;
`
	var item classificationdomain.MetadataCategory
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
			return classificationdomain.MetadataCategory{}, err
		}
		return classificationdomain.MetadataCategory{}, fmt.Errorf("update metadata category sqlite: %w", err)
	}

	item.ParentID = formatParentID(rawParentID)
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
