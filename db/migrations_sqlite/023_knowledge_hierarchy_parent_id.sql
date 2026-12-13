-- 023_knowledge_hierarchy_parent_id.sql
-- Support de l'imbrication hiérarchique des chapitres et sous-chapitres (profondeur libre)

ALTER TABLE knowledge_hierarchies
    ADD COLUMN parent_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS idx_kh_course_parent_order
    ON knowledge_hierarchies(parent_entry_id, parent_id, display_order);

