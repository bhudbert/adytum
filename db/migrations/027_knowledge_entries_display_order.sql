-- 027_knowledge_entries_display_order.sql (PostgreSQL)
-- Ajout de display_order sur knowledge_entries pour le classement par glisser-déposer des notebooks (notes) dans les domaines

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'knowledge_entries') THEN
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'knowledge_entries' AND column_name = 'display_order') THEN
            ALTER TABLE knowledge_entries ADD COLUMN display_order INT NOT NULL DEFAULT 0;
        END IF;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_knowledge_entries_domain_order ON knowledge_entries(domain_id, display_order);
