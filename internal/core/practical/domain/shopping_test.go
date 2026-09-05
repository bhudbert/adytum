package domain_test

import (
	"testing"

	"adytum/internal/core/practical/domain"
)

func TestShoppingItem_Validate(t *testing.T) {
	tests := []struct {
		name        string
		item        domain.ShoppingItem
		wantErr     bool
		expectedCat string
	}{
		{
			name:        "Nom valide avec catégorie par défaut",
			item:        domain.ShoppingItem{Name: "Pommes", DefaultCategory: "Fruits & Légumes"},
			wantErr:     false,
			expectedCat: "Fruits & Légumes",
		},
		{
			name:        "Nom valide sans catégorie -> Divers",
			item:        domain.ShoppingItem{Name: "Café", DefaultCategory: ""},
			wantErr:     false,
			expectedCat: "Divers",
		},
		{
			name:    "Nom vide -> Erreur",
			item:    domain.ShoppingItem{Name: "   ", DefaultCategory: "Épicerie"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.item.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && tt.item.DefaultCategory != tt.expectedCat {
				t.Errorf("expected category %q, got %q", tt.expectedCat, tt.item.DefaultCategory)
			}
		})
	}
}

func TestShoppingRunItem_Validate(t *testing.T) {
	tests := []struct {
		name        string
		item        domain.ShoppingRunItem
		wantErr     bool
		expectedQty int
		expectedCat string
	}{
		{
			name:        "Article valide complet",
			item:        domain.ShoppingRunItem{ItemName: "Lait", Category: "Frais", Quantity: 2},
			wantErr:     false,
			expectedQty: 2,
			expectedCat: "Frais",
		},
		{
			name:        "Quantité 0 ou négative ajustée à 1",
			item:        domain.ShoppingRunItem{ItemName: "Pain", Quantity: 0},
			wantErr:     false,
			expectedQty: 1,
			expectedCat: "Divers",
		},
		{
			name:    "Nom vide -> Erreur",
			item:    domain.ShoppingRunItem{ItemName: ""},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.item.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				if tt.item.Quantity != tt.expectedQty {
					t.Errorf("expected quantity %d, got %d", tt.expectedQty, tt.item.Quantity)
				}
				if tt.item.Category != tt.expectedCat {
					t.Errorf("expected category %q, got %q", tt.expectedCat, tt.item.Category)
				}
			}
		})
	}
}
