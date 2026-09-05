package application_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"adytum/internal/core/practical/application"
	"adytum/internal/core/practical/domain"
)

type mockShoppingRepo struct {
	mu           sync.Mutex
	items        map[int64]*domain.ShoppingItem
	runs         map[int64]*domain.ShoppingRun
	runItems     map[int64]*domain.ShoppingRunItem
	nextItemID   int64
	nextRunID    int64
	nextRunItID  int64
	activeRunID  int64
}

func newMockShoppingRepo() *mockShoppingRepo {
	return &mockShoppingRepo{
		items:       make(map[int64]*domain.ShoppingItem),
		runs:        make(map[int64]*domain.ShoppingRun),
		runItems:    make(map[int64]*domain.ShoppingRunItem),
		nextItemID:  1,
		nextRunID:   1,
		nextRunItID: 1,
	}
}

func (m *mockShoppingRepo) GetOrCreateItem(ctx context.Context, name, defaultCategory string) (*domain.ShoppingItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	lower := strings.ToLower(strings.TrimSpace(name))
	for _, it := range m.items {
		if strings.ToLower(it.Name) == lower {
			return it, nil
		}
	}

	it := &domain.ShoppingItem{
		ID:              m.nextItemID,
		Name:            strings.TrimSpace(name),
		DefaultCategory: defaultCategory,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	m.nextItemID++
	m.items[it.ID] = it
	return it, nil
}

func (m *mockShoppingRepo) ListItems(ctx context.Context) ([]domain.ShoppingItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	res := make([]domain.ShoppingItem, 0, len(m.items))
	for _, it := range m.items {
		res = append(res, *it)
	}
	return res, nil
}

func (m *mockShoppingRepo) GetOrCreateActiveRun(ctx context.Context) (*domain.ShoppingRun, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.activeRunID != 0 {
		if run, ok := m.runs[m.activeRunID]; ok && run.Status == domain.StatusPending {
			runCopy := *run
			runCopy.Items = m.getItemsForRun(run.ID)
			return &runCopy, nil
		}
	}

	for _, r := range m.runs {
		if r.Status == domain.StatusPending {
			m.activeRunID = r.ID
			runCopy := *r
			runCopy.Items = m.getItemsForRun(r.ID)
			return &runCopy, nil
		}
	}

	run := &domain.ShoppingRun{
		ID:        m.nextRunID,
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	m.nextRunID++
	m.runs[run.ID] = run
	m.activeRunID = run.ID

	runCopy := *run
	runCopy.Items = []domain.ShoppingRunItem{}
	return &runCopy, nil
}

func (m *mockShoppingRepo) getItemsForRun(runID int64) []domain.ShoppingRunItem {
	var items []domain.ShoppingRunItem
	for _, it := range m.runItems {
		if it.RunID == runID {
			items = append(items, *it)
		}
	}
	return items
}

func (m *mockShoppingRepo) AddItemToActiveRun(ctx context.Context, item *domain.ShoppingRunItem) (*domain.ShoppingRunItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.activeRunID == 0 {
		m.runs[1] = &domain.ShoppingRun{ID: 1, Status: domain.StatusPending}
		m.activeRunID = 1
		m.nextRunID = 2
	}

	// Si l'article est déjà présent dans la liste active, incrémenter
	for _, it := range m.runItems {
		if it.RunID == m.activeRunID && it.ItemID == item.ItemID {
			it.Quantity += item.Quantity
			it.IsChecked = false
			return it, nil
		}
	}

	it := &domain.ShoppingRunItem{
		ID:        m.nextRunItID,
		RunID:     m.activeRunID,
		ItemID:    item.ItemID,
		ItemName:  item.ItemName,
		Category:  item.Category,
		Quantity:  item.Quantity,
		Notes:     item.Notes,
		IsChecked: false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	m.nextRunItID++
	m.runItems[it.ID] = it
	return it, nil
}

func (m *mockShoppingRepo) ToggleRunItem(ctx context.Context, runItemID int64) (*domain.ShoppingRunItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	it, ok := m.runItems[runItemID]
	if !ok {
		return nil, domain.ErrRunItemNotFound
	}
	it.IsChecked = !it.IsChecked
	it.UpdatedAt = time.Now()
	return it, nil
}

func (m *mockShoppingRepo) RemoveRunItem(ctx context.Context, runItemID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.runItems, runItemID)
	return nil
}

func (m *mockShoppingRepo) CompleteActiveRun(ctx context.Context) (*domain.ShoppingRun, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.activeRunID == 0 {
		return nil, domain.ErrRunNotFound
	}
	activeRun := m.runs[m.activeRunID]
	now := time.Now()
	activeRun.Status = domain.StatusCompleted
	activeRun.CompletedAt = &now
	activeRun.UpdatedAt = now

	// Créer automatiquement une nouvelle session PENDING
	newRun := &domain.ShoppingRun{
		ID:        m.nextRunID,
		Status:    domain.StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	m.nextRunID++
	m.runs[newRun.ID] = newRun
	m.activeRunID = newRun.ID

	// Transférer tous les articles non cochés vers la nouvelle session
	for _, it := range m.runItems {
		if it.RunID == activeRun.ID && !it.IsChecked {
			it.RunID = newRun.ID
			it.UpdatedAt = now
		}
	}

	runCopy := *activeRun
	runCopy.Items = m.getItemsForRun(activeRun.ID)

	return &runCopy, nil
}

func (m *mockShoppingRepo) ListCompletedRuns(ctx context.Context) ([]domain.ShoppingRun, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var completed []domain.ShoppingRun
	for _, r := range m.runs {
		if r.Status == domain.StatusCompleted {
			rCopy := *r
			rCopy.Items = m.getItemsForRun(r.ID)
			completed = append(completed, rCopy)
		}
	}
	return completed, nil
}

func (m *mockShoppingRepo) GetRunByID(ctx context.Context, id int64) (*domain.ShoppingRun, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	r, ok := m.runs[id]
	if !ok {
		return nil, domain.ErrRunNotFound
	}
	rCopy := *r
	rCopy.Items = m.getItemsForRun(r.ID)
	return &rCopy, nil
}

func TestShoppingService_Workflow(t *testing.T) {
	ctx := context.Background()
	repo := newMockShoppingRepo()
	service := application.NewShoppingService(repo)

	// 1. Obtenir la liste active initiale
	run, err := service.GetActiveShoppingList(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if run.Status != domain.StatusPending {
		t.Errorf("expected PENDING status, got %s", run.Status)
	}
	if len(run.Items) != 0 {
		t.Errorf("expected 0 items initially, got %d", len(run.Items))
	}

	// 2. Ajouter des articles
	it1, err := service.AddItem(ctx, "Pommes", "Fruits & Légumes", 4, "Bio")
	if err != nil {
		t.Fatalf("add item: %v", err)
	}
	if it1.ItemName != "Pommes" || it1.Quantity != 4 {
		t.Errorf("unexpected item: %+v", it1)
	}

	_, err = service.AddItem(ctx, "Lait", "Frais", 1, "")
	if err != nil {
		t.Fatalf("add item: %v", err)
	}

	// 3. Vérifier la liste active
	run, err = service.GetActiveShoppingList(ctx)
	if err != nil {
		t.Fatalf("get list: %v", err)
	}
	if len(run.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(run.Items))
	}

	// 4. Cocher un article
	toggled, err := service.ToggleItem(ctx, it1.ID)
	if err != nil {
		t.Fatalf("toggle item: %v", err)
	}
	if !toggled.IsChecked {
		t.Errorf("expected item to be checked")
	}

	// 5. Valider les courses : it1 (coché) reste dans completed, it2 (non coché) est reporté dans newActive
	completed, err := service.CompleteShopping(ctx)
	if err != nil {
		t.Fatalf("complete shopping: %v", err)
	}
	if completed.Status != domain.StatusCompleted || completed.CompletedAt == nil {
		t.Errorf("expected completed run with timestamp, got %+v", completed)
	}
	if len(completed.Items) != 1 || completed.Items[0].ItemName != "Pommes" {
		t.Errorf("expected 1 checked item in completed run, got %+v", completed.Items)
	}

	// 6. Vérifier que la nouvelle liste active contient l'article non coché reporté
	newActive, err := service.GetActiveShoppingList(ctx)
	if err != nil {
		t.Fatalf("get new active list: %v", err)
	}
	if newActive.ID == completed.ID {
		t.Errorf("expected new active run ID different from completed ID")
	}
	if len(newActive.Items) != 1 || newActive.Items[0].ItemName != "Lait" || newActive.Items[0].IsChecked {
		t.Errorf("expected 1 transferred unchecked item in new active run, got %+v", newActive.Items)
	}

	// 7. Vérifier l'historique
	history, err := service.ListHistory(ctx)
	if err != nil {
		t.Fatalf("list history: %v", err)
	}
	if len(history) != 1 {
		t.Fatalf("expected 1 history run, got %d", len(history))
	}
	if history[0].ID != completed.ID {
		t.Errorf("expected history run ID %d, got %d", completed.ID, history[0].ID)
	}
	if len(history[0].Items) != 1 {
		t.Errorf("expected 1 item in history run, got %d", len(history[0].Items))
	}

	// 8. Supprimer un article
	it3, err := service.AddItem(ctx, "Pain", "Boulangerie", 1, "")
	if err != nil {
		t.Fatalf("add item: %v", err)
	}
	if err := service.RemoveItem(ctx, it3.ID); err != nil {
		t.Fatalf("remove item: %v", err)
	}
	if err := service.RemoveItem(ctx, newActive.Items[0].ID); err != nil {
		t.Fatalf("remove remaining item: %v", err)
	}
	newActive, _ = service.GetActiveShoppingList(ctx)
	if len(newActive.Items) != 0 {
		t.Errorf("expected 0 items after deletion, got %d", len(newActive.Items))
	}

	// 9. Tester GetCatalogItems et AddItemToRun
	catalog, err := service.GetCatalogItems(ctx)
	if err != nil {
		t.Fatalf("get catalog items: %v", err)
	}
	if len(catalog) < 2 {
		t.Errorf("expected at least 2 catalog items, got %d", len(catalog))
	}

	itemRun, err := service.AddItemToRun(ctx, 0, "Beurre Demi-Sel", 2)
	if err != nil {
		t.Fatalf("add item to run: %v", err)
	}
	if itemRun.ItemName != "Beurre Demi-Sel" || itemRun.Quantity != 2 {
		t.Errorf("unexpected itemRun: %+v", itemRun)
	}
}
