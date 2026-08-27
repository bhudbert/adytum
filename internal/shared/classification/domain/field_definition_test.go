package domain_test

import (
	"testing"

	"adytum/internal/shared/classification/domain"
)

func TestFieldDefinitionValidation(t *testing.T) {
	tests := []struct {
		name    string
		fd      domain.FieldDefinition
		wantErr bool
	}{
		{
			name: "Valid STRING field",
			fd: domain.FieldDefinition{
				CategoryID: 1,
				FieldKey:   "power_watts",
				Label:      "Puissance (Watts)",
				FieldType:  domain.FieldTypeString,
			},
			wantErr: false,
		},
		{
			name: "Valid SELECT field with options",
			fd: domain.FieldDefinition{
				CategoryID: 1,
				FieldKey:   "circuit_type",
				Label:      "Type de circuit",
				FieldType:  domain.FieldTypeSelect,
				Options:    []string{"Lampes", "Transistor", "Modélisation"},
			},
			wantErr: false,
		},
		{
			name: "Invalid SELECT field without options",
			fd: domain.FieldDefinition{
				CategoryID: 1,
				FieldKey:   "circuit_type",
				Label:      "Type de circuit",
				FieldType:  domain.FieldTypeSelect,
				Options:    []string{},
			},
			wantErr: true,
		},
		{
			name: "Invalid field key (special chars)",
			fd: domain.FieldDefinition{
				CategoryID: 1,
				FieldKey:   "power watts!",
				Label:      "Puissance",
				FieldType:  domain.FieldTypeInt,
			},
			wantErr: true,
		},
		{
			name: "Empty label",
			fd: domain.FieldDefinition{
				CategoryID: 1,
				FieldKey:   "power_watts",
				Label:      "",
				FieldType:  domain.FieldTypeInt,
			},
			wantErr: true,
		},
		{
			name: "Invalid field type",
			fd: domain.FieldDefinition{
				CategoryID: 1,
				FieldKey:   "power_watts",
				Label:      "Puissance",
				FieldType:  domain.FieldType("UNKNOWN_TYPE"),
			},
			wantErr: true,
		},
		{
			name: "Missing category ID",
			fd: domain.FieldDefinition{
				CategoryID: 0,
				FieldKey:   "power_watts",
				Label:      "Puissance",
				FieldType:  domain.FieldTypeInt,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.fd.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}
