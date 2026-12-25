package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"adytum/internal/core/knowledge/domain"
)

type KnowledgeEntryRepository struct {
	db *sql.DB
}

func NewKnowledgeEntryRepository(db *sql.DB) *KnowledgeEntryRepository {
	return &KnowledgeEntryRepository{db: db}
}

func (r *KnowledgeEntryRepository) Create(ctx context.Context, entry *domain.KnowledgeEntry) error {
	if err := entry.Validate(); err != nil {
		return fmt.Errorf("knowledge entry validate: %w", err)
	}

	const query = `
	INSERT INTO knowledge_entries (
		id, category_id, domain_id, type_id, status, title, slug, summary, content_markdown, entry_type, is_published, display_order, created_at, updated_at
	) VALUES (
		$1, NULLIF($2, 0), $3, $4, $5, $6, NULLIF($7, ''), $8, $9, $10, $11, $12, NOW(), NOW()
	)
	RETURNING created_at, updated_at;
	`
	err := r.db.QueryRowContext(ctx, query,
		entry.ID,
		entry.CategoryID,
		entry.DomainID,
		entry.TypeID,
		string(entry.Status),
		entry.Title,
		entry.Slug,
		entry.Summary,
		entry.ContentMarkdown,
		string(entry.EntryType),
		entry.IsPublished,
		entry.DisplayOrder,
	).Scan(&entry.CreatedAt, &entry.UpdatedAt)

	if err != nil {
		return fmt.Errorf("knowledge entry create postgres: %w", err)
	}

	if len(entry.TagIDs) > 0 {
		if err := r.SetEntryTags(ctx, entry.ID, entry.TagIDs); err != nil {
			return fmt.Errorf("knowledge entry set tags on create postgres: %w", err)
		}
	}

	return nil
}

func (r *KnowledgeEntryRepository) GetByID(ctx context.Context, id string) (*domain.KnowledgeEntry, error) {
	const query = `
	SELECT e.id, COALESCE(e.category_id, 0), e.domain_id, e.type_id, COALESCE(e.status, 'DRAFT'), e.title, COALESCE(e.slug, ''), e.summary,
	       e.content_markdown, e.entry_type, e.is_published, e.created_at, e.updated_at, e.deleted_at,
	       COALESCE(c.name, '') AS category_name, COALESCE(d.title, '') AS domain_name, COALESCE(d.color, '') AS domain_color, COALESCE(t.name, '') AS type_name
	FROM knowledge_entries e
	LEFT JOIN metadata_categories c ON c.id = e.category_id
	LEFT JOIN knowledge_domains d ON d.id = e.domain_id AND d.deleted_at IS NULL
	LEFT JOIN metadata_types t ON t.id = e.type_id
	WHERE e.id = $1 AND e.deleted_at IS NULL;
	`
	entry := &domain.KnowledgeEntry{}
	var entryType, statusStr string
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&entry.ID,
		&entry.CategoryID,
		&entry.DomainID,
		&entry.TypeID,
		&statusStr,
		&entry.Title,
		&entry.Slug,
		&entry.Summary,
		&entry.ContentMarkdown,
		&entryType,
		&entry.IsPublished,
		&entry.CreatedAt,
		&entry.UpdatedAt,
		&entry.DeletedAt,
		&entry.CategoryName,
		&entry.DomainName,
		&entry.DomainColor,
		&entry.TypeName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("knowledge entry get by id postgres: %w", err)
	}
	entry.EntryType = domain.EntryType(entryType)
	entry.Status = domain.EntryStatus(statusStr)

	tagIDs, tagNames, err := r.GetEntryTags(ctx, entry.ID)
	if err == nil {
		entry.TagIDs = tagIDs
		entry.TagNames = tagNames
	}

	return entry, nil
}

