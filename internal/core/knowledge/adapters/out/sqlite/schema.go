package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

func EnsureKnowledgeSchema(ctx context.Context, db *sql.DB) error {
	// Migration défensive si l'ancienne table knowledge_entries de type INTEGER existe
	var isLegacyTable bool
	var hasTypeID, hasStatus bool
	if rows, err := db.QueryContext(ctx, "PRAGMA table_info(knowledge_entries)"); err == nil {
		for rows.Next() {
			var cid int
			var name, typeStr string
			var notNull, pk int
			var dfltValue sql.NullString
			if err := rows.Scan(&cid, &name, &typeStr, &notNull, &dfltValue, &pk); err == nil {
				if name == "id" && strings.ToUpper(typeStr) == "INTEGER" {
					isLegacyTable = true
				}
				if name == "type_id" {
					hasTypeID = true
				}
				if name == "status" {
					hasStatus = true
				}
			}
		}
		rows.Close()
	}

	if isLegacyTable {
		_, _ = db.ExecContext(ctx, "DROP TABLE IF EXISTS knowledge_entries;")
	} else {
		if !hasTypeID {
			_, _ = db.ExecContext(ctx, "ALTER TABLE knowledge_entries ADD COLUMN type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL;")
		}
		if !hasStatus {
			_, _ = db.ExecContext(ctx, "ALTER TABLE knowledge_entries ADD COLUMN status TEXT NOT NULL DEFAULT 'DRAFT';")
		}
	}

	var hasHierarchyParentID bool
	if rows, err := db.QueryContext(ctx, "PRAGMA table_info(knowledge_hierarchies)"); err == nil {
		for rows.Next() {
			var cid int
			var name, typeStr string
			var notNull, pk int
			var dfltValue sql.NullString
			if err := rows.Scan(&cid, &name, &typeStr, &notNull, &dfltValue, &pk); err == nil {
				if name == "parent_id" {
					hasHierarchyParentID = true
				}
			}
		}
		rows.Close()
	}
	if !hasHierarchyParentID {
		_, _ = db.ExecContext(ctx, "ALTER TABLE knowledge_hierarchies ADD COLUMN parent_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE;")
	}

	query := `
	CREATE TABLE IF NOT EXISTS knowledge_entries (
		id TEXT PRIMARY KEY,
		category_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
		type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL,
		status TEXT NOT NULL DEFAULT 'DRAFT',
		title TEXT NOT NULL,
		slug TEXT,
		summary TEXT NOT NULL DEFAULT '',
		content_markdown TEXT NOT NULL DEFAULT '',
		entry_type TEXT NOT NULL DEFAULT 'PAGE',
		is_published INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		deleted_at DATETIME
	);

	CREATE INDEX IF NOT EXISTS idx_ke_category ON knowledge_entries(category_id);
	CREATE INDEX IF NOT EXISTS idx_ke_type ON knowledge_entries(entry_type);
	CREATE INDEX IF NOT EXISTS idx_ke_type_id ON knowledge_entries(type_id);
	CREATE INDEX IF NOT EXISTS idx_ke_status ON knowledge_entries(status);
	CREATE INDEX IF NOT EXISTS idx_ke_slug ON knowledge_entries(slug);
	CREATE INDEX IF NOT EXISTS idx_ke_deleted ON knowledge_entries(deleted_at);

	CREATE TABLE IF NOT EXISTS knowledge_entry_tags (
		entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		tag_id INTEGER NOT NULL REFERENCES metadata_tags(id) ON DELETE CASCADE,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (entry_id, tag_id)
	);

	CREATE INDEX IF NOT EXISTS idx_ket_tag_id ON knowledge_entry_tags(tag_id);

	CREATE TABLE IF NOT EXISTS knowledge_hierarchies (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		parent_entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		parent_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		child_entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		display_order INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT uq_knowledge_hierarchy UNIQUE (parent_entry_id, child_entry_id)
	);

	CREATE INDEX IF NOT EXISTS idx_kh_parent_order ON knowledge_hierarchies(parent_entry_id, display_order);
	CREATE INDEX IF NOT EXISTS idx_kh_course_parent_order ON knowledge_hierarchies(parent_entry_id, parent_id, display_order);
	CREATE INDEX IF NOT EXISTS idx_kh_child ON knowledge_hierarchies(child_entry_id);
	`
	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("ensure knowledge schema sqlite: %w", err)
	}
	return nil
}
