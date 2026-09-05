package domain

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrEmptyItemName    = errors.New("le nom du produit ne peut pas être vide")
	ErrRunNotFound      = errors.New("session de courses introuvable")
	ErrRunItemNotFound  = errors.New("article de course introuvable")
	ErrInvalidQuantity  = errors.New("la quantité doit être supérieure ou égale à 1")
)

const (
	StatusPending   = "PENDING"
	StatusCompleted = "COMPLETED"
)

// ShoppingItem représente un produit dans le catalogue personnel de l'utilisateur.
type ShoppingItem struct {
	ID              int64     `json:"id"`
	Name            string    `json:"name"`
	DefaultCategory string    `json:"default_category"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (i *ShoppingItem) Validate() error {
	i.Name = strings.TrimSpace(i.Name)
	if i.Name == "" {
		return ErrEmptyItemName
	}
	i.DefaultCategory = strings.TrimSpace(i.DefaultCategory)
	if i.DefaultCategory == "" {
		i.DefaultCategory = "Divers"
	}
	return nil
}

// ShoppingRun représente une session de courses (active ou archivée).
type ShoppingRun struct {
	ID          int64             `json:"id"`
	Status      string            `json:"status"` // 'PENDING' ou 'COMPLETED'
	CompletedAt *time.Time        `json:"completed_at,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Items       []ShoppingRunItem `json:"items"`
}

// ShoppingRunItem représente un article attaché à une session de courses précise.
type ShoppingRunItem struct {
	ID        int64     `json:"id"`
	RunID     int64     `json:"run_id"`
	ItemID    int64     `json:"item_id"`
	ItemName  string    `json:"item_name"`
	Category  string    `json:"category"`
	Quantity  int       `json:"quantity"`
	Notes     string    `json:"notes"`
	IsChecked bool      `json:"is_checked"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (ri *ShoppingRunItem) Validate() error {
	ri.ItemName = strings.TrimSpace(ri.ItemName)
	if ri.ItemName == "" {
		return ErrEmptyItemName
	}
	ri.Category = strings.TrimSpace(ri.Category)
	if ri.Category == "" {
		ri.Category = "Divers"
	}
	if ri.Quantity <= 0 {
		ri.Quantity = 1
	}
	ri.Notes = strings.TrimSpace(ri.Notes)
	return nil
}

// ShoppingRepository définit le contrat de persistance pour les courses.
type ShoppingRepository interface {
	// Catalogue
	GetOrCreateItem(ctx context.Context, name, defaultCategory string) (*ShoppingItem, error)
	ListItems(ctx context.Context) ([]ShoppingItem, error)

	// Session active
	GetOrCreateActiveRun(ctx context.Context) (*ShoppingRun, error)
	AddItemToActiveRun(ctx context.Context, item *ShoppingRunItem) (*ShoppingRunItem, error)
	ToggleRunItem(ctx context.Context, runItemID int64) (*ShoppingRunItem, error)
	RemoveRunItem(ctx context.Context, runItemID int64) error
	CompleteActiveRun(ctx context.Context) (*ShoppingRun, error)

	// Historique
	ListCompletedRuns(ctx context.Context) ([]ShoppingRun, error)
	GetRunByID(ctx context.Context, id int64) (*ShoppingRun, error)
}
