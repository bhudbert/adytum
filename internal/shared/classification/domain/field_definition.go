package domain

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	ErrInvalidFieldKey   = errors.New("field key is invalid: must be 1-50 characters, letters, digits, or underscores")
	ErrInvalidLabel      = errors.New("label is required: must be 1-100 characters")
	ErrInvalidFieldType  = errors.New("invalid field type")
	ErrSelectNeedsOption = errors.New("field type SELECT requires at least one valid option")
	ErrFieldNotFound     = errors.New("field definition not found")
)

type FieldType string

const (
	FieldTypeString   FieldType = "STRING"
	FieldTypeInt      FieldType = "INT"
	FieldTypeFloat    FieldType = "FLOAT"
	FieldTypeBoolean  FieldType = "BOOLEAN"
	FieldTypeSelect   FieldType = "SELECT"
	FieldTypeLongText FieldType = "LONG_TEXT"
)

func (ft FieldType) IsValid() bool {
	switch ft {
	case FieldTypeString, FieldTypeInt, FieldTypeFloat, FieldTypeBoolean, FieldTypeSelect, FieldTypeLongText:
		return true
	default:
		return false
	}
}

type FieldDefinition struct {
	ID           int64     `json:"id"`
	CategoryID   int64     `json:"category_id"`
	FieldKey     string    `json:"field_key"`
	Label        string    `json:"label"`
	FieldType    FieldType `json:"field_type"`
	Options      []string  `json:"options,omitempty"`
	IsRequired   bool      `json:"is_required"`
	DisplayOrder int       `json:"display_order"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

var keyRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{1,50}$`)

func (fd *FieldDefinition) Validate() error {
	fd.FieldKey = strings.TrimSpace(fd.FieldKey)
	fd.Label = strings.TrimSpace(fd.Label)
	fd.FieldType = FieldType(strings.ToUpper(string(fd.FieldType)))

	if fd.CategoryID <= 0 {
		return fmt.Errorf("category ID is required")
	}

	if !keyRegex.MatchString(fd.FieldKey) {
		return ErrInvalidFieldKey
	}

	if fd.Label == "" || len(fd.Label) > 100 {
		return ErrInvalidLabel
	}

	if !fd.FieldType.IsValid() {
		return ErrInvalidFieldType
	}

	// Clean options
	var cleanedOptions []string
	for _, opt := range fd.Options {
		trimmed := strings.TrimSpace(opt)
		if trimmed != "" {
			cleanedOptions = append(cleanedOptions, trimmed)
		}
	}
	fd.Options = cleanedOptions

	if fd.FieldType == FieldTypeSelect && len(fd.Options) == 0 {
		return ErrSelectNeedsOption
	}

	return nil
}

type FieldDefinitionRepository interface {
	Create(ctx context.Context, fd *FieldDefinition) error
	Update(ctx context.Context, fd *FieldDefinition) error
	Delete(ctx context.Context, id int64) error
	FindByID(ctx context.Context, id int64) (*FieldDefinition, error)
	ListByCategoryID(ctx context.Context, categoryID int64) ([]FieldDefinition, error)
	Reorder(ctx context.Context, categoryID int64, fieldIDs []int64) error
}
