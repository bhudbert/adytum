-- Migration 018: Classification multidimensionnelle et statut pour les connaissances (PostgreSQL)

ALTER TABLE knowledge_entries
    ADD COLUMN IF NOT EXISTS type_id BIGINT REFERENCES metadata_types(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS status VARCHAR(32) NOT NULL DEFAULT 'DRAFT';

CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type_id ON knowledge_entries(type_id);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_status ON knowledge_entries(status);

CREATE TABLE IF NOT EXISTS knowledge_entry_tags (
    entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    tag_id BIGINT NOT NULL REFERENCES metadata_tags(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (entry_id, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_knowledge_entry_tags_tag_id ON knowledge_entry_tags(tag_id);
