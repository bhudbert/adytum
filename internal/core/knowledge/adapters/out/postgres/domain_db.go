package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"adytum/internal/core/knowledge/domain"
)

type KnowledgeDomainRepository struct {
	db *sql.DB
}

func NewKnowledgeDomainRepository(db *sql.DB) *KnowledgeDomainRepository {
	return &KnowledgeDomainRepository{db: db}
}

func (r *KnowledgeDomainRepository) Create(ctx context.Context, d *domain.KnowledgeDomain) error {
	if err := d.Validate(); err != nil {
		return fmt.Errorf("knowledge domain validate: %w", err)
	}
	const query = `
	INSERT INTO knowledge_domains (id, title, slug, description, color, display_order, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
	RETURNING created_at, updated_at;
	`
	if err := r.db.QueryRowContext(ctx, query, d.ID, d.Title, d.Slug, d.Description, d.Color, d.DisplayOrder).Scan(&d.CreatedAt, &d.UpdatedAt); err != nil {
		return fmt.Errorf("knowledge domain create postgres: %w", err)
	}
	return nil
}

func (r *KnowledgeDomainRepository) GetByID(ctx context.Context, id string) (*domain.KnowledgeDomain, error) {
	const query = `
	SELECT d.id, d.title, COALESCE(d.slug, ''), COALESCE(d.description, ''), COALESCE(d.color, '#4f46e5'),
	       d.display_order, d.created_at, d.updated_at, d.deleted_at,
	       (SELECT COUNT(*) FROM knowledge_entries e WHERE e.domain_id = d.id AND e.entry_type = 'BOOK' AND e.deleted_at IS NULL) AS book_count
	FROM knowledge_domains d
	WHERE d.id = $1 AND d.deleted_at IS NULL;
	`
	d := &domain.KnowledgeDomain{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&d.ID, &d.Title, &d.Slug, &d.Description, &d.Color,
		&d.DisplayOrder, &d.CreatedAt, &d.UpdatedAt, &d.DeletedAt, &d.BookCount,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrDomainNotFound
		}
		return nil, fmt.Errorf("knowledge domain get by id postgres: %w", err)
	}
	return d, nil
}

func (r *KnowledgeDomainRepository) Update(ctx context.Context, d *domain.KnowledgeDomain) error {
	if err := d.Validate(); err != nil {
		return fmt.Errorf("knowledge domain validate: %w", err)
	}
	const query = `
	UPDATE knowledge_domains
	SET title = $1, slug = $2, description = $3, color = $4, display_order = $5, updated_at = NOW()
	WHERE id = $6 AND deleted_at IS NULL
	RETURNING updated_at;
	`
	err := r.db.QueryRowContext(ctx, query, d.Title, d.Slug, d.Description, d.Color, d.DisplayOrder, d.ID).Scan(&d.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrDomainNotFound
		}
		return fmt.Errorf("knowledge domain update postgres: %w", err)
	}
	return nil
}

func (r *KnowledgeDomainRepository) Delete(ctx context.Context, id string) error {
	const query = `UPDATE knowledge_domains SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("knowledge domain delete postgres: %w", err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return domain.ErrDomainNotFound
	}
	return nil
}

func (r *KnowledgeDomainRepository) List(ctx context.Context) ([]domain.KnowledgeDomain, error) {
	const query = `
	SELECT d.id, d.title, COALESCE(d.slug, ''), COALESCE(d.description, ''), COALESCE(d.color, '#4f46e5'),
	       d.display_order, d.created_at, d.updated_at, d.deleted_at,
	       (SELECT COUNT(*) FROM knowledge_entries e WHERE e.domain_id = d.id AND e.entry_type = 'BOOK' AND e.deleted_at IS NULL) AS book_count
	FROM knowledge_domains d
	WHERE d.deleted_at IS NULL
	ORDER BY d.display_order ASC, d.title ASC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("knowledge domain list postgres: %w", err)
	}
	defer rows.Close()

	var domains []domain.KnowledgeDomain
	for rows.Next() {
		var d domain.KnowledgeDomain
		if err := rows.Scan(
			&d.ID, &d.Title, &d.Slug, &d.Description, &d.Color,
			&d.DisplayOrder, &d.CreatedAt, &d.UpdatedAt, &d.DeletedAt, &d.BookCount,
		); err != nil {
			return nil, fmt.Errorf("knowledge domain scan postgres: %w", err)
		}
		domains = append(domains, d)
	}
	return domains, rows.Err()
}
