package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrNotFound       = errors.New("knowledge entry not found")
	ErrInvalidEntry   = errors.New("knowledge entry input is invalid or incomplete")
	ErrParentNotFound = errors.New("parent entry not found")
	ErrHierarchyCycle = errors.New("hierarchy cycle detected")
)

type EntryType string

const (
	EntryTypeBook    EntryType = "BOOK"
	EntryTypeChapter EntryType = "CHAPTER"
	EntryTypePage    EntryType = "PAGE"
)

func (t EntryType) IsValid() bool {
	switch t {
	case EntryTypeBook, EntryTypeChapter, EntryTypePage:
		return true
	default:
		return false
	}
}

type EntryStatus string

const (
	StatusDraft     EntryStatus = "DRAFT"
	StatusReview    EntryStatus = "REVIEW"
	StatusCompleted EntryStatus = "COMPLETED"
)

func (s EntryStatus) IsValid() bool {
	switch s {
	case StatusDraft, StatusReview, StatusCompleted:
		return true
	default:
		return false
	}
}

type KnowledgeEntry struct {
	ID              string       `json:"id"`
	CategoryID      int64        `json:"category_id"`
	DomainID        *string      `json:"domain_id,omitempty"`
	TypeID          *int64       `json:"type_id,omitempty"`
	Status          EntryStatus  `json:"status"`
	Title           string       `json:"title"`
	Slug            string       `json:"slug"`
	Summary         string       `json:"summary"`
	ContentMarkdown string       `json:"content_markdown"`
	EntryType       EntryType    `json:"entry_type"`
	IsPublished     bool         `json:"is_published"`
	DisplayOrder    int          `json:"display_order"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
	DeletedAt       *time.Time   `json:"deleted_at,omitempty"`

	CategoryName string   `json:"category_name,omitempty"`
	DomainName   string   `json:"domain_name,omitempty"`
	DomainColor  string   `json:"domain_color,omitempty"`
	TypeName     string   `json:"type_name,omitempty"`
	TagIDs       []int64  `json:"tag_ids,omitempty"`
	TagNames     []string `json:"tag_names,omitempty"`
}

func (e *KnowledgeEntry) Validate() error {
	e.Title = strings.TrimSpace(e.Title)
	if e.Title == "" {
		return errors.New("title is required")
	}
	if !e.EntryType.IsValid() {
		return errors.New("invalid entry type")
	}
	if e.Status == "" {
		e.Status = StatusDraft
	}
	if !e.Status.IsValid() {
		return errors.New("invalid status: must be DRAFT, REVIEW, or COMPLETED")
	}
	return nil
}
