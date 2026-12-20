package postgres

import (
	"context"
	"database/sql"
	"fmt"
)

func EnsureNotesSchema(ctx context.Context, db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS notes (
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

	CREATE UNIQUE INDEX IF NOT EXISTS idx_notes_slug ON notes(slug) WHERE slug IS NOT NULL AND slug != '';
	CREATE INDEX IF NOT EXISTS idx_notes_type_id ON notes(type_id);
	CREATE INDEX IF NOT EXISTS idx_notes_type ON notes(entry_type);
	CREATE INDEX IF NOT EXISTS idx_notes_published ON notes(is_published);
	CREATE INDEX IF NOT EXISTS idx_notes_category ON notes(category_id);
	CREATE INDEX IF NOT EXISTS idx_notes_created_at ON notes(created_at DESC);

	-- Migration automatique des données depuis l'ancienne table knowledge_entries si présente
	DO $$
	DECLARE
		has_legacy boolean;
		has_type boolean;
		has_content boolean;
		has_slug boolean;
	BEGIN
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns 
			WHERE table_name = 'knowledge_entries' AND column_name = 'id' AND data_type IN ('bigint', 'integer')
		) INTO has_legacy;

		IF has_legacy THEN
			SELECT EXISTS (
				SELECT 1 FROM information_schema.columns 
				WHERE table_name = 'knowledge_entries' AND column_name = 'type_id'
			) INTO has_type;

			SELECT EXISTS (
				SELECT 1 FROM information_schema.columns 
				WHERE table_name = 'knowledge_entries' AND column_name = 'content_markdown'
			) INTO has_content;

			SELECT EXISTS (
				SELECT 1 FROM information_schema.columns 
				WHERE table_name = 'knowledge_entries' AND column_name = 'slug'
			) INTO has_slug;

			EXECUTE format('
				INSERT INTO notes (id, title, category_id, type_id, slug, summary, content_markdown, entry_type, is_published, created_at, updated_at)
				SELECT id, title, category_id, %s, %s, summary, %s, ''SPEC_SHEET'', FALSE, created_at, updated_at
				FROM knowledge_entries
				ON CONFLICT (id) DO NOTHING',
				CASE WHEN has_type THEN 'type_id' ELSE 'NULL::bigint' END,
				CASE WHEN has_slug THEN 'slug' ELSE 'NULL::varchar' END,
				CASE WHEN has_content THEN 'content_markdown' ELSE '''''' END
			);

			PERFORM setval(pg_get_serial_sequence('notes', 'id'), COALESCE((SELECT max(id) FROM notes), 1));
		END IF;
	END $$;

	CREATE TABLE IF NOT EXISTS course_structures (
		id BIGSERIAL PRIMARY KEY,
		course_id BIGINT NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
		chapter_entry_id BIGINT NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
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

	ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS field_key VARCHAR(50);
	ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS key TEXT;
	ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS data_type VARCHAR(32) NOT NULL DEFAULT 'STRING';
	ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS field_type VARCHAR(20) NOT NULL DEFAULT 'STRING';
	ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS enum_options TEXT NOT NULL DEFAULT '';
	ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS options JSONB DEFAULT '[]'::jsonb;
	ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS required BOOLEAN NOT NULL DEFAULT FALSE;
	ALTER TABLE category_field_definitions ADD COLUMN IF NOT EXISTS is_required BOOLEAN NOT NULL DEFAULT FALSE;

	DO $$
	BEGIN
		IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'category_field_definitions' AND column_name = 'field_type') THEN
			UPDATE category_field_definitions SET data_type = field_type WHERE (data_type IS NULL OR data_type = 'STRING') AND field_type != '';
		END IF;
		IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'category_field_definitions' AND column_name = 'is_required') THEN
			UPDATE category_field_definitions SET required = is_required WHERE required = FALSE AND is_required = TRUE;
		END IF;
		IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'category_field_definitions' AND column_name = 'field_key') THEN
			UPDATE category_field_definitions SET key = field_key WHERE (key IS NULL OR key = '') AND field_key != '';
		END IF;
	END $$;

	CREATE INDEX IF NOT EXISTS idx_category_field_definitions_category ON category_field_definitions(category_id, display_order);

	CREATE TABLE IF NOT EXISTS note_property_values (
		id BIGSERIAL PRIMARY KEY,
		note_id BIGINT NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
		field_definition_id BIGINT REFERENCES category_field_definitions(id) ON DELETE SET NULL,
		key TEXT NOT NULL,
		value TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		CONSTRAINT uq_note_property_values_note_key UNIQUE (note_id, key)
	);

	CREATE INDEX IF NOT EXISTS idx_note_property_values_note ON note_property_values(note_id);

	-- Migration des propriétés d'entrée existantes si table entry_property_values présente
	DO $$
	BEGIN
		IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'entry_property_values') THEN
			EXECUTE 'INSERT INTO note_property_values (id, note_id, field_definition_id, key, value, created_at, updated_at)
			         SELECT id, entry_id, field_definition_id, key, value, created_at, updated_at
			         FROM entry_property_values
			         ON CONFLICT (note_id, key) DO NOTHING';

			PERFORM setval(pg_get_serial_sequence('note_property_values', 'id'), COALESCE((SELECT max(id) FROM note_property_values), 1));
		END IF;
	END $$;

	CREATE TABLE IF NOT EXISTS note_links (
		id BIGSERIAL PRIMARY KEY,
		source_id BIGINT NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
		target_type VARCHAR(64) NOT NULL DEFAULT 'note',
		target_id BIGINT NOT NULL,
		relation_type VARCHAR(64) NOT NULL,
		notes TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_note_links_source ON note_links(source_id);
	CREATE INDEX IF NOT EXISTS idx_note_links_target ON note_links(target_type, target_id);

	-- Migration des liens existants et nettoyage de l'ancienne table knowledge_entries
	DO $$
	BEGIN
		IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'knowledge_links') THEN
			EXECUTE 'INSERT INTO note_links (id, source_id, target_type, target_id, relation_type, notes, created_at)
			         SELECT id, source_id, target_type, target_id, relation_type, notes, created_at
			         FROM knowledge_links
			         ON CONFLICT (id) DO NOTHING';

			PERFORM setval(pg_get_serial_sequence('note_links', 'id'), COALESCE((SELECT max(id) FROM note_links), 1));
		END IF;

		IF EXISTS (
			SELECT 1 FROM information_schema.columns 
			WHERE table_name = 'knowledge_entries' AND column_name = 'id' AND data_type IN ('bigint', 'integer')
		) THEN
			EXECUTE 'DROP TABLE IF EXISTS course_structures CASCADE';
			EXECUTE 'DROP TABLE IF EXISTS knowledge_links CASCADE';
			EXECUTE 'DROP TABLE IF EXISTS entry_property_values CASCADE';
			EXECUTE 'DROP TABLE IF EXISTS knowledge_entries CASCADE';
		END IF;
	END $$;

	CREATE TABLE IF NOT EXISTS revision_subjects (
		id BIGSERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		color VARCHAR(32) NOT NULL DEFAULT '#4f46e5',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		deleted_at TIMESTAMPTZ NULL
	);

	CREATE INDEX IF NOT EXISTS idx_revision_subjects_deleted_at ON revision_subjects(deleted_at);
	CREATE INDEX IF NOT EXISTS idx_revision_subjects_created_at ON revision_subjects(created_at DESC);

	CREATE TABLE IF NOT EXISTS revision_cards (
		id BIGSERIAL PRIMARY KEY,
		subject_id BIGINT REFERENCES revision_subjects(id) ON DELETE CASCADE,
		book_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		title TEXT NOT NULL,
		format VARCHAR(20) NOT NULL DEFAULT 'TWO_STEPS',
		step1_content TEXT NOT NULL DEFAULT '',
		step2_content TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		deleted_at TIMESTAMPTZ NULL
	);

	CREATE INDEX IF NOT EXISTS idx_revision_cards_subject_id ON revision_cards(subject_id);
	CREATE INDEX IF NOT EXISTS idx_revision_cards_deleted_at ON revision_cards(deleted_at);
	CREATE INDEX IF NOT EXISTS idx_revision_cards_created_at ON revision_cards(created_at DESC);
	`
	// Migration défensive si revision_cards préexistait sans subject_id
	defensiveMigration := `
	DO $$
	BEGIN
		IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'revision_cards')
		   AND NOT EXISTS (
			SELECT 1 FROM information_schema.columns 
			WHERE table_name = 'revision_cards' AND column_name = 'subject_id'
		) THEN
			INSERT INTO revision_subjects (title, description, color, created_at, updated_at)
			SELECT 'Général', 'Sujet par défaut', '#4f46e5', NOW(), NOW()
			WHERE NOT EXISTS (SELECT 1 FROM revision_subjects);

			ALTER TABLE revision_cards ADD COLUMN subject_id BIGINT REFERENCES revision_subjects(id) ON DELETE CASCADE;
			UPDATE revision_cards SET subject_id = (SELECT id FROM revision_subjects ORDER BY id ASC LIMIT 1) WHERE subject_id IS NULL;
			ALTER TABLE revision_cards ALTER COLUMN subject_id SET NOT NULL;
		END IF;
		IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'revision_cards') THEN
			IF NOT EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name = 'revision_cards' AND column_name = 'book_id'
			) THEN
				ALTER TABLE revision_cards ADD COLUMN book_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE;
			END IF;
			ALTER TABLE revision_cards ALTER COLUMN subject_id DROP NOT NULL;
		END IF;
	END $$;
	CREATE INDEX IF NOT EXISTS idx_revision_cards_book_id ON revision_cards(book_id);
	`
	_, _ = db.ExecContext(ctx, defensiveMigration)

	_, err := db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("create notes schema: %w", err)
	}
	return nil
}

// EnsureKnowledgeSchema is a backward-compatibility alias for EnsureNotesSchema
func EnsureKnowledgeSchema(ctx context.Context, db *sql.DB) error {
	return EnsureNotesSchema(ctx, db)
}
