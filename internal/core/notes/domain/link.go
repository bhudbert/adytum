package domain

import (
	"context"
	"time"
)

const (
	TargetTypeKnowledgeEntry = "knowledge_entry"
	TargetTypePerson         = "person"
	TargetTypeProject        = "project"
	TargetTypeTask           = "task"
)

type KnowledgeLink struct {
	ID           int64     `json:"id"`
	SourceID     int64     `json:"source_id"`
	TargetType   string    `json:"target_type"` // "knowledge_entry", "person", "project", "task"
	TargetID     int64     `json:"target_id"`
	RelationType string    `json:"relation_type"` // "compatible_with", "used_by", "repaired_in", "author", "related_to", etc.
	Notes        string    `json:"notes"`
	CreatedAt    time.Time `json:"created_at"`

	// Enriched fields for presentation
	TargetTitle string `json:"target_title,omitempty"`
}

type KnowledgeLinkRepository interface {
	Create(ctx context.Context, link *KnowledgeLink) error
	GetByID(ctx context.Context, id int64) (*KnowledgeLink, error)
	ListBySourceID(ctx context.Context, sourceID int64) ([]KnowledgeLink, error)
	ListByTarget(ctx context.Context, targetType string, targetID int64) ([]KnowledgeLink, error)
	Delete(ctx context.Context, id int64) error
	DeleteBySourceID(ctx context.Context, sourceID int64) error
}
