package sqlite_test

import (
	"context"
	"testing"

	"adytum/internal/core/practical/adapters/out/sqlite"
	"adytum/internal/core/practical/domain"
	sqliteshared "adytum/internal/shared/sqlite"
)

func TestShoppingRepository_SQLite(t *testing.T) {
	ctx := context.Background()
	db, err := sqliteshared.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite memory: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureShoppingSchema(ctx, db); err != nil {
		t.Fatalf("ensure shopping schema: %v", err)
	}

	repo := sqlite.NewShoppingRepository(db)

	// 1. GetOrCreateItem
	it, err := repo.GetOrCreateItem(ctx, "Pâtes", "Épicerie")
	if err != nil {
		t.Fatalf("get or create item: %v", err)
	}
	if it.ID == 0 || it.Name != "Pâtes" || it.DefaultCategory != "Épicerie" {
		t.Errorf("unexpected item: %+v", it)
	}

	// Récupérer le même article (insensible à la casse / trim)
	itDuplicate, err := repo.GetOrCreateItem(ctx, "  pâtes ", "Autre")
	if err != nil {
		t.Fatalf("get duplicate item: %v", err)
	}
	if itDuplicate.ID != it.ID {
		t.Errorf("expected same item ID %d, got %d", it.ID, itDuplicate.ID)
	}

	// 2. ListItems
	items, err := repo.ListItems(ctx)
	if err != nil {
		t.Fatalf("list items: %v", err)
	}
	if len(items) != 1 {
		t.Errorf("expected 1 item, got %d", len(items))
	}

	// 3. GetOrCreateActiveRun
	run, err := repo.GetOrCreateActiveRun(ctx)
	if err != nil {
		t.Fatalf("get or create active run: %v", err)
	}
	if run.ID == 0 || run.Status != domain.StatusPending {
		t.Errorf("unexpected active run: %+v", run)
	}

	// 4. AddItemToActiveRun
	runItem, err := repo.AddItemToActiveRun(ctx, &domain.ShoppingRunItem{
		ItemID:   it.ID,
		ItemName: it.Name,
		Category: it.DefaultCategory,
		Quantity: 2,
		Notes:    "Barilla",
	})
	if err != nil {
		t.Fatalf("add item to active run: %v", err)
	}
	if runItem.Quantity != 2 || runItem.IsChecked {
		t.Errorf("unexpected run item: %+v", runItem)
	}

	// Ajouter à nouveau le même produit -> incrémente
	runItemInc, err := repo.AddItemToActiveRun(ctx, &domain.ShoppingRunItem{
		ItemID:   it.ID,
		ItemName: it.Name,
		Category: it.DefaultCategory,
		Quantity: 1,
	})
	if err != nil {
		t.Fatalf("add item increment: %v", err)
	}
	if runItemInc.Quantity != 3 {
		t.Errorf("expected quantity 3, got %d", runItemInc.Quantity)
	}

	// 5. ToggleRunItem (cocher Pâtes)
	toggled, err := repo.ToggleRunItem(ctx, runItem.ID)
	if err != nil {
		t.Fatalf("toggle run item: %v", err)
	}
	if !toggled.IsChecked {
		t.Errorf("expected run item to be checked")
	}

	// 5b. Ajouter un deuxième article qui reste NON coché (Sauce Tomate)
	itSauce, err := repo.GetOrCreateItem(ctx, "Sauce Tomate", "Épicerie")
	if err != nil {
		t.Fatalf("get or create sauce item: %v", err)
	}
	_, err = repo.AddItemToActiveRun(ctx, &domain.ShoppingRunItem{
		ItemID:   itSauce.ID,
		ItemName: itSauce.Name,
		Category: itSauce.DefaultCategory,
		Quantity: 2,
	})
	if err != nil {
		t.Fatalf("add sauce to active run: %v", err)
	}

	// 6. CompleteActiveRun : Pâtes (coché) reste dans completed, Sauce Tomate (non coché) est reporté
	completed, err := repo.CompleteActiveRun(ctx)
	if err != nil {
		t.Fatalf("complete active run: %v", err)
	}
	if completed.Status != domain.StatusCompleted || completed.CompletedAt == nil {
		t.Errorf("expected completed run, got %+v", completed)
	}
	if len(completed.Items) != 1 || completed.Items[0].ItemName != "Pâtes" {
		t.Errorf("expected 1 checked item in completed run, got %+v", completed.Items)
	}

	// 7. ListCompletedRuns
	history, err := repo.ListCompletedRuns(ctx)
	if err != nil {
		t.Fatalf("list completed runs: %v", err)
	}
	if len(history) != 1 {
		t.Fatalf("expected 1 history run, got %d", len(history))
	}
	if len(history[0].Items) != 1 || history[0].Items[0].ItemName != "Pâtes" {
		t.Errorf("expected 1 item (Pâtes) in history run, got %+v", history[0].Items)
	}

	// 8. Nouvelle session active contient l'article non coché reporté
	newRun, err := repo.GetOrCreateActiveRun(ctx)
	if err != nil {
		t.Fatalf("get new active run: %v", err)
	}
	if newRun.ID == completed.ID {
		t.Errorf("expected new run ID to differ from completed ID")
	}
	if len(newRun.Items) != 1 || newRun.Items[0].ItemName != "Sauce Tomate" || newRun.Items[0].IsChecked {
		t.Errorf("expected 1 transferred item (Sauce Tomate) in new run, got %+v", newRun.Items)
	}
}
