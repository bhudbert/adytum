package domain

import (
	"context"
	"errors"
	"html/template"
	"regexp"
	"strings"
	"time"
)

var (
	ErrNotFound     = errors.New("knowledge entity not found")
	ErrInvalidEntry = errors.New("knowledge entry input is incomplete or invalid")
	ErrInvalidSlug  = errors.New("slug format is invalid (only lowercase alphanumeric and hyphens)")
)

type EntryType string

const (
	EntryTypeSpecSheet EntryType = "SPEC_SHEET"
	EntryTypeArticle   EntryType = "ARTICLE"
	EntryTypeCourse    EntryType = "COURSE"
	EntryTypeChapter   EntryType = "CHAPTER"
)

func (et EntryType) IsValid() bool {
	switch et {
	case EntryTypeSpecSheet, EntryTypeArticle, EntryTypeCourse, EntryTypeChapter:
		return true
	default:
		return false
	}
}

type KnowledgeEntry struct {
	ID              int64                `json:"id"`
	Title           string               `json:"title"`
	CategoryID      int64                `json:"category_id"`
	TypeID          int64                `json:"type_id"`
	Slug            string               `json:"slug"`
	Summary         string               `json:"summary"`
	ContentMarkdown string               `json:"content_markdown"`
	ContentHTML     template.HTML        `json:"content_html,omitempty"`
	EntryType       EntryType            `json:"entry_type"`
	IsPublished     bool                 `json:"is_published"`
	PropertyValues  []EntryPropertyValue `json:"property_values,omitempty"`
	Links           []KnowledgeLink      `json:"links,omitempty"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`

	// CategoryName enriched for display
	CategoryName string `json:"category_name,omitempty"`
	// TypeName enriched for display
	TypeName string `json:"type_name,omitempty"`
}

var slugRegex = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var nonAlphaNumRegex = regexp.MustCompile(`[^a-z0-9]+`)

func (e *KnowledgeEntry) GenerateSlug() string {
	if strings.TrimSpace(e.Slug) != "" {
		return e.Slug
	}

	slug := strings.ToLower(strings.TrimSpace(e.Title))
	slug = strings.ReplaceAll(slug, "é", "e")
	slug = strings.ReplaceAll(slug, "è", "e")
	slug = strings.ReplaceAll(slug, "ê", "e")
	slug = strings.ReplaceAll(slug, "ë", "e")
	slug = strings.ReplaceAll(slug, "à", "a")
	slug = strings.ReplaceAll(slug, "â", "a")
	slug = strings.ReplaceAll(slug, "ä", "a")
	slug = strings.ReplaceAll(slug, "ù", "u")
	slug = strings.ReplaceAll(slug, "û", "u")
	slug = strings.ReplaceAll(slug, "ü", "u")
	slug = strings.ReplaceAll(slug, "ô", "o")
	slug = strings.ReplaceAll(slug, "ö", "o")
	slug = strings.ReplaceAll(slug, "î", "i")
	slug = strings.ReplaceAll(slug, "ï", "i")
	slug = strings.ReplaceAll(slug, "ç", "c")

	slug = nonAlphaNumRegex.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")

	if slug == "" {
		slug = "entry"
	}
	e.Slug = slug
	return slug
}

func (e *KnowledgeEntry) Validate() error {
	e.Title = strings.TrimSpace(e.Title)
	if e.Title == "" {
		return ErrInvalidEntry
	}

	if e.EntryType == "" {
		e.EntryType = EntryTypeSpecSheet
	} else if !e.EntryType.IsValid() {
		return errors.New("invalid entry type: " + string(e.EntryType))
	}

	if e.Slug == "" {
		e.GenerateSlug()
	} else {
		e.Slug = strings.ToLower(strings.TrimSpace(e.Slug))
		if !slugRegex.MatchString(e.Slug) {
			return ErrInvalidSlug
		}
	}

	return nil
}

func (e *KnowledgeEntry) Publish() {
	e.IsPublished = true
}

func (e *KnowledgeEntry) Unpublish() {
	e.IsPublished = false
}

type KnowledgeEntryRepository interface {
	Create(ctx context.Context, entry *KnowledgeEntry) error
	GetByID(ctx context.Context, id int64) (*KnowledgeEntry, error)
	GetBySlug(ctx context.Context, slug string) (*KnowledgeEntry, error)
	List(ctx context.Context) ([]KnowledgeEntry, error)
	ListByCategory(ctx context.Context, categoryID int64) ([]KnowledgeEntry, error)
	ListByType(ctx context.Context, entryType EntryType) ([]KnowledgeEntry, error)
	ListPublished(ctx context.Context) ([]KnowledgeEntry, error)
	Update(ctx context.Context, entry *KnowledgeEntry) error
	Delete(ctx context.Context, id int64) error
}
