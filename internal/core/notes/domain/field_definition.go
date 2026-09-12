package domain

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type DataType string

const (
	DataTypeString  DataType = "STRING"
	DataTypeInt     DataType = "INT"
	DataTypeBoolean DataType = "BOOLEAN"
	DataTypeEnum    DataType = "ENUM"
	DataTypeFloat   DataType = "FLOAT"
	DataTypeDate    DataType = "DATE"
)

func (dt DataType) IsValid() bool {
	switch dt {
	case DataTypeString, DataTypeInt, DataTypeBoolean, DataTypeEnum, DataTypeFloat, DataTypeDate:
		return true
	default:
		return false
	}
}

type CategoryFieldDefinition struct {
	ID           int64     `json:"id"`
	CategoryID   int64     `json:"category_id"`
	Key          string    `json:"key"`
	Label        string    `json:"label"`
	DataType     DataType  `json:"data_type"`
	EnumOptions  string    `json:"enum_options"` // ex: "Solid State,Tube,Digital,Hybrid"
	Required     bool      `json:"required"`
	DisplayOrder int       `json:"display_order"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// GetEnumOptionsList parses the EnumOptions comma-separated string into a trimmed slice
func (fd *CategoryFieldDefinition) GetEnumOptionsList() []string {
	if fd.DataType != DataTypeEnum || strings.TrimSpace(fd.EnumOptions) == "" {
		return nil
	}
	raw := strings.Split(fd.EnumOptions, ",")
	var opts []string
	for _, opt := range raw {
		trimmed := strings.TrimSpace(opt)
		if trimmed != "" {
			opts = append(opts, trimmed)
		}
	}
	return opts
}

// ValidateValue checks if a string value satisfies this field definition
func (fd *CategoryFieldDefinition) ValidateValue(val string) error {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		if fd.Required {
			return fmt.Errorf("le champ '%s' (%s) est obligatoire", fd.Label, fd.Key)
		}
		return nil
	}

	switch fd.DataType {
	case DataTypeString:
		return nil
	case DataTypeInt:
		if _, err := strconv.ParseInt(trimmed, 10, 64); err != nil {
			return fmt.Errorf("champ '%s' : valeur entière invalide (%s)", fd.Label, trimmed)
		}
	case DataTypeFloat:
		if _, err := strconv.ParseFloat(trimmed, 64); err != nil {
			return fmt.Errorf("champ '%s' : valeur numérique invalide (%s)", fd.Label, trimmed)
		}
	case DataTypeBoolean:
		lower := strings.ToLower(trimmed)
		if lower != "true" && lower != "false" && lower != "1" && lower != "0" && lower != "t" && lower != "f" && lower != "yes" && lower != "no" && lower != "on" && lower != "off" {
			return fmt.Errorf("champ '%s' : valeur booléenne invalide (%s)", fd.Label, trimmed)
		}
	case DataTypeDate:
		if _, err := time.Parse("2006-01-02", trimmed); err != nil {
			if _, err2 := time.Parse(time.RFC3339, trimmed); err2 != nil {
				return fmt.Errorf("champ '%s' : format date invalide YYYY-MM-DD (%s)", fd.Label, trimmed)
			}
		}
	case DataTypeEnum:
		validOptions := fd.GetEnumOptionsList()
		found := false
		for _, opt := range validOptions {
			if strings.EqualFold(opt, trimmed) {
				found = true
				break
			}
		}
		if !found && len(validOptions) > 0 {
			return fmt.Errorf("champ '%s' : valeur '%s' non autorisée (options : %s)", fd.Label, trimmed, strings.Join(validOptions, ", "))
		}
	default:
		return fmt.Errorf("type de données inconnu : %s", fd.DataType)
	}

	return nil
}

type CategoryFieldDefinitionRepository interface {
	ListByCategoryID(ctx context.Context, categoryID int64) ([]CategoryFieldDefinition, error)
	GetByID(ctx context.Context, id int64) (*CategoryFieldDefinition, error)
	GetByCategoryAndKey(ctx context.Context, categoryID int64, key string) (*CategoryFieldDefinition, error)
	Save(ctx context.Context, fd *CategoryFieldDefinition) error
	Delete(ctx context.Context, id int64) error
	DeleteByCategoryID(ctx context.Context, categoryID int64) error
}
