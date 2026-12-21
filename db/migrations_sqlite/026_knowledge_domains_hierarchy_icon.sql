-- 026_knowledge_domains_hierarchy_icon.sql (SQLite)
-- Ajout de la filiation (sous-domaines via parent_id) et d'une icône sur knowledge_domains

ALTER TABLE knowledge_domains ADD COLUMN parent_id TEXT REFERENCES knowledge_domains(id) ON DELETE SET NULL;
ALTER TABLE knowledge_domains ADD COLUMN icon TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_kd_parent ON knowledge_domains(parent_id);
