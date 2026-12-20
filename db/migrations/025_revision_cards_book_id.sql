-- 025_revision_cards_book_id.sql (PostgreSQL)
-- Rattachement direct des fiches de révision aux manuels de Connaissances (knowledge_entries)
-- + Migration douce et idempotente des anciens sujets/fiches existants

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'revision_cards') THEN
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'revision_cards' AND column_name = 'book_id') THEN
            ALTER TABLE revision_cards ADD COLUMN book_id TEXT REFERENCES knowledge_entries(id) ON DELETE CASCADE;
        END IF;
        ALTER TABLE revision_cards ALTER COLUMN subject_id DROP NOT NULL;
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'revision_cards')
       AND EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'revision_subjects')
       AND EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'knowledge_entries')
       AND EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'knowledge_domains') THEN

        -- 1. Si un manuel (BOOK) porte déjà le même titre qu'un ancien sujet, rattacher directement ses fiches
        UPDATE revision_cards c
        SET book_id = (
            SELECT b.id FROM knowledge_entries b
            WHERE b.entry_type = 'BOOK'
              AND b.deleted_at IS NULL
              AND LOWER(TRIM(b.title)) = LOWER(TRIM((SELECT s.title FROM revision_subjects s WHERE s.id = c.subject_id)))
            ORDER BY b.created_at ASC
            LIMIT 1
        )
        WHERE c.book_id IS NULL
          AND c.subject_id IS NOT NULL
          AND c.deleted_at IS NULL
          AND EXISTS (
              SELECT 1 FROM revision_subjects s
              JOIN knowledge_entries b ON b.entry_type = 'BOOK' AND b.deleted_at IS NULL AND LOWER(TRIM(b.title)) = LOWER(TRIM(s.title))
              WHERE s.id = c.subject_id AND s.deleted_at IS NULL
          );

        -- 2. Pour les autres sujets ayant des fiches sans book_id, créer un domaine + un manuel dédiés
        INSERT INTO knowledge_domains (id, title, slug, description, color, display_order, created_at, updated_at)
        SELECT
            'migrated-rev-subj-' || s.id::text,
            s.title,
            LOWER(REGEXP_REPLACE(TRIM(s.title), '[^a-zA-Z0-9]+', '-', 'g')),
            COALESCE(s.description, ''),
            COALESCE(NULLIF(TRIM(s.color), ''), '#4f46e5'),
            0,
            NOW(),
            NOW()
        FROM revision_subjects s
        WHERE s.deleted_at IS NULL
          AND EXISTS (
              SELECT 1 FROM revision_cards c
              WHERE c.subject_id = s.id AND c.book_id IS NULL AND c.deleted_at IS NULL
          )
        ON CONFLICT (id) DO NOTHING;

        INSERT INTO knowledge_entries (id, domain_id, status, title, slug, summary, content_markdown, entry_type, is_published, created_at, updated_at)
        SELECT
            'migrated-rev-book-' || s.id::text,
            'migrated-rev-subj-' || s.id::text,
            'DRAFT',
            s.title,
            LOWER(REGEXP_REPLACE(TRIM(s.title), '[^a-zA-Z0-9]+', '-', 'g')),
            COALESCE(s.description, ''),
            '',
            'BOOK',
            TRUE,
            NOW(),
            NOW()
        FROM revision_subjects s
        WHERE s.deleted_at IS NULL
          AND EXISTS (
              SELECT 1 FROM revision_cards c
              WHERE c.subject_id = s.id AND c.book_id IS NULL AND c.deleted_at IS NULL
          )
        ON CONFLICT (id) DO NOTHING;

        UPDATE revision_cards
        SET book_id = 'migrated-rev-book-' || subject_id::text
        WHERE book_id IS NULL
          AND subject_id IS NOT NULL
          AND deleted_at IS NULL
          AND EXISTS (
              SELECT 1 FROM knowledge_entries b
              WHERE b.id = 'migrated-rev-book-' || revision_cards.subject_id::text
          );
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_revision_cards_book_id ON revision_cards(book_id);
