-- 026_knowledge_domains_hierarchy_icon.sql (PostgreSQL)
-- Ajout de la filiation (sous-domaines via parent_id) et d'une icône sur knowledge_domains

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'knowledge_domains') THEN
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'knowledge_domains' AND column_name = 'parent_id') THEN
            ALTER TABLE knowledge_domains ADD COLUMN parent_id TEXT REFERENCES knowledge_domains(id) ON DELETE SET NULL;
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'knowledge_domains' AND column_name = 'icon') THEN
            ALTER TABLE knowledge_domains ADD COLUMN icon VARCHAR(32) NOT NULL DEFAULT '';
        END IF;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_knowledge_domains_parent ON knowledge_domains(parent_id);