func (r *KnowledgeEntryRepository) GetBySlug(ctx context.Context, slug string) (*domain.KnowledgeEntry, error) {
	const query = `
	SELECT e.id, COALESCE(e.category_id, 0), e.domain_id, e.type_id, COALESCE(e.status, 'DRAFT'), e.title, COALESCE(e.slug, ''), e.summary,
	       e.content_markdown, e.entry_type, e.is_published, e.created_at, e.updated_at, e.deleted_at,
	       COALESCE(c.name, '') AS category_name, COALESCE(d.title, '') AS domain_name, COALESCE(d.color, '') AS domain_color, COALESCE(t.name, '') AS type_name
	FROM knowledge_entries e
	LEFT JOIN metadata_categories c ON c.id = e.category_id
	LEFT JOIN knowledge_domains d ON d.id = e.domain_id AND d.deleted_at IS NULL
	LEFT JOIN metadata_types t ON t.id = e.type_id
	WHERE e.slug = $1 AND e.deleted_at IS NULL;
	`
	entry := &domain.KnowledgeEntry{}
	var entryType, statusStr string
	err := r.db.QueryRowContext(ctx, query, slug).Scan(
		&entry.ID,
		&entry.CategoryID,
		&entry.DomainID,
		&entry.TypeID,
		&statusStr,
		&entry.Title,
		&entry.Slug,
		&entry.Summary,
		&entry.ContentMarkdown,
		&entryType,
		&entry.IsPublished,
		&entry.CreatedAt,
		&entry.UpdatedAt,
		&entry.DeletedAt,
		&entry.CategoryName,
		&entry.DomainName,
		&entry.DomainColor,
		&entry.TypeName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("knowledge entry get by slug postgres: %w", err)
	}
	entry.EntryType = domain.EntryType(entryType)
	entry.Status = domain.EntryStatus(statusStr)

	tagIDs, tagNames, err := r.GetEntryTags(ctx, entry.ID)
	if err == nil {
		entry.TagIDs = tagIDs
		entry.TagNames = tagNames
	}

	return entry, nil
}

func (r *KnowledgeEntryRepository) Update(ctx context.Context, entry *domain.KnowledgeEntry) error {
	if err := entry.Validate(); err != nil {
		return fmt.Errorf("knowledge entry validate: %w", err)
	}

	const query = `
	UPDATE knowledge_entries
	SET category_id = NULLIF($1, 0),
	    domain_id = $2,
	    type_id = $3,
	    status = $4,
	    title = $5,
	    slug = NULLIF($6, ''),
	    summary = $7,
	    content_markdown = $8,
	    entry_type = $9,
	    is_published = $10,
	    updated_at = NOW()
	WHERE id = $11 AND deleted_at IS NULL
	RETURNING updated_at;
	`
	err := r.db.QueryRowContext(ctx, query,
		entry.CategoryID,
		entry.DomainID,
		entry.TypeID,
		string(entry.Status),
		entry.Title,
		entry.Slug,
		entry.Summary,
		entry.ContentMarkdown,
		string(entry.EntryType),
		entry.IsPublished,
		entry.ID,
	).Scan(&entry.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrNotFound
		}
		return fmt.Errorf("knowledge entry update postgres: %w", err)
	}

	if entry.TagIDs != nil {
		if err := r.SetEntryTags(ctx, entry.ID, entry.TagIDs); err != nil {
			return fmt.Errorf("knowledge entry set tags on update postgres: %w", err)
		}
	}

	return nil
}

func (r *KnowledgeEntryRepository) Delete(ctx context.Context, id string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("knowledge entry delete begin tx postgres: %w", err)
	}
	defer tx.Rollback()

	// Soft-delete the entry and all its descendant chapters/pages recursively
	res, err := tx.ExecContext(ctx, `
		WITH RECURSIVE tree AS (
			SELECT id FROM knowledge_entries WHERE id = $1 AND deleted_at IS NULL
			UNION
			SELECT h.child_entry_id FROM knowledge_hierarchies h
			INNER JOIN tree t ON h.parent_entry_id = t.id OR h.parent_id = t.id
		)
		UPDATE knowledge_entries
		SET deleted_at = NOW(), updated_at = NOW()
		WHERE id IN (SELECT id FROM tree) AND deleted_at IS NULL;
	`, id)
	if err != nil {
		return fmt.Errorf("knowledge entry delete postgres: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("knowledge entry delete rows affected: %w", err)
	}
	if rows == 0 {
		return domain.ErrNotFound
	}

	// Best-effort soft-delete any revision cards linked to this book
	_, _ = tx.ExecContext(ctx, `UPDATE revision_cards SET deleted_at = NOW(), updated_at = NOW() WHERE book_id = $1 AND deleted_at IS NULL;`, id)

	return tx.Commit()
}

