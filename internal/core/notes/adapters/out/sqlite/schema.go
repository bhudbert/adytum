package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

func EnsureNotesSchema(ctx context.Context, db *sql.DB) error {
	// Migration défensive si l'ancienne table knowledge_entries de type INTEGER existe
	var isLegacyTable bool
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
			}
		}
		rows.Close()
	}

	if isLegacyTable {
		_, _ = db.ExecContext(ctx, `
			CREATE TABLE IF NOT EXISTS notes (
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

			INSERT OR IGNORE INTO notes (id, title, category_id, type_id, slug, summary, content_markdown, entry_type, is_published, created_at, updated_at)
			SELECT id, title, category_id, type_id, slug, summary, content_markdown, COALESCE(entry_type, 'SPEC_SHEET'), is_published, created_at, updated_at
			FROM knowledge_entries;

			DROP TABLE IF EXISTS course_structures;
			DROP TABLE IF EXISTS knowledge_links;
			DROP TABLE IF EXISTS entry_property_values;
			DROP TABLE IF EXISTS knowledge_entries;
		`)
	}

	query := `
	CREATE TABLE IF NOT EXISTS notes (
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

	CREATE UNIQUE INDEX IF NOT EXISTS idx_notes_slug ON notes(slug) WHERE slug IS NOT NULL AND slug != '';
	CREATE INDEX IF NOT EXISTS idx_notes_type ON notes(entry_type);
	CREATE INDEX IF NOT EXISTS idx_notes_published ON notes(is_published);
	CREATE INDEX IF NOT EXISTS idx_notes_category ON notes(category_id);
	CREATE INDEX IF NOT EXISTS idx_notes_created_at ON notes(created_at DESC);

	CREATE TABLE IF NOT EXISTS course_structures (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		course_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
		chapter_entry_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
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

	CREATE TABLE IF NOT EXISTS note_property_values (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		note_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
		field_definition_id INTEGER REFERENCES category_field_definitions(id) ON DELETE SET NULL,
		key TEXT NOT NULL,
		value TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT uq_note_property_values_note_key UNIQUE (note_id, key)
	);

	CREATE INDEX IF NOT EXISTS idx_note_property_values_note ON note_property_values(note_id);

	CREATE TABLE IF NOT EXISTS note_links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		source_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
		target_type TEXT NOT NULL DEFAULT 'note',
		target_id INTEGER NOT NULL,
		relation_type TEXT NOT NULL,
		notes TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_note_links_source ON note_links(source_id);
	CREATE INDEX IF NOT EXISTS idx_note_links_target ON note_links(target_type, target_id);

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
		subject_id INTEGER REFERENCES revision_subjects(id) ON DELETE CASCADE,
		book_id TEXT,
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
		return fmt.Errorf("create notes schema sqlite: %w", err)
	}

	_, _ = db.ExecContext(ctx, "ALTER TABLE notes ADD COLUMN type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_notes_type_id ON notes(type_id);")
	_, _ = db.ExecContext(ctx, "ALTER TABLE revision_cards ADD COLUMN subject_id INTEGER REFERENCES revision_subjects(id) ON DELETE CASCADE;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_revision_cards_subject_id ON revision_cards(subject_id);")
	_, _ = db.ExecContext(ctx, "ALTER TABLE revision_cards ADD COLUMN book_id TEXT;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_revision_cards_book_id ON revision_cards(book_id);")
	return nil
}

// EnsureKnowledgeSchema is a backward-compatibility alias for EnsureNotesSchema
func EnsureKnowledgeSchema(ctx context.Context, db *sql.DB) error {
	return EnsureNotesSchema(ctx, db)
}
