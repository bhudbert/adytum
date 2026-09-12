-- Migration 018: Classification multidimensionnelle et statut pour les connaissances (SQLite)

ALTER TABLE knowledge_entries ADD COLUMN type_id INTEGER REFERENCES metadata_types(id) ON DELETE SET NULL;
ALTER TABLE knowledge_entries ADD COLUMN status TEXT NOT NULL DEFAULT 'DRAFT';

CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type_id ON knowledge_entries(type_id);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_status ON knowledge_entries(status);

CREATE TABLE IF NOT EXISTS knowledge_entry_tags (
    entry_id TEXT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    tag_id INTEGER NOT NULL REFERENCES metadata_tags(id) ON DELETE CASCADE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (entry_id, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_knowledge_entry_tags_tag_id ON knowledge_entry_tags(tag_id);
