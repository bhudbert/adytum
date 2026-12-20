-- 024_knowledge_domains.sql (PostgreSQL)
-- Gestion autonome des domaines de connaissances (indépendants de metadata_categories)

CREATE TABLE IF NOT EXISTS knowledge_domains (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    slug VARCHAR(255) NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    color VARCHAR(32) NOT NULL DEFAULT '#4f46e5',
    display_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_knowledge_domains_order ON knowledge_domains(display_order, title);
CREATE INDEX IF NOT EXISTS idx_knowledge_domains_deleted_at ON knowledge_domains(deleted_at);

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'knowledge_entries') THEN
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'knowledge_entries' AND column_name = 'domain_id') THEN
            ALTER TABLE knowledge_entries ADD COLUMN domain_id TEXT REFERENCES knowledge_domains(id) ON DELETE SET NULL;
        END IF;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_knowledge_entries_domain ON knowledge_entries(domain_id);

-- Migration douce des catégories existantes déjà associées à des manuels (BOOK)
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
