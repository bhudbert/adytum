package application

import (
	"context"
	"fmt"
	"strings"

	"adytum/internal/core/practical/domain"
)

type ShoppingService struct {
	repo domain.ShoppingRepository
}

func NewShoppingService(repo domain.ShoppingRepository) *ShoppingService {
	return &ShoppingService{repo: repo}
}

// GetActiveShoppingList récupère la session de courses en cours (ou en crée une si inexistante).
func (s *ShoppingService) GetActiveShoppingList(ctx context.Context) (*domain.ShoppingRun, error) {
	run, err := s.repo.GetOrCreateActiveRun(ctx)
	if err != nil {
		return nil, fmt.Errorf("shopping service get active run: %w", err)
	}
	return run, nil
}

// AddItem ajoute un article à la session en cours. Si l'article n'existe pas dans le catalogue, il y est ajouté.
func (s *ShoppingService) AddItem(ctx context.Context, name, category string, quantity int, notes string) (*domain.ShoppingRunItem, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, domain.ErrEmptyItemName
	}
	category = strings.TrimSpace(category)
	if category == "" {
		category = "Divers"
	}
	if quantity <= 0 {
		quantity = 1
	}

	// 1. Récupération ou création dans le catalogue personnel
	catalogItem, err := s.repo.GetOrCreateItem(ctx, name, category)
	if err != nil {
		return nil, fmt.Errorf("shopping service get/create catalog item: %w", err)
	}

	// Si l'utilisateur n'a pas spécifié de catégorie particulière, utiliser celle du catalogue
	finalCat := category
	if finalCat == "Divers" && catalogItem.DefaultCategory != "" {
		finalCat = catalogItem.DefaultCategory
	}

	runItem := &domain.ShoppingRunItem{
		ItemID:    catalogItem.ID,
		ItemName:  catalogItem.Name,
		Category:  finalCat,
		Quantity:  quantity,
		Notes:     strings.TrimSpace(notes),
		IsChecked: false,
	}

	added, err := s.repo.AddItemToActiveRun(ctx, runItem)
	if err != nil {
		return nil, fmt.Errorf("shopping service add item to active run: %w", err)
	}
	return added, nil
}

// ToggleItem bascule l'état coché / décoché d'un article de la session en cours.
func (s *ShoppingService) ToggleItem(ctx context.Context, runItemID int64) (*domain.ShoppingRunItem, error) {
	item, err := s.repo.ToggleRunItem(ctx, runItemID)
	if err != nil {
		return nil, fmt.Errorf("shopping service toggle item: %w", err)
	}
	return item, nil
}

// RemoveItem supprime un article de la session en cours.
func (s *ShoppingService) RemoveItem(ctx context.Context, runItemID int64) error {
	if err := s.repo.RemoveRunItem(ctx, runItemID); err != nil {
		return fmt.Errorf("shopping service remove item: %w", err)
	}
	return nil
}

// CompleteShopping valide la liste en cours (passage à COMPLETED avec timestamp pour les achats réels)
// et transfère automatiquement tous les articles non cochés dans la nouvelle session en attente.
func (s *ShoppingService) CompleteShopping(ctx context.Context) (*domain.ShoppingRun, error) {
	completed, err := s.repo.CompleteActiveRun(ctx)
	if err != nil {
		return nil, fmt.Errorf("shopping service complete active run: %w", err)
	}
	return completed, nil
}

// ListHistory retourne l'ensemble des sessions archivées avec leurs articles.
func (s *ShoppingService) ListHistory(ctx context.Context) ([]domain.ShoppingRun, error) {
	runs, err := s.repo.ListCompletedRuns(ctx)
	if err != nil {
		return nil, fmt.Errorf("shopping service list history: %w", err)
	}
	return runs, nil
}

// GetRunDetails retourne le détail d'une session précise (active ou passée).
func (s *ShoppingService) GetRunDetails(ctx context.Context, id int64) (*domain.ShoppingRun, error) {
	run, err := s.repo.GetRunByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("shopping service get run details: %w", err)
	}
	return run, nil
}

// GetCatalogItems retourne l'ensemble des articles du catalogue personnel triés par ordre alphabétique.
func (s *ShoppingService) GetCatalogItems(ctx context.Context) ([]domain.ShoppingItem, error) {
	return s.ListCatalogItems(ctx)
}

// ListCatalogItems retourne les produits enregistrés dans le catalogue personnel (pour autocomplétion).
func (s *ShoppingService) ListCatalogItems(ctx context.Context) ([]domain.ShoppingItem, error) {
	items, err := s.repo.ListItems(ctx)
	if err != nil {
		return nil, fmt.Errorf("shopping service list catalog items: %w", err)
	}
	return items, nil
}

// AddItemToRun ajoute un produit par son nom à la session de courses indiquée (ou la session active si runID <= 0).
func (s *ShoppingService) AddItemToRun(ctx context.Context, runID int64, itemName string, quantity int) (*domain.ShoppingRunItem, error) {
	return s.AddItem(ctx, itemName, "", quantity, "")
}
