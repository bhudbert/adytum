-- SQLite Migration 004: Knowledge Articles, Courses and Markdown support

-- Enrichissement de knowledge_entries
ALTER TABLE knowledge_entries ADD COLUMN slug TEXT;
ALTER TABLE knowledge_entries ADD COLUMN content_markdown TEXT NOT NULL DEFAULT '';
ALTER TABLE knowledge_entries ADD COLUMN entry_type TEXT NOT NULL DEFAULT 'SPEC_SHEET';
ALTER TABLE knowledge_entries ADD COLUMN is_published INTEGER NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_knowledge_entries_slug ON knowledge_entries(slug);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_type ON knowledge_entries(entry_type);
CREATE INDEX IF NOT EXISTS idx_knowledge_entries_published ON knowledge_entries(is_published);

-- Structure hiérarchique des cours / formations / manuels
CREATE TABLE IF NOT EXISTS course_structures (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    course_id INTEGER NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    chapter_entry_id INTEGER NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    section_title TEXT NOT NULL DEFAULT '',
    chapter_order INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_course_chapter UNIQUE(course_id, chapter_entry_id)
);

CREATE INDEX IF NOT EXISTS idx_course_chapter_order ON course_structures(course_id, chapter_order);
