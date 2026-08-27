package domain

import (
	"context"
	"time"
)

type EntryPropertyValue struct {
	ID                int64     `json:"id"`
	EntryID           int64     `json:"entry_id"`
	FieldDefinitionID int64     `json:"field_definition_id,omitempty"`
	Key               string    `json:"key"`
	Value             string    `json:"value"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	// Enriched fields for display
	Label       string   `json:"label,omitempty"`
	DataType    DataType `json:"data_type,omitempty"`
	Required    bool     `json:"required,omitempty"`
	EnumOptions string   `json:"enum_options,omitempty"`
}

type EntryPropertyValueRepository interface {
	ListByEntryID(ctx context.Context, entryID int64) ([]EntryPropertyValue, error)
	GetByID(ctx context.Context, id int64) (*EntryPropertyValue, error)
	Save(ctx context.Context, prop *EntryPropertyValue) error
	BatchSave(ctx context.Context, entryID int64, props []EntryPropertyValue) error
	Delete(ctx context.Context, id int64) error
	DeleteByEntryID(ctx context.Context, entryID int64) error
}
