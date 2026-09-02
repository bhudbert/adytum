-- Migration 008: Sujets et Flashcards de révision progressive (SQLite)

CREATE TABLE IF NOT EXISTS revision_subjects (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    color TEXT NOT NULL DEFAULT '#4f46e5',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME NULL
);

CREATE INDEX IF NOT EXISTS idx_revision_subjects_deleted_at ON revision_subjects(deleted_at);
CREATE INDEX IF NOT EXISTS idx_revision_subjects_created_at ON revision_subjects(created_at DESC);

CREATE TABLE IF NOT EXISTS revision_cards (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    subject_id INTEGER NOT NULL REFERENCES revision_subjects(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    format TEXT NOT NULL DEFAULT 'TWO_STEPS', -- 'TWO_STEPS' ou 'THREE_STEPS'
    step1_content TEXT NOT NULL DEFAULT '',
    step2_content TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME NULL
);

CREATE INDEX IF NOT EXISTS idx_revision_cards_subject_id ON revision_cards(subject_id);
CREATE INDEX IF NOT EXISTS idx_revision_cards_deleted_at ON revision_cards(deleted_at);
CREATE INDEX IF NOT EXISTS idx_revision_cards_created_at ON revision_cards(created_at DESC);
