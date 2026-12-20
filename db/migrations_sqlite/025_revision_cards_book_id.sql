-- 025_revision_cards_book_id.sql (SQLite)
-- Rattachement direct des fiches de révision aux manuels de Connaissances (knowledge_entries)
-- + Migration douce et idempotente des anciens sujets/fiches existants

ALTER TABLE revision_cards ADD COLUMN book_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS idx_rc_book_id ON revision_cards(book_id);

-- 1. Si un manuel (BOOK) porte déjà le même titre qu'un ancien sujet, rattacher directement ses fiches
UPDATE revision_cards
SET book_id = (
    SELECT b.id FROM knowledge_entries b
    WHERE b.entry_type = 'BOOK'
      AND b.deleted_at IS NULL
      AND LOWER(TRIM(b.title)) = LOWER(TRIM((SELECT s.title FROM revision_subjects s WHERE s.id = revision_cards.subject_id)))
    ORDER BY b.created_at ASC
    LIMIT 1
)
WHERE book_id IS NULL
  AND subject_id IS NOT NULL
  AND deleted_at IS NULL
  AND EXISTS (
      SELECT 1 FROM revision_subjects s
      JOIN knowledge_entries b ON b.entry_type = 'BOOK' AND b.deleted_at IS NULL AND LOWER(TRIM(b.title)) = LOWER(TRIM(s.title))
      WHERE s.id = revision_cards.subject_id AND s.deleted_at IS NULL
  );

-- 2. Pour les autres sujets ayant des fiches sans book_id, créer un domaine + un manuel dédiés
INSERT OR IGNORE INTO knowledge_domains (id, title, slug, description, color, display_order, created_at, updated_at)
SELECT
    'migrated-rev-subj-' || CAST(s.id AS TEXT),
    s.title,
    LOWER(REPLACE(TRIM(s.title), ' ', '-')),
    COALESCE(s.description, ''),
    COALESCE(NULLIF(TRIM(s.color), ''), '#4f46e5'),
    0,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
FROM revision_subjects s
WHERE s.deleted_at IS NULL
  AND EXISTS (
      SELECT 1 FROM revision_cards c
      WHERE c.subject_id = s.id AND c.book_id IS NULL AND c.deleted_at IS NULL
  );

INSERT OR IGNORE INTO knowledge_entries (id, domain_id, status, title, slug, summary, content_markdown, entry_type, is_published, created_at, updated_at)
SELECT
    'migrated-rev-book-' || CAST(s.id AS TEXT),
    'migrated-rev-subj-' || CAST(s.id AS TEXT),
    'DRAFT',
    s.title,
    LOWER(REPLACE(TRIM(s.title), ' ', '-')),
    COALESCE(s.description, ''),
    '',
    'BOOK',
    1,
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
FROM revision_subjects s
WHERE s.deleted_at IS NULL
  AND EXISTS (
      SELECT 1 FROM revision_cards c
      WHERE c.subject_id = s.id AND c.book_id IS NULL AND c.deleted_at IS NULL
  );

UPDATE revision_cards
SET book_id = 'migrated-rev-book-' || CAST(subject_id AS TEXT)
WHERE book_id IS NULL
  AND subject_id IS NOT NULL
  AND deleted_at IS NULL
  AND EXISTS (
      SELECT 1 FROM knowledge_entries b
      WHERE b.id = 'migrated-rev-book-' || CAST(revision_cards.subject_id AS TEXT)
  );
