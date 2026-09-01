package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"adytum/internal/core/knowledge/domain"
	"adytum/internal/shared/sqlite"
)

type KnowledgeEntryRepository struct {
	db *sql.DB
}

func NewKnowledgeEntryRepository(db *sql.DB) *KnowledgeEntryRepository {
	return &KnowledgeEntryRepository{db: db}
}

func (r *KnowledgeEntryRepository) Create(ctx context.Context, entry *domain.KnowledgeEntry) error {
	if err := entry.Validate(); err != nil {
		return fmt.Errorf("repo knowledge create sqlite: validation: %w", err)
	}

	const query = `
		INSERT INTO knowledge_entries (title, category_id, type_id, slug, summary, content_markdown, entry_type, is_published, created_at, updated_at)
		VALUES (?, NULLIF(?, 0), NULLIF(?, 0), NULLIF(?, ''), ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id, created_at, updated_at;
	`
	isPubInt := 0
	if entry.IsPublished {
		isPubInt = 1
	}

	var createdAt, updatedAt any
	err := r.db.QueryRowContext(ctx, query,
		entry.Title,
		entry.CategoryID,
		entry.TypeID,
		entry.Slug,
		entry.Summary,
		entry.ContentMarkdown,
		string(entry.EntryType),
		isPubInt,
	).Scan(&entry.ID, &createdAt, &updatedAt)

	if err != nil {
		return fmt.Errorf("repo knowledge create sqlite: %w", err)
	}

	entry.CreatedAt = sqlite.ParseTime(createdAt)
	entry.UpdatedAt = sqlite.ParseTime(updatedAt)
	return nil
}

func (r *KnowledgeEntryRepository) GetByID(ctx context.Context, id int64) (*domain.KnowledgeEntry, error) {
	const query = `
		SELECT e.id, e.title, COALESCE(e.category_id, 0), COALESCE(e.type_id, 0), COALESCE(e.slug, ''), e.summary,
		       COALESCE(e.content_markdown, ''), COALESCE(e.entry_type, 'SPEC_SHEET'),
		       COALESCE(e.is_published, 0), e.created_at, e.updated_at,
		       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
		FROM knowledge_entries e
		LEFT JOIN metadata_categories c ON c.id = e.category_id
		LEFT JOIN metadata_types t ON t.id = e.type_id
		WHERE e.id = ?;
	`
	entry := &domain.KnowledgeEntry{}
	var entryType string
	var isPubInt int
	var createdAt, updatedAt any

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&entry.ID,
		&entry.Title,
		&entry.CategoryID,
		&entry.TypeID,
		&entry.Slug,
		&entry.Summary,
		&entry.ContentMarkdown,
		&entryType,
		&isPubInt,
		&createdAt,
		&updatedAt,
		&entry.CategoryName,
		&entry.TypeName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repo knowledge get sqlite: not found: %w", sql.ErrNoRows)
		}
		return nil, fmt.Errorf("repo knowledge get sqlite: %w", err)
	}

	entry.EntryType = domain.EntryType(entryType)
	entry.IsPublished = isPubInt == 1
	entry.CreatedAt = sqlite.ParseTime(createdAt)
	entry.UpdatedAt = sqlite.ParseTime(updatedAt)
	return entry, nil
}

func (r *KnowledgeEntryRepository) GetBySlug(ctx context.Context, slug string) (*domain.KnowledgeEntry, error) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return nil, domain.ErrNotFound
	}

	const query = `
		SELECT e.id, e.title, COALESCE(e.category_id, 0), COALESCE(e.type_id, 0), COALESCE(e.slug, ''), e.summary,
		       COALESCE(e.content_markdown, ''), COALESCE(e.entry_type, 'SPEC_SHEET'),
		       COALESCE(e.is_published, 0), e.created_at, e.updated_at,
		       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
		FROM knowledge_entries e
		LEFT JOIN metadata_categories c ON c.id = e.category_id
		LEFT JOIN metadata_types t ON t.id = e.type_id
		WHERE e.slug = ?;
	`
	entry := &domain.KnowledgeEntry{}
	var entryType string
	var isPubInt int
	var createdAt, updatedAt any

	err := r.db.QueryRowContext(ctx, query, slug).Scan(
		&entry.ID,
		&entry.Title,
		&entry.CategoryID,
		&entry.TypeID,
		&entry.Slug,
		&entry.Summary,
		&entry.ContentMarkdown,
		&entryType,
		&isPubInt,
		&createdAt,
		&updatedAt,
		&entry.CategoryName,
		&entry.TypeName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repo knowledge get by slug sqlite: not found: %w", sql.ErrNoRows)
		}
		return nil, fmt.Errorf("repo knowledge get by slug sqlite: %w", err)
	}

	entry.EntryType = domain.EntryType(entryType)
	entry.IsPublished = isPubInt == 1
	entry.CreatedAt = sqlite.ParseTime(createdAt)
	entry.UpdatedAt = sqlite.ParseTime(updatedAt)
	return entry, nil
}

func (r *KnowledgeEntryRepository) List(ctx context.Context) ([]domain.KnowledgeEntry, error) {
	const query = `
		SELECT e.id, e.title, COALESCE(e.category_id, 0), COALESCE(e.type_id, 0), COALESCE(e.slug, ''), e.summary,
		       COALESCE(e.content_markdown, ''), COALESCE(e.entry_type, 'SPEC_SHEET'),
		       COALESCE(e.is_published, 0), e.created_at, e.updated_at,
		       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
		FROM knowledge_entries e
		LEFT JOIN metadata_categories c ON c.id = e.category_id
		LEFT JOIN metadata_types t ON t.id = e.type_id
		ORDER BY e.created_at DESC, e.id DESC;
	`
	return r.queryEntries(ctx, query)
}

