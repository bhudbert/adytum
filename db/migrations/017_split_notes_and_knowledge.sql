-- Migration 017: Scission Notes et Connaissances structurées (PostgreSQL)

-- 1. Création de la table des notes autonomes
CREATE TABLE IF NOT EXISTS notes (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    category_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
    type_id BIGINT REFERENCES metadata_types(id) ON DELETE SET NULL,
    slug VARCHAR(255),
    summary TEXT NOT NULL DEFAULT '',
    content_markdown TEXT NOT NULL DEFAULT '',
    entry_type VARCHAR(50) NOT NULL DEFAULT 'NOTE',
    is_published BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Si l'ancienne table knowledge_entries existe, migrer ses données dans notes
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
            SELECT id, title, category_id, %s, %s, summary, %s, ''NOTE'', is_published, created_at, updated_at
            FROM knowledge_entries
            ON CONFLICT (id) DO NOTHING',
            CASE WHEN has_type THEN 'type_id' ELSE 'NULL::bigint' END,
            CASE WHEN has_slug THEN 'slug' ELSE 'NULL::varchar' END,
            CASE WHEN has_content THEN 'content_markdown' ELSE '''''' END
        );
    END IF;
END $$;

SELECT setval(pg_get_serial_sequence('notes', 'id'), COALESCE(max(id), 1)) FROM notes;

CREATE INDEX IF NOT EXISTS idx_notes_category ON notes(category_id);
CREATE INDEX IF NOT EXISTS idx_notes_type_id ON notes(type_id);
CREATE INDEX IF NOT EXISTS idx_notes_created_at ON notes(created_at DESC);

-- Table des attributs dynamiques des notes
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

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'entry_property_values') THEN
        EXECUTE 'INSERT INTO note_property_values (id, note_id, field_definition_id, key, value, created_at, updated_at)
                 SELECT id, entry_id, field_definition_id, key, value, created_at, updated_at
                 FROM entry_property_values
                 ON CONFLICT (note_id, key) DO NOTHING';
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_note_property_values_note ON note_property_values(note_id);

-- Table des liens relationnels transverses des notes
CREATE TABLE IF NOT EXISTS note_links (
    id BIGSERIAL PRIMARY KEY,
    source_id BIGINT NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    target_type VARCHAR(64) NOT NULL DEFAULT 'note',
    target_id BIGINT NOT NULL,
    relation_type VARCHAR(64) NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'knowledge_links') THEN
        EXECUTE 'INSERT INTO note_links (id, source_id, target_type, target_id, relation_type, notes, created_at)
                 SELECT id, source_id, target_type, target_id, relation_type, notes, created_at
                 FROM knowledge_links
                 ON CONFLICT (id) DO NOTHING';
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_note_links_source ON note_links(source_id);
CREATE INDEX IF NOT EXISTS idx_note_links_target ON note_links(target_type, target_id);

-- 2. Enrichissement hiérarchique des catégories (Domaine > Sujet > Sous-sujet)
ALTER TABLE metadata_categories ADD COLUMN IF NOT EXISTS parent_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_metadata_categories_parent ON metadata_categories(parent_id);

-- 3. Nettoyage des anciennes tables de connaissances désormais isolées
DROP TABLE IF EXISTS course_structures;
DROP TABLE IF EXISTS knowledge_links;
DROP TABLE IF EXISTS entry_property_values;
ALTER TABLE IF EXISTS entry_audio_attachments DROP CONSTRAINT IF EXISTS entry_audio_attachments_entry_id_fkey;
DROP TABLE IF EXISTS knowledge_entries CASCADE;
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'entry_audio_attachments') AND
       EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'notes') THEN
        ALTER TABLE entry_audio_attachments ADD CONSTRAINT entry_audio_attachments_entry_id_fkey FOREIGN KEY (entry_id) REFERENCES notes(id) ON DELETE CASCADE;
    END IF;
END $$;

-- 4. Création des nouvelles tables du module Knowledge (Manuels structurés)
CREATE TABLE IF NOT EXISTS knowledge_entries (
    id TEXT PRIMARY KEY, -- UUID v4
    category_id BIGINT REFERENCES metadata_categories(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    slug VARCHAR(255),
    summary TEXT NOT NULL DEFAULT '',
    content_markdown TEXT NOT NULL DEFAULT '',
    entry_type VARCHAR(32) NOT NULL DEFAULT 'PAGE', -- 'BOOK', 'CHAPTER', 'PAGE'
    is_published BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_knowledge_entries_category ON knowledge_entries(category_id);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type ON knowledge_entries(entry_type);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_slug ON knowledge_entries(slug);

-- 5. Table des matières dynamique et ordonnancement hiérarchique
CREATE TABLE IF NOT EXISTS knowledge_hierarchies (
    id BIGSERIAL PRIMARY KEY,
    parent_entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    child_entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    display_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_knowledge_hierarchy UNIQUE (parent_entry_id, child_entry_id)
);

CREATE INDEX IF NOT EXISTS idx_knowledge_hierarchies_parent_order ON knowledge_hierarchies(parent_entry_id, display_order);
CREATE INDEX IF NOT EXISTS idx_knowledge_hierarchies_child ON knowledge_hierarchies(child_entry_id);
