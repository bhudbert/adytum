-- 027_knowledge_entries_display_order.sql (SQLite)
-- Ajout de display_order sur knowledge_entries pour le classement par glisser-déposer des notebooks (notes) dans les domaines

ALTER TABLE knowledge_entries ADD COLUMN display_order INTEGER NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS idx_ke_domain_order ON knowledge_entries(domain_id, display_order);
