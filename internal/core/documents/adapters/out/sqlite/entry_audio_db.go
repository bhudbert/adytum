package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"adytum/internal/core/documents/domain"
)

type EntryAudioRepository struct {
	db *sql.DB
}

func NewEntryAudioRepository(db *sql.DB) *EntryAudioRepository {
	return &EntryAudioRepository{db: db}
}

func EnsureEntryAudioSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS entry_audio_attachments (
    id TEXT PRIMARY KEY,
    entry_id INTEGER NOT NULL REFERENCES knowledge_entries(id) ON DELETE CASCADE,
    document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    label TEXT NOT NULL,
    display_order INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_entry_audio ON entry_audio_attachments(entry_id);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure entry audio sqlite schema: %w", err)
	}
	return nil
}

func (r *EntryAudioRepository) CreateAttachment(ctx context.Context, att *domain.EntryAudioAttachment) error {
	if err := att.Validate(); err != nil {
		return err
	}
	const query = `
INSERT INTO entry_audio_attachments (
    id, entry_id, document_id, label, display_order, created_at
) VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP);
`
	_, err := r.db.ExecContext(ctx, query,
		att.ID,
		att.EntryID,
		att.DocumentID,
		att.Label,
		att.DisplayOrder,
	)
	if err != nil {
		return fmt.Errorf("insert entry audio attachment sqlite: %w", err)
	}
	return nil
}

func (r *EntryAudioRepository) ListAttachmentsByEntry(ctx context.Context, entryID int64) ([]domain.EntryAudioAttachment, error) {
	const query = `
SELECT 
    a.id, a.entry_id, a.document_id, a.label, a.display_order, a.created_at,
    d.title, d.original_filename, d.file_type, d.mime_type, d.file_path, d.file_size,
    COALESCE(t.id, ''), COALESCE(t.title, ''), COALESCE(t.artist, ''), COALESCE(t.album, ''),
    COALESCE(t.duration_seconds, 0), COALESCE(t.cover_image_id, '')
FROM entry_audio_attachments a
JOIN documents d ON d.id = a.document_id
LEFT JOIN audio_tracks t ON t.document_id = d.id
WHERE a.entry_id = ?
ORDER BY a.display_order ASC, a.created_at ASC;
`
	rows, err := r.db.QueryContext(ctx, query, entryID)
	if err != nil {
		return nil, fmt.Errorf("list entry audio attachments sqlite: %w", err)
	}
	defer rows.Close()

	var list []domain.EntryAudioAttachment
	for rows.Next() {
		var (
			att        domain.EntryAudioAttachment
			doc        domain.Document
			trackID    string
			trackTitle string
			artist     string
			album      string
			duration   int
			coverID    string
		)
		if err := rows.Scan(
			&att.ID,
			&att.EntryID,
			&att.DocumentID,
			&att.Label,
			&att.DisplayOrder,
			&att.CreatedAt,
			&doc.Title,
			&doc.OriginalFilename,
			&doc.FileType,
			&doc.MimeType,
			&doc.FilePath,
			&doc.FileSize,
			&trackID,
			&trackTitle,
			&artist,
			&album,
			&duration,
			&coverID,
		); err != nil {
			return nil, fmt.Errorf("scan entry audio attachment sqlite: %w", err)
		}

		doc.ID = att.DocumentID
		att.Document = &doc

		if trackID != "" {
			att.Track = &domain.AudioTrack{
				ID:              trackID,
				DocumentID:      att.DocumentID,
				Title:           trackTitle,
				Artist:          artist,
				Album:           album,
				DurationSeconds: duration,
				CoverImageID:    coverID,
			}
		}

		list = append(list, att)
	}
	return list, rows.Err()
}

func (r *EntryAudioRepository) DeleteAttachment(ctx context.Context, id string) error {
	const query = `DELETE FROM entry_audio_attachments WHERE id = ?;`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete entry audio attachment sqlite: %w", err)
	}
	return nil
}

func (r *EntryAudioRepository) DeleteAttachmentByDocAndEntry(ctx context.Context, entryID int64, docID string) error {
	const query = `DELETE FROM entry_audio_attachments WHERE entry_id = ? AND document_id = ?;`
	_, err := r.db.ExecContext(ctx, query, entryID, docID)
	if err != nil {
		return fmt.Errorf("delete entry audio attachment by doc sqlite: %w", err)
	}
	return nil
}
