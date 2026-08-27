package domain_test

import (
	"testing"

	"adytum/internal/core/knowledge/domain"
)

func TestCategoryFieldDefinitionValidation(t *testing.T) {
	tests := []struct {
		name     string
		fieldDef domain.CategoryFieldDefinition
		val      string
		wantErr  bool
	}{
		{
			name:     "String optional empty",
			fieldDef: domain.CategoryFieldDefinition{Key: "note", Label: "Note", DataType: domain.DataTypeString, Required: false},
			val:      "",
			wantErr:  false,
		},
		{
			name:     "String required empty",
			fieldDef: domain.CategoryFieldDefinition{Key: "note", Label: "Note", DataType: domain.DataTypeString, Required: true},
			val:      "  ",
			wantErr:  true,
		},
		{
			name:     "Int valid",
			fieldDef: domain.CategoryFieldDefinition{Key: "watts", Label: "Watts", DataType: domain.DataTypeInt},
			val:      "100",
			wantErr:  false,
		},
		{
			name:     "Int invalid",
			fieldDef: domain.CategoryFieldDefinition{Key: "watts", Label: "Watts", DataType: domain.DataTypeInt},
			val:      "abc",
			wantErr:  true,
		},
		{
			name:     "Float valid",
			fieldDef: domain.CategoryFieldDefinition{Key: "ratio", Label: "Ratio", DataType: domain.DataTypeFloat},
			val:      "3.14",
			wantErr:  false,
		},
		{
			name:     "Boolean valid true/false",
			fieldDef: domain.CategoryFieldDefinition{Key: "active", Label: "Active", DataType: domain.DataTypeBoolean},
			val:      "true",
			wantErr:  false,
		},
		{
			name:     "Boolean invalid",
			fieldDef: domain.CategoryFieldDefinition{Key: "active", Label: "Active", DataType: domain.DataTypeBoolean},
			val:      "not_a_bool",
			wantErr:  true,
		},
		{
			name:     "Date valid",
			fieldDef: domain.CategoryFieldDefinition{Key: "release_date", Label: "Release", DataType: domain.DataTypeDate},
			val:      "2026-08-27",
			wantErr:  false,
		},
		{
			name:     "Date invalid",
			fieldDef: domain.CategoryFieldDefinition{Key: "release_date", Label: "Release", DataType: domain.DataTypeDate},
			val:      "2026/08/27",
			wantErr:  true,
		},
		{
			name: "Enum valid choice",
			fieldDef: domain.CategoryFieldDefinition{
				Key:         "amp_type",
				Label:       "Type d'ampli",
				DataType:    domain.DataTypeEnum,
				EnumOptions: "Tube,Solid State,Hybrid",
			},
			val:     "Solid State",
			wantErr: false,
		},
		{
			name: "Enum invalid choice",
			fieldDef: domain.CategoryFieldDefinition{
				Key:         "amp_type",
				Label:       "Type d'ampli",
				DataType:    domain.DataTypeEnum,
				EnumOptions: "Tube,Solid State,Hybrid",
			},
			val:     "Digital",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.fieldDef.ValidateValue(tt.val)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateValue(%q) err = %v, wantErr = %v", tt.val, err, tt.wantErr)
			}
		})
	}
}
