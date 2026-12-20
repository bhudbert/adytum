-- 024_knowledge_domains.sql (SQLite)
-- Gestion autonome des domaines de connaissances (indépendants de metadata_categories)

CREATE TABLE IF NOT EXISTS knowledge_domains (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    slug TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    color TEXT NOT NULL DEFAULT '#4f46e5',
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE INDEX IF NOT EXISTS idx_kd_order ON knowledge_domains(display_order, title);
CREATE INDEX IF NOT EXISTS idx_kd_deleted ON knowledge_domains(deleted_at);

ALTER TABLE knowledge_entries ADD COLUMN domain_id TEXT REFERENCES knowledge_domains(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_ke_domain ON knowledge_entries(domain_id);

-- Migration douce des catégories existantes déjà associées à des manuels (BOOK)
INSERT OR IGNORE INTO knowledge_domains (id, title, slug, description, color, display_order, created_at, updated_at)
SELECT
    'migrated-cat-' || CAST(c.id AS TEXT),
    c.name,
    LOWER(REPLACE(TRIM(c.name), ' ', '-')),
    COALESCE(c.description, ''),
    '#4f46e5',
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
FROM metadata_categories c
WHERE EXISTS (
    SELECT 1 FROM knowledge_entries e
    WHERE e.category_id = c.id AND e.entry_type = 'BOOK' AND e.deleted_at IS NULL
);

UPDATE knowledge_entries
SET domain_id = 'migrated-cat-' || CAST(category_id AS TEXT)
WHERE entry_type = 'BOOK'
  AND domain_id IS NULL
  AND category_id IS NOT NULL
  AND EXISTS (SELECT 1 FROM knowledge_domains d WHERE d.id = 'migrated-cat-' || CAST(knowledge_entries.category_id AS TEXT));
