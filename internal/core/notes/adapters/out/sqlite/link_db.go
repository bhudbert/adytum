package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"adytum/internal/core/notes/domain"
	"adytum/internal/shared/sqlite"
)

type KnowledgeLinkRepository struct {
	db *sql.DB
}

func NewKnowledgeLinkRepository(db *sql.DB) *KnowledgeLinkRepository {
	return &KnowledgeLinkRepository{db: db}
}

func (r *KnowledgeLinkRepository) Create(ctx context.Context, link *domain.KnowledgeLink) error {
	link.TargetType = strings.TrimSpace(link.TargetType)
	if link.TargetType == "" {
		link.TargetType = domain.TargetTypeKnowledgeEntry
	}
	link.RelationType = strings.TrimSpace(link.RelationType)
	if link.RelationType == "" {
		return fmt.Errorf("repo knowledge link create sqlite: relation_type is required")
	}
	if link.TargetID <= 0 {
		return fmt.Errorf("repo knowledge link create sqlite: target_id is required")
	}

	const query = `
		INSERT INTO note_links (source_id, target_type, target_id, relation_type, notes, created_at)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		RETURNING id, created_at;
	`
	var createdAt any
	err := r.db.QueryRowContext(ctx, query, link.SourceID, link.TargetType, link.TargetID, link.RelationType, link.Notes).
		Scan(&link.ID, &createdAt)
	if err != nil {
		return fmt.Errorf("repo knowledge link create sqlite: %w", err)
	}
	link.CreatedAt = sqlite.ParseTime(createdAt)
	return nil
}

func (r *KnowledgeLinkRepository) GetByID(ctx context.Context, id int64) (*domain.KnowledgeLink, error) {
	const query = `
		SELECT l.id, l.source_id, l.target_type, l.target_id, l.relation_type, l.notes, l.created_at,
		       CASE l.target_type
		           WHEN 'note' THEN COALESCE((SELECT title FROM notes WHERE id = l.target_id), '')
		           WHEN 'knowledge_entry' THEN COALESCE((SELECT title FROM notes WHERE id = l.target_id), '')
		           WHEN 'person' THEN COALESCE((SELECT first_name || ' ' || last_name FROM persons WHERE id = l.target_id), '')
		           WHEN 'project' THEN COALESCE((SELECT name FROM projects WHERE id = l.target_id), '')
		           WHEN 'task' THEN COALESCE((SELECT title FROM tasks WHERE id = l.target_id), '')
		           ELSE ''
		       END AS target_title
		FROM note_links l
		WHERE l.id = ?;
	`
	link := &domain.KnowledgeLink{}
	var createdAt any
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&link.ID,
		&link.SourceID,
		&link.TargetType,
		&link.TargetID,
		&link.RelationType,
		&link.Notes,
		&createdAt,
		&link.TargetTitle,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repo knowledge link get sqlite: not found: %w", sql.ErrNoRows)
		}
		return nil, fmt.Errorf("repo knowledge link get sqlite: %w", err)
	}
	link.CreatedAt = sqlite.ParseTime(createdAt)
	return link, nil
}

func (r *KnowledgeLinkRepository) ListBySourceID(ctx context.Context, sourceID int64) ([]domain.KnowledgeLink, error) {
	const query = `
		SELECT l.id, l.source_id, l.target_type, l.target_id, l.relation_type, l.notes, l.created_at,
		       CASE l.target_type
		           WHEN 'note' THEN COALESCE((SELECT title FROM notes WHERE id = l.target_id), '')
		           WHEN 'knowledge_entry' THEN COALESCE((SELECT title FROM notes WHERE id = l.target_id), '')
		           WHEN 'person' THEN COALESCE((SELECT first_name || ' ' || last_name FROM persons WHERE id = l.target_id), '')
		           WHEN 'project' THEN COALESCE((SELECT name FROM projects WHERE id = l.target_id), '')
		           WHEN 'task' THEN COALESCE((SELECT title FROM tasks WHERE id = l.target_id), '')
		           ELSE ''
		       END AS target_title
		FROM note_links l
		WHERE l.source_id = ?
		ORDER BY l.created_at DESC, l.id DESC;
	`
	rows, err := r.db.QueryContext(ctx, query, sourceID)
	if err != nil {
		return nil, fmt.Errorf("repo knowledge link list by source sqlite: %w", err)
	}
	defer rows.Close()

	var links []domain.KnowledgeLink
	for rows.Next() {
		var l domain.KnowledgeLink
		var createdAt any
		if err := rows.Scan(
			&l.ID,
			&l.SourceID,
			&l.TargetType,
			&l.TargetID,
			&l.RelationType,
			&l.Notes,
			&createdAt,
			&l.TargetTitle,
		); err != nil {
			return nil, fmt.Errorf("repo knowledge link list scan sqlite: %w", err)
		}
		l.CreatedAt = sqlite.ParseTime(createdAt)
		links = append(links, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo knowledge link list rows sqlite: %w", err)
	}
	return links, nil
}

func (r *KnowledgeLinkRepository) ListByTarget(ctx context.Context, targetType string, targetID int64) ([]domain.KnowledgeLink, error) {
	const query = `
		SELECT l.id, l.source_id, l.target_type, l.target_id, l.relation_type, l.notes, l.created_at,
		       COALESCE((SELECT title FROM notes WHERE id = l.source_id), '') AS target_title
		FROM note_links l
		WHERE l.target_type = ? AND l.target_id = ?
		ORDER BY l.created_at DESC, l.id DESC;
	`
	rows, err := r.db.QueryContext(ctx, query, targetType, targetID)
	if err != nil {
		return nil, fmt.Errorf("repo knowledge link list by target sqlite: %w", err)
	}
	defer rows.Close()

	var links []domain.KnowledgeLink
	for rows.Next() {
		var l domain.KnowledgeLink
		var createdAt any
		if err := rows.Scan(
			&l.ID,
			&l.SourceID,
			&l.TargetType,
			&l.TargetID,
			&l.RelationType,
			&l.Notes,
			&createdAt,
			&l.TargetTitle,
		); err != nil {
			return nil, fmt.Errorf("repo knowledge link list by target scan sqlite: %w", err)
		}
		l.CreatedAt = sqlite.ParseTime(createdAt)
		links = append(links, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo knowledge link list by target rows sqlite: %w", err)
	}
	return links, nil
}

func (r *KnowledgeLinkRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM note_links WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repo knowledge link delete sqlite: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo knowledge link delete rows sqlite: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("repo knowledge link delete sqlite: not found: %w", sql.ErrNoRows)
	}
	return nil
}

func (r *KnowledgeLinkRepository) DeleteBySourceID(ctx context.Context, sourceID int64) error {
	const query = `DELETE FROM note_links WHERE source_id = ?;`
	_, err := r.db.ExecContext(ctx, query, sourceID)
	if err != nil {
		return fmt.Errorf("repo knowledge link delete by source sqlite: %w", err)
	}
	return nil
}
