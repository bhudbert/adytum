package postgres

import (
	"context"
	"database/sql"
	"fmt"
)

func EnsureKnowledgeSchema(ctx context.Context, db *sql.DB) error {
	query := `
	-- Nettoyage de l'ancienne table legacy si présente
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
			IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'notes') THEN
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
			END IF;

			EXECUTE 'DROP TABLE IF EXISTS course_structures CASCADE';
			EXECUTE 'DROP TABLE IF EXISTS knowledge_links CASCADE';
			EXECUTE 'DROP TABLE IF EXISTS entry_property_values CASCADE';
			EXECUTE 'DROP TABLE IF EXISTS knowledge_entries CASCADE';
		END IF;

		IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'knowledge_entries')
		   AND NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'knowledge_entries' AND column_name = 'deleted_at') THEN
			ALTER TABLE knowledge_entries ADD COLUMN deleted_at TIMESTAMPTZ;
		END IF;

		IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'knowledge_entries') THEN
			IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'knowledge_entries' AND column_name = 'type_id') THEN
				ALTER TABLE knowledge_entries ADD COLUMN type_id BIGINT REFERENCES metadata_types(id) ON DELETE SET NULL;
			END IF;
			IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'knowledge_entries' AND column_name = 'status') THEN
				ALTER TABLE knowledge_entries ADD COLUMN status VARCHAR(32) NOT NULL DEFAULT 'DRAFT';
			END IF;
		END IF;

		IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'knowledge_hierarchies') THEN
			IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'knowledge_hierarchies' AND column_name = 'parent_id') THEN
				ALTER TABLE knowledge_hierarchies ADD COLUMN parent_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE;
			END IF;
		END IF;
	END $$;

	CREATE TABLE IF NOT EXISTS knowledge_domains (
		id TEXT PRIMARY KEY,
		parent_id TEXT REFERENCES knowledge_domains(id) ON DELETE SET NULL,
		title TEXT NOT NULL,
		slug VARCHAR(255) NOT NULL DEFAULT '',
		description TEXT NOT NULL DEFAULT '',
		color VARCHAR(32) NOT NULL DEFAULT '#4f46e5',
		icon VARCHAR(32) NOT NULL DEFAULT '',
		icon_tone VARCHAR(16) NOT NULL DEFAULT 'light',
		display_order INT NOT NULL DEFAULT 0,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		deleted_at TIMESTAMPTZ
	);

	DO $$
	BEGIN
		IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'knowledge_domains' AND column_name = 'parent_id') THEN
			ALTER TABLE knowledge_domains ADD COLUMN parent_id TEXT REFERENCES knowledge_domains(id) ON DELETE SET NULL;
		END IF;
		IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'knowledge_domains' AND column_name = 'icon') THEN
			ALTER TABLE knowledge_domains ADD COLUMN icon VARCHAR(32) NOT NULL DEFAULT '';
		END IF;
		IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'knowledge_domains' AND column_name = 'icon_tone') THEN
			ALTER TABLE knowledge_domains ADD COLUMN icon_tone VARCHAR(16) NOT NULL DEFAULT 'light';
		END IF;
		IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'knowledge_entries') THEN
			IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'knowledge_entries' AND column_name = 'display_order') THEN
				ALTER TABLE knowledge_entries ADD COLUMN display_order INT NOT NULL DEFAULT 0;
			END IF;
		END IF;
	END $$;

	CREATE INDEX IF NOT EXISTS idx_knowledge_domains_parent ON knowledge_domains(parent_id);
	CREATE INDEX IF NOT EXISTS idx_knowledge_domains_order ON knowledge_domains(display_order, title);
	CREATE INDEX IF NOT EXISTS idx_knowledge_domains_deleted_at ON knowledge_domains(deleted_at);

	CREATE TABLE IF NOT EXISTS knowledge_entries (
		id TEXT PRIMARY KEY,
		category_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
		domain_id TEXT REFERENCES knowledge_domains(id) ON DELETE SET NULL,
		type_id BIGINT REFERENCES metadata_types(id) ON DELETE SET NULL,
		status VARCHAR(32) NOT NULL DEFAULT 'DRAFT',
		title TEXT NOT NULL,
		slug VARCHAR(255),
		summary TEXT NOT NULL DEFAULT '',
		content_markdown TEXT NOT NULL DEFAULT '',
		entry_type VARCHAR(32) NOT NULL DEFAULT 'PAGE',
		is_published BOOLEAN NOT NULL DEFAULT FALSE,
		display_order INT NOT NULL DEFAULT 0,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		deleted_at TIMESTAMPTZ
	);

	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_category ON knowledge_entries(category_id);
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type ON knowledge_entries(entry_type);
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type_id ON knowledge_entries(type_id);
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_status ON knowledge_entries(status);
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_slug ON knowledge_entries(slug);
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_deleted_at ON knowledge_entries(deleted_at);

	CREATE TABLE IF NOT EXISTS knowledge_entry_tags (
		entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		tag_id BIGINT NOT NULL REFERENCES metadata_tags(id) ON DELETE CASCADE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		PRIMARY KEY (entry_id, tag_id)
	);

	CREATE INDEX IF NOT EXISTS idx_knowledge_entry_tags_tag_id ON knowledge_entry_tags(tag_id);

	CREATE TABLE IF NOT EXISTS knowledge_hierarchies (
		id BIGSERIAL PRIMARY KEY,
		parent_entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		parent_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		child_entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
		display_order INT NOT NULL DEFAULT 0,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		CONSTRAINT uq_knowledge_hierarchy UNIQUE (parent_entry_id, child_entry_id)
	);

	CREATE INDEX IF NOT EXISTS idx_knowledge_hierarchies_parent_order ON knowledge_hierarchies(parent_entry_id, display_order);
	CREATE INDEX IF NOT EXISTS idx_knowledge_hierarchies_course_parent_order ON knowledge_hierarchies(parent_entry_id, parent_id, display_order);
	CREATE INDEX IF NOT EXISTS idx_knowledge_hierarchies_child ON knowledge_hierarchies(child_entry_id);

	DO $$
	BEGIN
		IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'knowledge_entries' AND column_name = 'domain_id') THEN
			ALTER TABLE knowledge_entries ADD COLUMN domain_id TEXT REFERENCES knowledge_domains(id) ON DELETE SET NULL;
		END IF;
		IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'metadata_categories') THEN
			INSERT INTO knowledge_domains (id, title, slug, description, color, display_order, created_at, updated_at)
			SELECT
				'migrated-cat-' || c.id::text,
				c.name,
				LOWER(REGEXP_REPLACE(TRIM(c.name), '[^a-zA-Z0-9]+', '-', 'g')),
				COALESCE(c.description, ''),
				'#4f46e5',
				0,
				NOW(),
				NOW()
			FROM metadata_categories c
			WHERE EXISTS (
				SELECT 1 FROM knowledge_entries e
				WHERE e.category_id = c.id AND e.entry_type = 'BOOK' AND e.deleted_at IS NULL
			)
			ON CONFLICT (id) DO NOTHING;

			UPDATE knowledge_entries
			SET domain_id = 'migrated-cat-' || category_id::text
			WHERE entry_type = 'BOOK'
			  AND domain_id IS NULL
			  AND category_id IS NOT NULL
			  AND EXISTS (SELECT 1 FROM knowledge_domains d WHERE d.id = 'migrated-cat-' || knowledge_entries.category_id::text);
		END IF;

		-- Migration douce et idempotente des anciennes fiches de révision vers les manuels
		IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'revision_cards')
		   AND EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'revision_subjects') THEN
			IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'revision_cards' AND column_name = 'book_id') THEN
				ALTER TABLE revision_cards ADD COLUMN book_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE;
			END IF;

			UPDATE revision_cards c
			SET book_id = (
				SELECT b.id FROM knowledge_entries b
				WHERE b.entry_type = 'BOOK'
				  AND b.deleted_at IS NULL
				  AND LOWER(TRIM(b.title)) = LOWER(TRIM((SELECT s.title FROM revision_subjects s WHERE s.id = c.subject_id)))
				ORDER BY b.created_at ASC
				LIMIT 1
			)
			WHERE c.book_id IS NULL
			  AND c.subject_id IS NOT NULL
			  AND c.deleted_at IS NULL
			  AND EXISTS (
				SELECT 1 FROM revision_subjects s
				JOIN knowledge_entries b ON b.entry_type = 'BOOK' AND b.deleted_at IS NULL AND LOWER(TRIM(b.title)) = LOWER(TRIM(s.title))
				WHERE s.id = c.subject_id AND s.deleted_at IS NULL
			  );

			INSERT INTO knowledge_domains (id, title, slug, description, color, display_order, created_at, updated_at)
			SELECT
				'migrated-rev-subj-' || s.id::text,
				s.title,
				LOWER(REGEXP_REPLACE(TRIM(s.title), '[^a-zA-Z0-9]+', '-', 'g')),
				COALESCE(s.description, ''),
				COALESCE(NULLIF(TRIM(s.color), ''), '#4f46e5'),
				0,
				NOW(),
				NOW()
			FROM revision_subjects s
			WHERE s.deleted_at IS NULL
			  AND EXISTS (
				SELECT 1 FROM revision_cards c
				WHERE c.subject_id = s.id AND c.book_id IS NULL AND c.deleted_at IS NULL
			  )
			ON CONFLICT (id) DO NOTHING;

			INSERT INTO knowledge_entries (id, domain_id, status, title, slug, summary, content_markdown, entry_type, is_published, created_at, updated_at)
			SELECT
				'migrated-rev-book-' || s.id::text,
				'migrated-rev-subj-' || s.id::text,
				'DRAFT',
				s.title,
				LOWER(REGEXP_REPLACE(TRIM(s.title), '[^a-zA-Z0-9]+', '-', 'g')),
				COALESCE(s.description, ''),
				'',
				'BOOK',
				TRUE,
				NOW(),
				NOW()
			FROM revision_subjects s
			WHERE s.deleted_at IS NULL
			  AND EXISTS (
				SELECT 1 FROM revision_cards c
				WHERE c.subject_id = s.id AND c.book_id IS NULL AND c.deleted_at IS NULL
			  )
			ON CONFLICT (id) DO NOTHING;

			UPDATE revision_cards
			SET book_id = 'migrated-rev-book-' || subject_id::text
			WHERE book_id IS NULL
			  AND subject_id IS NOT NULL
			  AND deleted_at IS NULL
			  AND EXISTS (
				SELECT 1 FROM knowledge_entries b
				WHERE b.id = 'migrated-rev-book-' || revision_cards.subject_id::text
			  );
		END IF;
	END $$;
	CREATE INDEX IF NOT EXISTS idx_knowledge_entries_domain ON knowledge_entries(domain_id);
	`
	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("ensure knowledge schema postgres: %w", err)
	}
	return nil
}