func (r *KnowledgeEntryRepository) ListBooksByCategory(ctx context.Context, categoryID int64) ([]domain.KnowledgeEntry, error) {
	const query = `
	SELECT e.id, COALESCE(e.category_id, 0), e.domain_id, e.type_id, COALESCE(e.status, 'DRAFT'), e.title, COALESCE(e.slug, ''), e.summary,
	       e.content_markdown, e.entry_type, e.is_published, e.created_at, e.updated_at, e.deleted_at,
	       COALESCE(c.name, '') AS category_name, COALESCE(d.title, '') AS domain_name, COALESCE(d.color, '') AS domain_color, COALESCE(t.name, '') AS type_name
	FROM knowledge_entries e
	LEFT JOIN metadata_categories c ON c.id = e.category_id
	LEFT JOIN knowledge_domains d ON d.id = e.domain_id AND d.deleted_at IS NULL
	LEFT JOIN metadata_types t ON t.id = e.type_id
	WHERE e.category_id = $1 AND e.entry_type = 'BOOK' AND e.deleted_at IS NULL
	ORDER BY e.title ASC;
	`
	rows, err := r.db.QueryContext(ctx, query, categoryID)
	if err != nil {
		return nil, fmt.Errorf("knowledge entry list books by category postgres: %w", err)
	}
	defer rows.Close()

	return r.scanEntries(rows)
}

func (r *KnowledgeEntryRepository) ListAllBooks(ctx context.Context) ([]domain.KnowledgeEntry, error) {
	const query = `
	SELECT e.id, COALESCE(e.category_id, 0), e.domain_id, e.type_id, COALESCE(e.status, 'DRAFT'), e.title, COALESCE(e.slug, ''), e.summary,
	       e.content_markdown, e.entry_type, e.is_published, e.created_at, e.updated_at, e.deleted_at,
	       COALESCE(c.name, '') AS category_name, COALESCE(d.title, '') AS domain_name, COALESCE(d.color, '') AS domain_color, COALESCE(t.name, '') AS type_name
	FROM knowledge_entries e
	LEFT JOIN metadata_categories c ON c.id = e.category_id
	LEFT JOIN knowledge_domains d ON d.id = e.domain_id AND d.deleted_at IS NULL
	LEFT JOIN metadata_types t ON t.id = e.type_id
	WHERE e.entry_type = 'BOOK' AND e.deleted_at IS NULL
	ORDER BY e.display_order ASC, e.title ASC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("knowledge entry list all books postgres: %w", err)
	}
	defer rows.Close()

	return r.scanEntries(rows)
}

func (r *KnowledgeEntryRepository) ListAll(ctx context.Context) ([]domain.KnowledgeEntry, error) {
	const query = `
	SELECT e.id, COALESCE(e.category_id, 0), e.domain_id, e.type_id, COALESCE(e.status, 'DRAFT'), e.title, COALESCE(e.slug, ''), e.summary,
	       e.content_markdown, e.entry_type, e.is_published, e.created_at, e.updated_at, e.deleted_at,
	       COALESCE(c.name, '') AS category_name, COALESCE(d.title, '') AS domain_name, COALESCE(d.color, '') AS domain_color, COALESCE(t.name, '') AS type_name
	FROM knowledge_entries e
	LEFT JOIN metadata_categories c ON c.id = e.category_id
	LEFT JOIN knowledge_domains d ON d.id = e.domain_id AND d.deleted_at IS NULL
	LEFT JOIN metadata_types t ON t.id = e.type_id
	WHERE e.deleted_at IS NULL
	ORDER BY e.title ASC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("knowledge entry list all postgres: %w", err)
	}
	defer rows.Close()

	return r.scanEntries(rows)
}

func (r *KnowledgeEntryRepository) ListFiltered(ctx context.Context, filter domain.EntryFilter) ([]domain.KnowledgeEntry, error) {
	var conditions []string
	var args []any
	argIdx := 1

	conditions = append(conditions, "e.deleted_at IS NULL")

	if filter.CategoryID != nil && *filter.CategoryID > 0 {
		conditions = append(conditions, "e.category_id = $"+strconv.Itoa(argIdx))
		args = append(args, *filter.CategoryID)
		argIdx++
	}

	if filter.TypeID != nil && *filter.TypeID > 0 {
		conditions = append(conditions, "e.type_id = $"+strconv.Itoa(argIdx))
		args = append(args, *filter.TypeID)
		argIdx++
	}

	if filter.Status != nil && *filter.Status != "" {
		conditions = append(conditions, "e.status = $"+strconv.Itoa(argIdx))
		args = append(args, string(*filter.Status))
		argIdx++
	}

	if filter.EntryType != nil && *filter.EntryType != "" {
		conditions = append(conditions, "e.entry_type = $"+strconv.Itoa(argIdx))
		args = append(args, string(*filter.EntryType))
		argIdx++
	}

	if filter.TagID != nil && *filter.TagID > 0 {
		conditions = append(conditions, "EXISTS (SELECT 1 FROM knowledge_entry_tags ket WHERE ket.entry_id = e.id AND ket.tag_id = $"+strconv.Itoa(argIdx)+")")
		args = append(args, *filter.TagID)
		argIdx++
	}

	query := `
	SELECT e.id, COALESCE(e.category_id, 0), e.domain_id, e.type_id, COALESCE(e.status, 'DRAFT'), e.title, COALESCE(e.slug, ''), e.summary,
	       e.content_markdown, e.entry_type, e.is_published, e.created_at, e.updated_at, e.deleted_at,
	       COALESCE(c.name, '') AS category_name, COALESCE(d.title, '') AS domain_name, COALESCE(d.color, '') AS domain_color, COALESCE(t.name, '') AS type_name
	FROM knowledge_entries e
	LEFT JOIN metadata_categories c ON c.id = e.category_id
	LEFT JOIN knowledge_domains d ON d.id = e.domain_id AND d.deleted_at IS NULL
	LEFT JOIN metadata_types t ON t.id = e.type_id
	WHERE ` + strings.Join(conditions, " AND ") + `
	ORDER BY e.title ASC;
	`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("knowledge entry list filtered postgres: %w", err)
	}
	defer rows.Close()

	return r.scanEntries(rows)
}

