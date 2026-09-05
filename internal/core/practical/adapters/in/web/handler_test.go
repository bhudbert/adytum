package web_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	practicalweb "adytum/internal/core/practical/adapters/in/web"
	practicalsqlite "adytum/internal/core/practical/adapters/out/sqlite"
	practicalapp "adytum/internal/core/practical/application"
	"adytum/internal/shared/sqlite"
	"adytum/internal/view"
)

func setupTestEnv(t *testing.T) (*practicalweb.ShoppingHandler, *practicalapp.ShoppingService) {
	t.Helper()
	ctx := t.Context()

	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("sqlite open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure all schemas: %v", err)
	}

	repo := practicalsqlite.NewShoppingRepository(db)
	service := practicalapp.NewShoppingService(repo)

	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("new renderer: %v", err)
	}

	handler := practicalweb.NewShoppingHandler(service, renderer)
	return handler, service
}

func TestShoppingHandler_ActiveList(t *testing.T) {
	handler, _ := setupTestEnv(t)

	// 1. Requête standard HTML
	req := httptest.NewRequest(http.MethodGet, "/practical/shopping", nil)
	rec := httptest.NewRecorder()

	handler.ActiveList(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Liste de courses") {
		t.Fatalf("expected response to contain 'Liste de courses'")
	}
	if !strings.Contains(rec.Body.String(), "shopping-catalog-list") {
		t.Fatalf("expected response to contain datalist 'shopping-catalog-list'")
	}

	// 2. Requête HTMX avec partial=items
	reqHTMX := httptest.NewRequest(http.MethodGet, "/practical/shopping?partial=items", nil)
	reqHTMX.Header.Set("HX-Request", "true")
	recHTMX := httptest.NewRecorder()

	handler.ActiveList(recHTMX, reqHTMX)
	if recHTMX.Code != http.StatusOK {
		t.Fatalf("expected status 200 for HTMX partial, got %d", recHTMX.Code)
	}
	if !strings.Contains(recHTMX.Body.String(), "shopping-items-container") {
		t.Fatalf("expected HTMX partial to contain '#shopping-items-container'")
	}
}

func TestShoppingHandler_AddItem(t *testing.T) {
	handler, service := setupTestEnv(t)
	ctx := t.Context()

	// 1. Ajout via POST classique avec redirection
	form := url.Values{}
	form.Set("name", "Bananes Cavendish")
	form.Set("category", "Fruits")
	form.Set("quantity", "3")
	form.Set("notes", "Bien mûres")

	req := httptest.NewRequest(http.MethodPost, "/practical/shopping/items", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	handler.AddItem(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected status 303 SeeOther, got %d", rec.Code)
	}

	// Vérification de la persistance
	run, err := service.GetActiveShoppingList(ctx)
	if err != nil {
		t.Fatalf("get active run: %v", err)
	}
	if len(run.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(run.Items))
	}
	if run.Items[0].ItemName != "Bananes Cavendish" || run.Items[0].Quantity != 3 {
		t.Fatalf("unexpected item data: %+v", run.Items[0])
	}

	// 2. Ajout via HTMX fragment avec actualisation du datalist
	formHTMX := url.Values{}
	formHTMX.Set("name", "Chocolat Noir")
	formHTMX.Set("quantity", "1")

	reqHTMX := httptest.NewRequest(http.MethodPost, "/practical/shopping/items", strings.NewReader(formHTMX.Encode()))
	reqHTMX.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqHTMX.Header.Set("HX-Request", "true")
	recHTMX := httptest.NewRecorder()

	handler.AddItem(recHTMX, reqHTMX)
	if recHTMX.Code != http.StatusOK {
		t.Fatalf("expected status 200 for HTMX add, got %d", recHTMX.Code)
	}
	if !strings.Contains(recHTMX.Body.String(), "Chocolat Noir") {
		t.Fatalf("expected HTMX response to contain 'Chocolat Noir'")
	}
	if !strings.Contains(recHTMX.Body.String(), "shopping-catalog-list") {
		t.Fatalf("expected HTMX response to contain updated datalist 'shopping-catalog-list'")
	}
}

