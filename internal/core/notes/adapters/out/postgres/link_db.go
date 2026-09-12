package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"adytum/internal/core/notes/domain"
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
		return fmt.Errorf("repo knowledge link create: relation_type is required")
	}
	if link.TargetID <= 0 {
		return fmt.Errorf("repo knowledge link create: target_id is required")
	}

	query := `
		INSERT INTO note_links (source_id, target_type, target_id, relation_type, notes, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRowContext(ctx, query, link.SourceID, link.TargetType, link.TargetID, link.RelationType, link.Notes).
		Scan(&link.ID, &link.CreatedAt)
	if err != nil {
		return fmt.Errorf("repo knowledge link create: %w", err)
	}
	return nil
}

func (r *KnowledgeLinkRepository) GetByID(ctx context.Context, id int64) (*domain.KnowledgeLink, error) {
	query := `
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
		WHERE l.id = $1
	`
	link := &domain.KnowledgeLink{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&link.ID,
		&link.SourceID,
		&link.TargetType,
		&link.TargetID,
		&link.RelationType,
		&link.Notes,
		&link.CreatedAt,
		&link.TargetTitle,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repo knowledge link get: not found: %w", sql.ErrNoRows)
		}
		return nil, fmt.Errorf("repo knowledge link get: %w", err)
	}
	return link, nil
}

func (r *KnowledgeLinkRepository) ListBySourceID(ctx context.Context, sourceID int64) ([]domain.KnowledgeLink, error) {
	query := `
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
		WHERE l.source_id = $1
		ORDER BY l.created_at DESC, l.id DESC
	`
	rows, err := r.db.QueryContext(ctx, query, sourceID)
	if err != nil {
		return nil, fmt.Errorf("repo knowledge link list by source: %w", err)
	}
	defer rows.Close()

	var links []domain.KnowledgeLink
	for rows.Next() {
		var l domain.KnowledgeLink
		if err := rows.Scan(
			&l.ID,
			&l.SourceID,
			&l.TargetType,
			&l.TargetID,
			&l.RelationType,
			&l.Notes,
			&l.CreatedAt,
			&l.TargetTitle,
		); err != nil {
			return nil, fmt.Errorf("repo knowledge link list scan: %w", err)
		}
		links = append(links, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo knowledge link list rows: %w", err)
	}
	return links, nil
}

func (r *KnowledgeLinkRepository) ListByTarget(ctx context.Context, targetType string, targetID int64) ([]domain.KnowledgeLink, error) {
	query := `
		SELECT l.id, l.source_id, l.target_type, l.target_id, l.relation_type, l.notes, l.created_at,
		       COALESCE((SELECT title FROM notes WHERE id = l.source_id), '') AS target_title
		FROM note_links l
		WHERE l.target_type = $1 AND l.target_id = $2
		ORDER BY l.created_at DESC, l.id DESC
	`
	rows, err := r.db.QueryContext(ctx, query, targetType, targetID)
	if err != nil {
		return nil, fmt.Errorf("repo knowledge link list by target: %w", err)
	}
	defer rows.Close()

	var links []domain.KnowledgeLink
	for rows.Next() {
		var l domain.KnowledgeLink
		if err := rows.Scan(
			&l.ID,
			&l.SourceID,
			&l.TargetType,
			&l.TargetID,
			&l.RelationType,
			&l.Notes,
			&l.CreatedAt,
			&l.TargetTitle,
		); err != nil {
			return nil, fmt.Errorf("repo knowledge link list by target scan: %w", err)
		}
		links = append(links, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo knowledge link list by target rows: %w", err)
	}
	return links, nil
}

func (r *KnowledgeLinkRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM note_links WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repo knowledge link delete: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo knowledge link delete rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("repo knowledge link delete: not found: %w", sql.ErrNoRows)
	}
	return nil
}

func (r *KnowledgeLinkRepository) DeleteBySourceID(ctx context.Context, sourceID int64) error {
	query := `DELETE FROM note_links WHERE source_id = $1`
	_, err := r.db.ExecContext(ctx, query, sourceID)
	if err != nil {
		return fmt.Errorf("repo knowledge link delete by source: %w", err)
	}
	return nil
}
