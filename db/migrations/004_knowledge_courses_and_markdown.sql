-- Migration 004: Knowledge Articles, Courses and Markdown support

-- Enrichissement de knowledge_entries
ALTER TABLE knowledge_entries ADD COLUMN IF NOT EXISTS slug VARCHAR(255);
ALTER TABLE knowledge_entries ADD COLUMN IF NOT EXISTS content_markdown TEXT NOT NULL DEFAULT '';
ALTER TABLE knowledge_entries ADD COLUMN IF NOT EXISTS entry_type VARCHAR(50) NOT NULL DEFAULT 'SPEC_SHEET';
ALTER TABLE knowledge_entries ADD COLUMN IF NOT EXISTS is_published BOOLEAN NOT NULL DEFAULT FALSE;

CREATE UNIQUE INDEX IF NOT EXISTS idx_knowledge_entries_slug ON knowledge_entries(slug) WHERE slug IS NOT NULL AND slug != '';
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type ON knowledge_entries(entry_type);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_published ON knowledge_entries(is_published);

-- Structure hiérarchique des cours / formations / manuels
CREATE TABLE IF NOT EXISTS course_structures (
    id BIGSERIAL PRIMARY KEY,
    course_id BIGINT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    chapter_entry_id BIGINT NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    section_title VARCHAR(150) NOT NULL DEFAULT '',
    chapter_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_course_chapter UNIQUE(course_id, chapter_entry_id)
);

CREATE INDEX IF NOT EXISTS idx_course_chapter_order ON course_structures(course_id, chapter_order);