func (r *KnowledgeEntryRepository) ListByCategory(ctx context.Context, categoryID int64) ([]domain.KnowledgeEntry, error) {
	const query = `
		SELECT e.id, e.title, COALESCE(e.category_id, 0), COALESCE(e.type_id, 0), COALESCE(e.slug, ''), e.summary,
		       COALESCE(e.content_markdown, ''), COALESCE(e.entry_type, 'SPEC_SHEET'),
		       COALESCE(e.is_published, 0), e.created_at, e.updated_at,
		       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
		FROM knowledge_entries e
		LEFT JOIN metadata_categories c ON c.id = e.category_id
		LEFT JOIN metadata_types t ON t.id = e.type_id
		WHERE e.category_id = ?
		ORDER BY e.created_at DESC, e.id DESC;
	`
	return r.queryEntries(ctx, query, categoryID)
}

func (r *KnowledgeEntryRepository) ListByType(ctx context.Context, entryType domain.EntryType) ([]domain.KnowledgeEntry, error) {
	const query = `
		SELECT e.id, e.title, COALESCE(e.category_id, 0), COALESCE(e.type_id, 0), COALESCE(e.slug, ''), e.summary,
		       COALESCE(e.content_markdown, ''), COALESCE(e.entry_type, 'SPEC_SHEET'),
		       COALESCE(e.is_published, 0), e.created_at, e.updated_at,
		       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
		FROM knowledge_entries e
		LEFT JOIN metadata_categories c ON c.id = e.category_id
		LEFT JOIN metadata_types t ON t.id = e.type_id
		WHERE e.entry_type = ?
		ORDER BY e.created_at DESC, e.id DESC;
	`
	return r.queryEntries(ctx, query, string(entryType))
}

func (r *KnowledgeEntryRepository) ListPublished(ctx context.Context) ([]domain.KnowledgeEntry, error) {
	const query = `
		SELECT e.id, e.title, COALESCE(e.category_id, 0), COALESCE(e.type_id, 0), COALESCE(e.slug, ''), e.summary,
		       COALESCE(e.content_markdown, ''), COALESCE(e.entry_type, 'SPEC_SHEET'),
		       COALESCE(e.is_published, 0), e.created_at, e.updated_at,
		       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
		FROM knowledge_entries e
		LEFT JOIN metadata_categories c ON c.id = e.category_id
		LEFT JOIN metadata_types t ON t.id = e.type_id
		WHERE e.is_published = 1
		ORDER BY e.created_at DESC, e.id DESC;
	`
	return r.queryEntries(ctx, query)
}

func (r *KnowledgeEntryRepository) queryEntries(ctx context.Context, query string, args ...any) ([]domain.KnowledgeEntry, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("repo knowledge list sqlite: %w", err)
	}
	defer rows.Close()

	var entries []domain.KnowledgeEntry
	for rows.Next() {
		var entry domain.KnowledgeEntry
		var entryType string
		var isPubInt int
		var createdAt, updatedAt any

		err := rows.Scan(
			&entry.ID,
			&entry.Title,
			&entry.CategoryID,
			&entry.TypeID,
			&entry.Slug,
			&entry.Summary,
			&entry.ContentMarkdown,
			&entryType,
			&isPubInt,
			&createdAt,
			&updatedAt,
			&entry.CategoryName,
			&entry.TypeName,
		)
		if err != nil {
			return nil, fmt.Errorf("repo knowledge scan sqlite: %w", err)
		}
		entry.EntryType = domain.EntryType(entryType)
		entry.IsPublished = isPubInt == 1
		entry.CreatedAt = sqlite.ParseTime(createdAt)
		entry.UpdatedAt = sqlite.ParseTime(updatedAt)
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo knowledge rows err sqlite: %w", err)
	}
	return entries, nil
}

func (r *KnowledgeEntryRepository) Update(ctx context.Context, entry *domain.KnowledgeEntry) error {
	if err := entry.Validate(); err != nil {
		return fmt.Errorf("repo knowledge update sqlite: validation: %w", err)
	}

	const query = `
		UPDATE knowledge_entries
		SET title = ?, category_id = NULLIF(?, 0), type_id = NULLIF(?, 0), slug = NULLIF(?, ''), summary = ?,
		    content_markdown = ?, entry_type = ?, is_published = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
		RETURNING updated_at;
	`
	isPubInt := 0
	if entry.IsPublished {
		isPubInt = 1
	}

	var updatedAt any
	err := r.db.QueryRowContext(ctx, query,
		entry.Title,
		entry.CategoryID,
		entry.TypeID,
		entry.Slug,
		entry.Summary,
		entry.ContentMarkdown,
		string(entry.EntryType),
		isPubInt,
		entry.ID,
	).Scan(&updatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("repo knowledge update sqlite: not found: %w", sql.ErrNoRows)
		}
		return fmt.Errorf("repo knowledge update sqlite: %w", err)
	}

	entry.UpdatedAt = sqlite.ParseTime(updatedAt)
	return nil
}

func (r *KnowledgeEntryRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM knowledge_entries WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repo knowledge delete sqlite: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo knowledge delete rows sqlite: %w", err)
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
