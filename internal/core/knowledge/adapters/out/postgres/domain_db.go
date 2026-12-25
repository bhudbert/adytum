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
	INSERT INTO knowledge_domains (id, parent_id, title, slug, description, color, icon, icon_tone, display_order, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
	RETURNING created_at, updated_at;
	`
	if err := r.db.QueryRowContext(ctx, query, d.ID, d.ParentID, d.Title, d.Slug, d.Description, d.Color, d.Icon, d.IconTone, d.DisplayOrder).Scan(&d.CreatedAt, &d.UpdatedAt); err != nil {
		return fmt.Errorf("knowledge domain create postgres: %w", err)
	}
	return nil
}

func (r *KnowledgeDomainRepository) GetByID(ctx context.Context, id string) (*domain.KnowledgeDomain, error) {
	const query = `
	SELECT d.id, d.parent_id, d.title, COALESCE(d.slug, ''), COALESCE(d.description, ''),
	       COALESCE(d.color, '#4f46e5'), COALESCE(d.icon, ''), COALESCE(d.icon_tone, 'light'),
	       d.display_order, d.created_at, d.updated_at, d.deleted_at,
	       (SELECT COUNT(*) FROM knowledge_entries e WHERE e.domain_id = d.id AND e.entry_type = 'BOOK' AND e.deleted_at IS NULL) AS book_count
	FROM knowledge_domains d
	WHERE d.id = $1 AND d.deleted_at IS NULL;
	`
	d := &domain.KnowledgeDomain{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&d.ID, &d.ParentID, &d.Title, &d.Slug, &d.Description, &d.Color, &d.Icon, &d.IconTone,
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
	SET parent_id = $1, title = $2, slug = $3, description = $4, color = $5, icon = $6, icon_tone = $7, display_order = $8, updated_at = NOW()
	WHERE id = $9 AND deleted_at IS NULL
	RETURNING updated_at;
	`
	err := r.db.QueryRowContext(ctx, query, d.ParentID, d.Title, d.Slug, d.Description, d.Color, d.Icon, d.IconTone, d.DisplayOrder, d.ID).Scan(&d.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrDomainNotFound
		}
		return fmt.Errorf("knowledge domain update postgres: %w", err)
	}
	return nil
}

func (r *KnowledgeDomainRepository) Delete(ctx context.Context, id string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("knowledge domain delete begin tx postgres: %w", err)
	}
	defer tx.Rollback()

	// Collect this domain and any descendant sub-domains
	rows, err := tx.QueryContext(ctx, `
		WITH RECURSIVE dom_tree AS (
			SELECT id FROM knowledge_domains WHERE id = $1 AND deleted_at IS NULL
			UNION
			SELECT kd.id FROM knowledge_domains kd
			INNER JOIN dom_tree dt ON kd.parent_id = dt.id
			WHERE kd.deleted_at IS NULL
		)
		SELECT id FROM dom_tree;
	`, id)
	if err != nil {
		return fmt.Errorf("knowledge domain delete collect tree postgres: %w", err)
	}
	var domainIDs []string
	for rows.Next() {
		var did string
		if err := rows.Scan(&did); err == nil {
			domainIDs = append(domainIDs, did)
		}
	}
	rows.Close()
	if len(domainIDs) == 0 {
		return domain.ErrDomainNotFound
	}

	// Soft-delete domain and its sub-domains
	for _, did := range domainIDs {
		if _, err := tx.ExecContext(ctx, `UPDATE knowledge_domains SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL;`, did); err != nil {
			return fmt.Errorf("knowledge domain delete postgres: %w", err)
		}

		// 1. Soft-delete all revision cards linked to books in this domain (best-effort if table exists)
		_, _ = tx.ExecContext(ctx, `
			UPDATE revision_cards
			SET deleted_at = NOW(), updated_at = NOW()
			WHERE deleted_at IS NULL
			  AND book_id IN (
				SELECT id FROM knowledge_entries WHERE domain_id = $1 AND entry_type = 'BOOK' AND deleted_at IS NULL
			  );
		`, did)

		// 2. Soft-delete all books in this domain AND all descendant chapters, subchapters, and pages
		if _, err := tx.ExecContext(ctx, `
			WITH RECURSIVE tree AS (
				SELECT id FROM knowledge_entries WHERE domain_id = $1 AND deleted_at IS NULL
				UNION
				SELECT h.child_entry_id FROM knowledge_hierarchies h
				INNER JOIN tree t ON h.parent_entry_id = t.id OR h.parent_id = t.id
			)
			UPDATE knowledge_entries
			SET deleted_at = NOW(), updated_at = NOW()
			WHERE id IN (SELECT id FROM tree) AND deleted_at IS NULL;
		`, did); err != nil {
			return fmt.Errorf("knowledge domain cascade delete entries postgres: %w", err)
		}
	}

	return tx.Commit()
}

func (r *KnowledgeDomainRepository) List(ctx context.Context) ([]domain.KnowledgeDomain, error) {
	const query = `
	SELECT d.id, d.parent_id, d.title, COALESCE(d.slug, ''), COALESCE(d.description, ''),
	       COALESCE(d.color, '#4f46e5'), COALESCE(d.icon, ''), COALESCE(d.icon_tone, 'light'),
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
			&d.ID, &d.ParentID, &d.Title, &d.Slug, &d.Description, &d.Color, &d.Icon, &d.IconTone,
			&d.DisplayOrder, &d.CreatedAt, &d.UpdatedAt, &d.DeletedAt, &d.BookCount,
		); err != nil {
			return nil, fmt.Errorf("knowledge domain scan postgres: %w", err)
		}
		domains = append(domains, d)
	}
	return domains, rows.Err()
}

func (r *KnowledgeDomainRepository) Reorder(ctx context.Context, parentID *string, orderedIDs []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("knowledge domain reorder begin tx postgres: %w", err)
	}
	defer tx.Rollback()

	var cleanParent any
	if parentID != nil && *parentID != "" {
		cleanParent = *parentID
	}

	const query = `
	UPDATE knowledge_domains
	SET parent_id = $1, display_order = $2, updated_at = NOW()
	WHERE id = $3 AND deleted_at IS NULL;
	`
	for idx, id := range orderedIDs {
		if id == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, query, cleanParent, idx+1, id); err != nil {
			return fmt.Errorf("knowledge domain reorder exec postgres: %w", err)
		}
	}
	return tx.Commit()
}