func (r *KnowledgeEntryRepository) GetEntryTags(ctx context.Context, entryID string) ([]int64, []string, error) {
	const query = `
	SELECT t.id, t.name
	FROM knowledge_entry_tags ket
	INNER JOIN metadata_tags t ON t.id = ket.tag_id
	WHERE ket.entry_id = $1
	ORDER BY t.name ASC;
	`
	rows, err := r.db.QueryContext(ctx, query, entryID)
	if err != nil {
		return nil, nil, fmt.Errorf("get entry tags postgres: %w", err)
	}
	defer rows.Close()

	var tagIDs []int64
	var tagNames []string
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, nil, err
		}
		tagIDs = append(tagIDs, id)
		tagNames = append(tagNames, name)
	}
	return tagIDs, tagNames, rows.Err()
}

func (r *KnowledgeEntryRepository) SetEntryTags(ctx context.Context, entryID string, tagIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("set entry tags begin tx postgres: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM knowledge_entry_tags WHERE entry_id = $1`, entryID); err != nil {
		return fmt.Errorf("delete old entry tags postgres: %w", err)
	}

	if len(tagIDs) > 0 {
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO knowledge_entry_tags (entry_id, tag_id, created_at) VALUES ($1, $2, NOW()) ON CONFLICT DO NOTHING`)
		if err != nil {
			return fmt.Errorf("prepare insert entry tags postgres: %w", err)
		}
		defer stmt.Close()

		for _, tagID := range tagIDs {
			if tagID <= 0 {
				continue
			}
			if _, err := stmt.ExecContext(ctx, entryID, tagID); err != nil {
				return fmt.Errorf("insert entry tag postgres (entry %s, tag %d): %w", entryID, tagID, err)
			}
		}
	}

	return tx.Commit()
}

func (r *KnowledgeEntryRepository) scanEntries(rows *sql.Rows) ([]domain.KnowledgeEntry, error) {
	items := make([]domain.KnowledgeEntry, 0)
	for rows.Next() {
		var entry domain.KnowledgeEntry
		var entryType, statusStr string
		if err := rows.Scan(
			&entry.ID,
			&entry.CategoryID,
			&entry.DomainID,
			&entry.TypeID,
			&statusStr,
			&entry.Title,
			&entry.Slug,
			&entry.Summary,
			&entry.ContentMarkdown,
			&entryType,
			&entry.IsPublished,
			&entry.CreatedAt,
			&entry.UpdatedAt,
			&entry.DeletedAt,
			&entry.CategoryName,
			&entry.DomainName,
			&entry.DomainColor,
			&entry.TypeName,
		); err != nil {
			return nil, fmt.Errorf("scan knowledge entry postgres: %w", err)
		}
		entry.EntryType = domain.EntryType(entryType)
		entry.Status = domain.EntryStatus(statusStr)
		items = append(items, entry)
	}
	return items, rows.Err()
}

func (r *KnowledgeEntryRepository) ReorderBooks(ctx context.Context, domainID string, orderedIDs []string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("knowledge entry reorder books begin tx postgres: %w", err)
	}
	defer tx.Rollback()

	const query = `
	UPDATE knowledge_entries
	SET domain_id = $1, display_order = $2, updated_at = NOW()
	WHERE id = $3 AND entry_type = 'BOOK' AND deleted_at IS NULL;
	`
	for idx, id := range orderedIDs {
		if id == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, query, domainID, idx+1, id); err != nil {
			return fmt.Errorf("knowledge entry reorder books exec postgres: %w", err)
		}
	}
	return tx.Commit()
}
