package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
		return fmt.Errorf("repo knowledge create: validation: %w", err)
	}

	query := `
		INSERT INTO knowledge_entries (title, category_id, type_id, slug, summary, content_markdown, entry_type, is_published, created_at, updated_at)
		VALUES ($1, NULLIF($2, 0), NULLIF($3, 0), NULLIF($4, ''), $5, $6, $7, $8, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRowContext(ctx, query,
		entry.Title,
		entry.CategoryID,
		entry.TypeID,
		entry.Slug,
		entry.Summary,
		entry.ContentMarkdown,
		string(entry.EntryType),
		entry.IsPublished,
	).Scan(&entry.ID, &entry.CreatedAt, &entry.UpdatedAt)

	if err != nil {
		return fmt.Errorf("repo knowledge create: %w", err)
	}
	return nil
}

func (r *KnowledgeEntryRepository) GetByID(ctx context.Context, id int64) (*domain.KnowledgeEntry, error) {
	query := `
		SELECT e.id, e.title, COALESCE(e.category_id, 0), COALESCE(e.type_id, 0), COALESCE(e.slug, ''), e.summary,
		       COALESCE(e.content_markdown, ''), COALESCE(e.entry_type, 'SPEC_SHEET'),
		       COALESCE(e.is_published, false), e.created_at, e.updated_at,
		       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
		FROM knowledge_entries e
		LEFT JOIN metadata_categories c ON c.id = e.category_id
		LEFT JOIN metadata_types t ON t.id = e.type_id
		WHERE e.id = $1
	`
	entry := &domain.KnowledgeEntry{}
	var entryType string
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&entry.ID,
		&entry.Title,
		&entry.CategoryID,
		&entry.TypeID,
		&entry.Slug,
		&entry.Summary,
		&entry.ContentMarkdown,
		&entryType,
		&entry.IsPublished,
		&entry.CreatedAt,
		&entry.UpdatedAt,
		&entry.CategoryName,
		&entry.TypeName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repo knowledge get: not found: %w", sql.ErrNoRows)
		}
		return nil, fmt.Errorf("repo knowledge get: %w", err)
	}
	entry.EntryType = domain.EntryType(entryType)
	return entry, nil
}

func (r *KnowledgeEntryRepository) GetBySlug(ctx context.Context, slug string) (*domain.KnowledgeEntry, error) {
	query := `
		SELECT e.id, e.title, COALESCE(e.category_id, 0), COALESCE(e.type_id, 0), COALESCE(e.slug, ''), e.summary,
		       COALESCE(e.content_markdown, ''), COALESCE(e.entry_type, 'SPEC_SHEET'),
		       COALESCE(e.is_published, false), e.created_at, e.updated_at,
		       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
		FROM knowledge_entries e
		LEFT JOIN metadata_categories c ON c.id = e.category_id
		LEFT JOIN metadata_types t ON t.id = e.type_id
		WHERE e.slug = $1
	`
	entry := &domain.KnowledgeEntry{}
	var entryType string
	err := r.db.QueryRowContext(ctx, query, strings.TrimSpace(slug)).Scan(
		&entry.ID,
		&entry.Title,
		&entry.CategoryID,
		&entry.TypeID,
		&entry.Slug,
		&entry.Summary,
		&entry.ContentMarkdown,
		&entryType,
		&entry.IsPublished,
		&entry.CreatedAt,
		&entry.UpdatedAt,
		&entry.CategoryName,
		&entry.TypeName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repo knowledge get by slug: not found: %w", sql.ErrNoRows)
		}
		return nil, fmt.Errorf("repo knowledge get by slug: %w", err)
	}
	entry.EntryType = domain.EntryType(entryType)
	return entry, nil
}

func (r *KnowledgeEntryRepository) List(ctx context.Context) ([]domain.KnowledgeEntry, error) {
	query := `
		SELECT e.id, e.title, COALESCE(e.category_id, 0), COALESCE(e.type_id, 0), COALESCE(e.slug, ''), e.summary,
		       COALESCE(e.content_markdown, ''), COALESCE(e.entry_type, 'SPEC_SHEET'),
		       COALESCE(e.is_published, false), e.created_at, e.updated_at,
		       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
		FROM knowledge_entries e
		LEFT JOIN metadata_categories c ON c.id = e.category_id
		LEFT JOIN metadata_types t ON t.id = e.type_id
		ORDER BY e.updated_at DESC, e.id DESC
	`
	return r.queryList(ctx, query)
}

func (r *KnowledgeEntryRepository) ListByCategory(ctx context.Context, categoryID int64) ([]domain.KnowledgeEntry, error) {
	query := `
		SELECT e.id, e.title, COALESCE(e.category_id, 0), COALESCE(e.type_id, 0), COALESCE(e.slug, ''), e.summary,
		       COALESCE(e.content_markdown, ''), COALESCE(e.entry_type, 'SPEC_SHEET'),
		       COALESCE(e.is_published, false), e.created_at, e.updated_at,
		       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
		FROM knowledge_entries e
		LEFT JOIN metadata_categories c ON c.id = e.category_id
		LEFT JOIN metadata_types t ON t.id = e.type_id
		WHERE e.category_id = $1
		ORDER BY e.updated_at DESC, e.id DESC
	`
	return r.queryList(ctx, query, categoryID)
}

func (r *KnowledgeEntryRepository) ListByType(ctx context.Context, entryType domain.EntryType) ([]domain.KnowledgeEntry, error) {
	query := `
		SELECT e.id, e.title, COALESCE(e.category_id, 0), COALESCE(e.type_id, 0), COALESCE(e.slug, ''), e.summary,
		       COALESCE(e.content_markdown, ''), COALESCE(e.entry_type, 'SPEC_SHEET'),
		       COALESCE(e.is_published, false), e.created_at, e.updated_at,
		       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
		FROM knowledge_entries e
		LEFT JOIN metadata_categories c ON c.id = e.category_id
		LEFT JOIN metadata_types t ON t.id = e.type_id
		WHERE e.entry_type = $1
		ORDER BY e.updated_at DESC, e.id DESC
	`
	return r.queryList(ctx, query, string(entryType))
}

func (r *KnowledgeEntryRepository) ListPublished(ctx context.Context) ([]domain.KnowledgeEntry, error) {
	query := `
		SELECT e.id, e.title, COALESCE(e.category_id, 0), COALESCE(e.type_id, 0), COALESCE(e.slug, ''), e.summary,
		       COALESCE(e.content_markdown, ''), COALESCE(e.entry_type, 'SPEC_SHEET'),
		       COALESCE(e.is_published, false), e.created_at, e.updated_at,
		       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
		FROM knowledge_entries e
		LEFT JOIN metadata_categories c ON c.id = e.category_id
		LEFT JOIN metadata_types t ON t.id = e.type_id
		WHERE e.is_published = TRUE
		ORDER BY e.updated_at DESC, e.id DESC
	`
	return r.queryList(ctx, query)
}

func (r *KnowledgeEntryRepository) queryList(ctx context.Context, query string, args ...any) ([]domain.KnowledgeEntry, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("repo knowledge query list: %w", err)
	}
	defer rows.Close()

	var entries []domain.KnowledgeEntry
	for rows.Next() {
		var entry domain.KnowledgeEntry
		var entryType string
		if err := rows.Scan(
			&entry.ID,
			&entry.Title,
			&entry.CategoryID,
			&entry.TypeID,
			&entry.Slug,
			&entry.Summary,
			&entry.ContentMarkdown,
			&entryType,
			&entry.IsPublished,
			&entry.CreatedAt,
			&entry.UpdatedAt,
			&entry.CategoryName,
			&entry.TypeName,
		); err != nil {
			return nil, fmt.Errorf("repo knowledge list scan: %w", err)
		}
		entry.EntryType = domain.EntryType(entryType)
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo knowledge list rows: %w", err)
	}
	return entries, nil
}

func (r *KnowledgeEntryRepository) Update(ctx context.Context, entry *domain.KnowledgeEntry) error {
	if err := entry.Validate(); err != nil {
		return fmt.Errorf("repo knowledge update: validation: %w", err)
	}

	query := `
		UPDATE knowledge_entries
		SET title = $1, category_id = NULLIF($2, 0), type_id = NULLIF($3, 0), slug = NULLIF($4, ''),
		    summary = $5, content_markdown = $6, entry_type = $7, is_published = $8,
		    updated_at = NOW()
		WHERE id = $9
		RETURNING updated_at
	`
	err := r.db.QueryRowContext(ctx, query,
		entry.Title,
		entry.CategoryID,
		entry.TypeID,
		entry.Slug,
		entry.Summary,
		entry.ContentMarkdown,
		string(entry.EntryType),
		entry.IsPublished,
		entry.ID,
	).Scan(&entry.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("repo knowledge update: not found: %w", sql.ErrNoRows)
		}
		return fmt.Errorf("repo knowledge update: %w", err)
	}
	return nil
}

func (r *KnowledgeEntryRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM knowledge_entries WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repo knowledge delete: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo knowledge delete rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("repo knowledge delete: not found: %w", sql.ErrNoRows)
	}
	return nil
}