func TestShoppingHandler_ToggleAndDeleteItem(t *testing.T) {
	handler, service := setupTestEnv(t)
	ctx := t.Context()

	item, err := service.AddItem(ctx, "Lait d'avoine", "Frais", 2, "")
	if err != nil {
		t.Fatalf("add item: %v", err)
	}

	// 1. Toggle via HTMX
	reqToggle := httptest.NewRequest(http.MethodPost, "/practical/shopping/items/"+strconv.FormatInt(item.ID, 10)+"/toggle", nil)
	reqToggle.SetPathValue("id", strconv.FormatInt(item.ID, 10))
	reqToggle.Header.Set("HX-Request", "true")
	recToggle := httptest.NewRecorder()

	handler.ToggleItem(recToggle, reqToggle)
	if recToggle.Code != http.StatusOK {
		t.Fatalf("expected status 200 for toggle, got %d", recToggle.Code)
	}

	// Vérifier que l'article est maintenant coché
	run, err := service.GetActiveShoppingList(ctx)
	if err != nil {
		t.Fatalf("get active run: %v", err)
	}
	if !run.Items[0].IsChecked {
		t.Fatalf("expected item to be checked after toggle")
	}

	// 2. Supprimer via HTMX
	reqDelete := httptest.NewRequest(http.MethodDelete, "/practical/shopping/items/"+strconv.FormatInt(item.ID, 10), nil)
	reqDelete.SetPathValue("id", strconv.FormatInt(item.ID, 10))
	reqDelete.Header.Set("HX-Request", "true")
	recDelete := httptest.NewRecorder()

	handler.DeleteItem(recDelete, reqDelete)
	if recDelete.Code != http.StatusOK {
		t.Fatalf("expected status 200 for delete, got %d", recDelete.Code)
	}

	// Vérifier que la liste est vide
	runAfter, _ := service.GetActiveShoppingList(ctx)
	if len(runAfter.Items) != 0 {
		t.Fatalf("expected 0 items after delete, got %d", len(runAfter.Items))
	}
}

func TestShoppingHandler_CompleteAndHistory(t *testing.T) {
	handler, service := setupTestEnv(t)
	ctx := t.Context()

	// Ajouter un article et le cocher
	item1, err := service.AddItem(ctx, "Pommes", "Fruits", 4, "")
	if err != nil {
		t.Fatalf("add item 1: %v", err)
	}
	if _, err := service.ToggleItem(ctx, item1.ID); err != nil {
		t.Fatalf("toggle item: %v", err)
	}

	// Ajouter un deuxième article qui reste non coché (à reporter)
	_, err = service.AddItem(ctx, "Pain de Seigle", "Boulangerie", 1, "Tranché")
	if err != nil {
		t.Fatalf("add item 2: %v", err)
	}

	// 1. Valider les courses via POST /practical/shopping/complete (avec HTMX)
	reqComplete := httptest.NewRequest(http.MethodPost, "/practical/shopping/complete", nil)
	reqComplete.Header.Set("HX-Request", "true")
	recComplete := httptest.NewRecorder()

	handler.CompleteRun(recComplete, reqComplete)
	if recComplete.Code != http.StatusOK {
		t.Fatalf("expected status 200 OK for HTMX complete, got %d", recComplete.Code)
	}
	if !strings.Contains(recComplete.Body.String(), "Pain de Seigle") {
		t.Fatalf("expected new active view to contain reported item 'Pain de Seigle'")
	}

	// Vérifier que la nouvelle liste active contient l'article reporté
	newActive, err := service.GetActiveShoppingList(ctx)
	if err != nil {
		t.Fatalf("get new active run: %v", err)
	}
	if len(newActive.Items) != 1 || newActive.Items[0].ItemName != "Pain de Seigle" || newActive.Items[0].IsChecked {
		t.Fatalf("expected 1 reported item in new active run, got %+v", newActive.Items)
	}

	// 2. Consulter l'historique
	reqHistory := httptest.NewRequest(http.MethodGet, "/practical/shopping/history", nil)
	recHistory := httptest.NewRecorder()

	handler.HistoryList(recHistory, reqHistory)
	if recHistory.Code != http.StatusOK {
		t.Fatalf("expected status 200 for history list, got %d", recHistory.Code)
	}
	if !strings.Contains(recHistory.Body.String(), "Historique des courses") {
		t.Fatalf("expected history list to contain 'Historique des courses'")
	}

	// 3. Consulter le détail de la session archivée
	history, err := service.ListHistory(ctx)
	if err != nil || len(history) != 1 {
		t.Fatalf("expected 1 history run, got %d (err: %v)", len(history), err)
	}
	completedRunID := history[0].ID

	reqDetail := httptest.NewRequest(http.MethodGet, "/practical/shopping/history/"+strconv.FormatInt(completedRunID, 10), nil)
	reqDetail.SetPathValue("id", strconv.FormatInt(completedRunID, 10))
	recDetail := httptest.NewRecorder()

	handler.HistoryDetail(recDetail, reqDetail)
	if recDetail.Code != http.StatusOK {
		t.Fatalf("expected status 200 for history detail, got %d", recDetail.Code)
	}
	if !strings.Contains(recDetail.Body.String(), "Pommes") {
		t.Fatalf("expected detail view to contain 'Pommes'")
	}
}
