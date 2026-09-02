package sqlite

import (
	"context"
	"database/sql"
	"fmt"
)

func EnsureKnowledgeSchema(ctx context.Context, db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS knowledge_entries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		category_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
		type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL,
		slug TEXT,
		summary TEXT NOT NULL DEFAULT '',
		content_markdown TEXT NOT NULL DEFAULT '',
		entry_type TEXT NOT NULL DEFAULT 'SPEC_SHEET',
		is_published INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE UNIQUE INDEX IF NOT EXISTS idx_knowledge_entries_slug ON knowledge_entries(slug) WHERE slug IS NOT NULL AND slug != '';
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type ON knowledge_entries(entry_type);
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_published ON knowledge_entries(is_published);
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_category ON knowledge_entries(category_id);
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_created_at ON knowledge_entries(created_at DESC);

	CREATE TABLE IF NOT EXISTS course_structures (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		course_id INTEGER NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		chapter_entry_id INTEGER NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		section_title TEXT NOT NULL DEFAULT '',
		chapter_order INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT uq_course_chapter UNIQUE (course_id, chapter_entry_id)
	);

	CREATE INDEX IF NOT EXISTS idx_course_chapter_order ON course_structures(course_id, chapter_order);

	CREATE TABLE IF NOT EXISTS category_field_definitions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		category_id INTEGER NOT NULL REFERENCES metadata_categories(id) ON DELETE CASCADE,
		field_key TEXT NOT NULL DEFAULT '',
		label TEXT NOT NULL DEFAULT '',
		field_type TEXT NOT NULL DEFAULT 'STRING',
		options TEXT DEFAULT '[]',
		is_required INTEGER NOT NULL DEFAULT 0,
		display_order INTEGER NOT NULL DEFAULT 0,
		key TEXT,
		data_type TEXT NOT NULL DEFAULT 'STRING',
		enum_options TEXT NOT NULL DEFAULT '',
		required INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT uq_category_field_def_category_key UNIQUE (category_id, key)
	);

	CREATE INDEX IF NOT EXISTS idx_category_field_definitions_category ON category_field_definitions(category_id, display_order);

	CREATE TABLE IF NOT EXISTS entry_property_values (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		entry_id INTEGER NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		field_definition_id INTEGER REFERENCES category_field_definitions(id) ON DELETE SET NULL,
		key TEXT NOT NULL,
		value TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT uq_entry_property_values_entry_key UNIQUE (entry_id, key)
	);

	CREATE INDEX IF NOT EXISTS idx_entry_property_values_entry ON entry_property_values(entry_id);

	CREATE TABLE IF NOT EXISTS knowledge_links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		source_id INTEGER NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		target_type TEXT NOT NULL DEFAULT 'knowledge_entry',
		target_id INTEGER NOT NULL,
		relation_type TEXT NOT NULL,
		notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_knowledge_links_source ON knowledge_links(source_id);
	CREATE INDEX IF NOT EXISTS idx_knowledge_links_target ON knowledge_links(target_type, target_id);

	CREATE TABLE IF NOT EXISTS revision_subjects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		color TEXT NOT NULL DEFAULT '#4f46e5',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		deleted_at DATETIME NULL
	);

	CREATE INDEX IF NOT EXISTS idx_revision_subjects_deleted_at ON revision_subjects(deleted_at);
	CREATE INDEX IF NOT EXISTS idx_revision_subjects_created_at ON revision_subjects(created_at DESC);

	CREATE TABLE IF NOT EXISTS revision_cards (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		subject_id INTEGER NOT NULL REFERENCES revision_subjects(id) ON DELETE CASCADE,
		title TEXT NOT NULL,
		format TEXT NOT NULL DEFAULT 'TWO_STEPS',
		step1_content TEXT NOT NULL DEFAULT '',
		step2_content TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		deleted_at DATETIME NULL
	);

	CREATE INDEX IF NOT EXISTS idx_revision_cards_subject_id ON revision_cards(subject_id);
	CREATE INDEX IF NOT EXISTS idx_revision_cards_deleted_at ON revision_cards(deleted_at);
	CREATE INDEX IF NOT EXISTS idx_revision_cards_created_at ON revision_cards(created_at DESC);
	`
	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("create knowledge schema sqlite: %w", err)
	}

	_, _ = db.ExecContext(ctx, "ALTER TABLE knowledge_entries ADD COLUMN type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type_id ON knowledge_entries(type_id);")
	_, _ = db.ExecContext(ctx, "ALTER TABLE revision_cards ADD COLUMN subject_id INTEGER REFERENCES revision_subjects(id) ON DELETE CASCADE;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_revision_cards_subject_id ON revision_cards(subject_id);")
	return nil
}
