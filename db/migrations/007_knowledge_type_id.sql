-- Migration 007: Add type_id to knowledge_entries referencing metadata_types
ALTER TABLE knowledge_entries ADD COLUMN IF NOT EXISTS type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type_id ON knowledge_entries(type_id);
