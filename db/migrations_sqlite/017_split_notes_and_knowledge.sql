-- Migration 017: Scission Notes et Connaissances structurées (SQLite)

-- 1. Table des notes simples
CREATE TABLE IF NOT EXISTS notes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    category_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
    type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL,
    slug TEXT,
    summary TEXT NOT NULL DEFAULT '',
    content_markdown TEXT NOT NULL DEFAULT '',
    entry_type TEXT NOT NULL DEFAULT 'NOTE',
    is_published INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Si l'ancienne table knowledge_entries existe, migrer ses données dans notes
INSERT OR IGNORE INTO notes (id, title, category_id, type_id, slug, summary, content_markdown, entry_type, is_published, created_at, updated_at)
SELECT id, title, category_id, type_id, slug, summary, content_markdown, COALESCE(entry_type, 'NOTE'), is_published, created_at, updated_at
FROM knowledge_entries
WHERE EXISTS (SELECT 1 FROM sqlite_master WHERE type='table' AND name='knowledge_entries');

CREATE INDEX IF NOT EXISTS idx_notes_category ON notes(category_id);
CREATE INDEX IF NOT EXISTS idx_notes_type_id ON notes(type_id);
CREATE INDEX IF NOT EXISTS idx_notes_created_at ON notes(created_at);

-- Table des attributs dynamiques des notes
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

INSERT OR IGNORE INTO note_property_values (id, note_id, field_definition_id, key, value, created_at, updated_at)
SELECT id, entry_id, field_definition_id, key, value, created_at, updated_at
FROM entry_property_values
WHERE EXISTS (SELECT 1 FROM sqlite_master WHERE type='table' AND name='entry_property_values');

CREATE INDEX IF NOT EXISTS idx_note_property_values_note ON note_property_values(note_id);

-- Table des liens relationnels transverses des notes
CREATE TABLE IF NOT EXISTS note_links (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    source_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    target_type TEXT NOT NULL DEFAULT 'note',
    target_id INTEGER NOT NULL,
    relation_type TEXT NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT OR IGNORE INTO note_links (id, source_id, target_type, target_id, relation_type, notes, created_at)
SELECT id, source_id, target_type, target_id, relation_type, notes, created_at
FROM knowledge_links
WHERE EXISTS (SELECT 1 FROM sqlite_master WHERE type='table' AND name='knowledge_links');

CREATE INDEX IF NOT EXISTS idx_note_links_source ON note_links(source_id);
CREATE INDEX IF NOT EXISTS idx_note_links_target ON note_links(target_type, target_id);

-- 2. Enrichissement hiérarchique des catégories (Domaine > Sujet > Sous-sujet)
ALTER TABLE metadata_categories ADD COLUMN parent_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_metadata_categories_parent ON metadata_categories(parent_id);

-- 3. Nettoyage des anciennes tables désormais isolées
DROP TABLE IF EXISTS course_structures;
DROP TABLE IF EXISTS entry_audio_attachments;
DROP TABLE IF EXISTS knowledge_links;
DROP TABLE IF EXISTS entry_property_values;
DROP TABLE IF EXISTS knowledge_entries;

-- 4. Création des nouvelles tables du module Knowledge (Manuels structurés)
CREATE TABLE IF NOT EXISTS knowledge_entries (
    id TEXT PRIMARY KEY,
    category_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    slug TEXT,
    summary TEXT NOT NULL DEFAULT '',
    content_markdown TEXT NOT NULL DEFAULT '',
    entry_type TEXT NOT NULL DEFAULT 'PAGE', -- 'BOOK', 'CHAPTER', 'PAGE'
    is_published INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_ke_category ON knowledge_entries(category_id);
CREATE INDEX IF NOT EXISTS idx_ke_type ON knowledge_entries(entry_type);
CREATE INDEX IF NOT EXISTS idx_ke_slug ON knowledge_entries(slug);

-- 5. Table des matières dynamique et ordonnancement hiérarchique
CREATE TABLE IF NOT EXISTS knowledge_hierarchies (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    parent_entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    child_entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_knowledge_hierarchy UNIQUE (parent_entry_id, child_entry_id)
);

CREATE INDEX IF NOT EXISTS idx_kh_parent_order ON knowledge_hierarchies(parent_entry_id, display_order);
CREATE INDEX IF NOT EXISTS idx_kh_child ON knowledge_hierarchies(child_entry_id);

