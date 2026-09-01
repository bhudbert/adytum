package postgres

import (
	"context"
	"database/sql"
	"fmt"
)

func EnsureKnowledgeSchema(ctx context.Context, db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS knowledge_entries (
		id BIGSERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		category_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
		type_id BIGINT REFERENCES metadata_types(id) ON DELETE SET NULL,
		slug VARCHAR(255),
		summary TEXT NOT NULL DEFAULT '',
		content_markdown TEXT NOT NULL DEFAULT '',
		entry_type VARCHAR(50) NOT NULL DEFAULT 'SPEC_SHEET',
		is_published BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	ALTER TABLE knowledge_entries ADD COLUMN IF NOT EXISTS type_id BIGINT REFERENCES metadata_types(id) ON DELETE SET NULL;
	ALTER TABLE knowledge_entries ADD COLUMN IF NOT EXISTS slug VARCHAR(255);
	ALTER TABLE knowledge_entries ADD COLUMN IF NOT EXISTS content_markdown TEXT NOT NULL DEFAULT '';
	ALTER TABLE knowledge_entries ADD COLUMN IF NOT EXISTS entry_type VARCHAR(50) NOT NULL DEFAULT 'SPEC_SHEET';
	ALTER TABLE knowledge_entries ADD COLUMN IF NOT EXISTS is_published BOOLEAN NOT NULL DEFAULT FALSE;

	CREATE UNIQUE INDEX IF NOT EXISTS idx_knowledge_entries_slug ON knowledge_entries(slug) WHERE slug IS NOT NULL AND slug != '';
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type_id ON knowledge_entries(type_id);
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type ON knowledge_entries(entry_type);
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_published ON knowledge_entries(is_published);
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_category ON knowledge_entries(category_id);
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_created_at ON knowledge_entries(created_at DESC);

	CREATE TABLE IF NOT EXISTS course_structures (
		id BIGSERIAL PRIMARY KEY,
		course_id BIGINT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		chapter_entry_id BIGINT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		section_title VARCHAR(150) NOT NULL DEFAULT '',
		chapter_order INT NOT NULL DEFAULT 0,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		CONSTRAINT uq_course_chapter UNIQUE (course_id, chapter_entry_id)
	);

	CREATE INDEX IF NOT EXISTS idx_course_chapter_order ON course_structures(course_id, chapter_order);

	CREATE TABLE IF NOT EXISTS category_field_definitions (
		id BIGSERIAL PRIMARY KEY,
		category_id BIGINT NOT NULL REFERENCES metadata_categories(id) ON DELETE CASCADE,
		key TEXT NOT NULL,
		label TEXT NOT NULL,
		data_type VARCHAR(32) NOT NULL DEFAULT 'STRING',
		enum_options TEXT NOT NULL DEFAULT '',
		required BOOLEAN NOT NULL DEFAULT FALSE,
		display_order INT NOT NULL DEFAULT 0,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		CONSTRAINT uq_category_field_def_category_key UNIQUE (category_id, key)
	);

	CREATE INDEX IF NOT EXISTS idx_category_field_definitions_category ON category_field_definitions(category_id, display_order);

	CREATE TABLE IF NOT EXISTS entry_property_values (
		id BIGSERIAL PRIMARY KEY,
		entry_id BIGINT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		field_definition_id BIGINT REFERENCES category_field_definitions(id) ON DELETE SET NULL,
		key TEXT NOT NULL,
		value TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		CONSTRAINT uq_entry_property_values_entry_key UNIQUE (entry_id, key)
	);

	CREATE INDEX IF NOT EXISTS idx_entry_property_values_entry ON entry_property_values(entry_id);

	CREATE TABLE IF NOT EXISTS knowledge_links (
		id BIGSERIAL PRIMARY KEY,
		source_id BIGINT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		target_type VARCHAR(64) NOT NULL DEFAULT 'knowledge_entry',
		target_id BIGINT NOT NULL,
		relation_type VARCHAR(64) NOT NULL,
		notes TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_knowledge_links_source ON knowledge_links(source_id);
	CREATE INDEX IF NOT EXISTS idx_knowledge_links_target ON knowledge_links(target_type, target_id);
	`
	_, err := db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("create knowledge schema: %w", err)
	}
	return nil
}
