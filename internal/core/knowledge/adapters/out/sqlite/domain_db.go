package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"adytum/internal/core/knowledge/domain"
	"adytum/internal/shared/sqlite"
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
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	RETURNING created_at, updated_at;
	`
	var createdAt, updatedAt any
	if err := r.db.QueryRowContext(ctx, query, d.ID, d.ParentID, d.Title, d.Slug, d.Description, d.Color, d.Icon, d.IconTone, d.DisplayOrder).Scan(&createdAt, &updatedAt); err != nil {
		return fmt.Errorf("knowledge domain create sqlite: %w", err)
	}
	d.CreatedAt = sqlite.ParseTime(createdAt)
	d.UpdatedAt = sqlite.ParseTime(updatedAt)
	return nil
}

func (r *KnowledgeDomainRepository) GetByID(ctx context.Context, id string) (*domain.KnowledgeDomain, error) {
	const query = `
	SELECT d.id, d.parent_id, d.title, COALESCE(d.slug, ''), COALESCE(d.description, ''),
	       COALESCE(d.color, '#4f46e5'), COALESCE(d.icon, ''), COALESCE(d.icon_tone, 'light'),
	       d.display_order, d.created_at, d.updated_at, d.deleted_at,
	       (SELECT COUNT(*) FROM knowledge_entries e WHERE e.domain_id = d.id AND e.entry_type = 'BOOK' AND e.deleted_at IS NULL) AS book_count
	FROM knowledge_domains d
	WHERE d.id = ? AND d.deleted_at IS NULL;
	`
	d := &domain.KnowledgeDomain{}
	var createdAt, updatedAt, deletedAt any
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&d.ID, &d.ParentID, &d.Title, &d.Slug, &d.Description, &d.Color, &d.Icon, &d.IconTone,
		&d.DisplayOrder, &createdAt, &updatedAt, &deletedAt, &d.BookCount,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrDomainNotFound
		}
		return nil, fmt.Errorf("knowledge domain get by id sqlite: %w", err)
	}
	d.CreatedAt = sqlite.ParseTime(createdAt)
	d.UpdatedAt = sqlite.ParseTime(updatedAt)
	if deletedAt != nil {
		t := sqlite.ParseTime(deletedAt)
		d.DeletedAt = &t
	}
	return d, nil
}

func (r *KnowledgeDomainRepository) Update(ctx context.Context, d *domain.KnowledgeDomain) error {
	if err := d.Validate(); err != nil {
		return fmt.Errorf("knowledge domain validate: %w", err)
	}
	const query = `
	UPDATE knowledge_domains
	SET parent_id = ?, title = ?, slug = ?, description = ?, color = ?, icon = ?, icon_tone = ?, display_order = ?, updated_at = CURRENT_TIMESTAMP
	WHERE id = ? AND deleted_at IS NULL
	RETURNING updated_at;
	`
	var updatedAt any
	err := r.db.QueryRowContext(ctx, query, d.ParentID, d.Title, d.Slug, d.Description, d.Color, d.Icon, d.IconTone, d.DisplayOrder, d.ID).Scan(&updatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrDomainNotFound
		}
		return fmt.Errorf("knowledge domain update sqlite: %w", err)
	}
	d.UpdatedAt = sqlite.ParseTime(updatedAt)
	return nil
}

func (r *KnowledgeDomainRepository) Delete(ctx context.Context, id string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("knowledge domain delete begin tx sqlite: %w", err)
	}
	defer tx.Rollback()

	// Collect this domain and any descendant sub-domains
	rows, err := tx.QueryContext(ctx, `
		WITH RECURSIVE dom_tree(id) AS (
			SELECT id FROM knowledge_domains WHERE id = ? AND deleted_at IS NULL
			UNION
			SELECT kd.id FROM knowledge_domains kd
			INNER JOIN dom_tree dt ON kd.parent_id = dt.id
			WHERE kd.deleted_at IS NULL
		)
		SELECT id FROM dom_tree;
	`, id)
	if err != nil {
		return fmt.Errorf("knowledge domain delete collect tree sqlite: %w", err)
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

	for _, did := range domainIDs {
		if _, err := tx.ExecContext(ctx, `UPDATE knowledge_domains SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL;`, did); err != nil {
			return fmt.Errorf("knowledge domain delete sqlite: %w", err)
		}

		// 1. Soft-delete all revision cards linked to books in this domain (best-effort if table exists)
		_, _ = tx.ExecContext(ctx, `
			UPDATE revision_cards
			SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
			WHERE deleted_at IS NULL
			  AND book_id IN (
				SELECT id FROM knowledge_entries WHERE domain_id = ? AND entry_type = 'BOOK' AND deleted_at IS NULL
			  );
		`, did)

		// 2. Soft-delete all books in this domain AND all descendant chapters, subchapters, and pages
		if _, err := tx.ExecContext(ctx, `
			WITH RECURSIVE tree(id) AS (
				SELECT id FROM knowledge_entries WHERE domain_id = ? AND deleted_at IS NULL
				UNION
				SELECT h.child_entry_id FROM knowledge_hierarchies h
				INNER JOIN tree t ON h.parent_entry_id = t.id OR h.parent_id = t.id
			)
			UPDATE knowledge_entries
			SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
			WHERE id IN (SELECT id FROM tree) AND deleted_at IS NULL;
		`, did); err != nil {
			return fmt.Errorf("knowledge domain cascade delete entries sqlite: %w", err)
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
		return nil, fmt.Errorf("knowledge domain list sqlite: %w", err)
	}
	defer rows.Close()

	var domains []domain.KnowledgeDomain
	for rows.Next() {
		var d domain.KnowledgeDomain
		var createdAt, updatedAt, deletedAt any
		if err := rows.Scan(
			&d.ID, &d.ParentID, &d.Title, &d.Slug, &d.Description, &d.Color, &d.Icon, &d.IconTone,
			&d.DisplayOrder, &createdAt, &updatedAt, &deletedAt, &d.BookCount,
		); err != nil {
			return nil, fmt.Errorf("knowledge domain scan sqlite: %w", err)
		}
		d.CreatedAt = sqlite.ParseTime(createdAt)
		d.UpdatedAt = sqlite.ParseTime(updatedAt)
		if deletedAt != nil {
			t := sqlite.ParseTime(deletedAt)
			d.DeletedAt = &t
		}
		domains = append(domains, d)
	}
	return domains, rows.Err()
}

func (r *KnowledgeDomainRepository) Reorder(ctx context.Context, parentID *string, orderedIDs []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("knowledge domain reorder begin tx sqlite: %w", err)
	}
	defer tx.Rollback()

	var cleanParent any
	if parentID != nil && *parentID != "" {
		cleanParent = *parentID
	}

	const query = `
	UPDATE knowledge_domains
	SET parent_id = ?, display_order = ?, updated_at = CURRENT_TIMESTAMP
	WHERE id = ? AND deleted_at IS NULL;
	`
	for idx, id := range orderedIDs {
		if id == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, query, cleanParent, idx+1, id); err != nil {
			return fmt.Errorf("knowledge domain reorder exec sqlite: %w", err)
		}
	}
	return tx.Commit()
}
