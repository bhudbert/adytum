package web

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	practicalapp "adytum/internal/core/practical/application"
	practicaldomain "adytum/internal/core/practical/domain"
	"adytum/internal/view"
)

type ShoppingPageData struct {
	Title         string
	Page          string
	ActiveRun     *practicaldomain.ShoppingRun
	CurrentRun    *practicaldomain.ShoppingRun
	CatalogItems  []practicaldomain.ShoppingItem
	HistoryRuns   []practicaldomain.ShoppingRun
	SelectedRun   *practicaldomain.ShoppingRun
	TotalItems    int
	CheckedItems  int
	ErrorMessage  string
	NoticeMessage string
}

func (d ShoppingPageData) ProgressPercent() int {
	if d.TotalItems == 0 {
		return 0
	}
	return (d.CheckedItems * 100) / d.TotalItems
}

type ShoppingHandler struct {
	service  *practicalapp.ShoppingService
	renderer *view.Renderer
}

func NewShoppingHandler(service *practicalapp.ShoppingService, renderer *view.Renderer) *ShoppingHandler {
	return &ShoppingHandler{
		service:  service,
		renderer: renderer,
	}
}

// computeItemStats calcule le nombre total d'articles et ceux cochés.
func computeItemStats(items []practicaldomain.ShoppingRunItem) (total int, checked int) {
	total = len(items)
	for _, it := range items {
		if it.IsChecked {
			checked++
		}
	}
	return
}

// ActiveList affiche la liste de courses en cours.
func (h *ShoppingHandler) ActiveList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	run, err := h.service.GetActiveShoppingList(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "shopping active: get run", "error", err)
		http.Error(w, "impossible de charger la liste de courses", http.StatusInternalServerError)
		return
	}

	catalog, err := h.service.GetCatalogItems(ctx)
	if err != nil {
		slog.WarnContext(ctx, "shopping active: list catalog", "error", err)
	}

	total, checked := computeItemStats(run.Items)

	data := ShoppingPageData{
		Title:        "Liste de courses | Adytum",
		Page:         "shopping-active",
		ActiveRun:    run,
		CurrentRun:   run,
		CatalogItems: catalog,
		TotalItems:   total,
		CheckedItems: checked,
	}

	if r.Header.Get("HX-Request") == "true" {
		if r.URL.Query().Get("partial") == "items" {
			_ = h.renderer.Render(w, "shopping-items-fragment", data)
			return
		}
		if r.URL.Query().Get("partial") == "true" {
			_ = h.renderer.Render(w, "shopping-active", data)
			return
		}
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(ctx, "shopping active: render home", "error", err)
		http.Error(w, "erreur de rendu", http.StatusInternalServerError)
	}
}

// AddItem ajoute un article à la session en cours.
func (h *ShoppingHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if err := r.ParseForm(); err != nil {
		http.Error(w, "requête invalide", http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(r.FormValue("name"))
	category := strings.TrimSpace(r.FormValue("category"))
	notes := strings.TrimSpace(r.FormValue("notes"))
	qtyStr := strings.TrimSpace(r.FormValue("quantity"))

	quantity := 1
	if qtyStr != "" {
		if q, err := strconv.Atoi(qtyStr); err == nil && q > 0 {
			quantity = q
		}
	}

	if name == "" {
		http.Error(w, "le nom du produit est requis", http.StatusBadRequest)
		return
	}

	if _, err := h.service.AddItem(ctx, name, category, quantity, notes); err != nil {
		slog.ErrorContext(ctx, "shopping add item", "error", err)
		http.Error(w, "impossible d'ajouter le produit", http.StatusInternalServerError)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		run, _ := h.service.GetActiveShoppingList(ctx)
		catalog, _ := h.service.GetCatalogItems(ctx)
		total, checked := computeItemStats(run.Items)

		data := ShoppingPageData{
			Page:         "shopping-active",
			ActiveRun:    run,
			CurrentRun:   run,
			CatalogItems: catalog,
			TotalItems:   total,
			CheckedItems: checked,
		}
		_ = h.renderer.Render(w, "shopping-items-fragment", data)
		return
	}

	http.Redirect(w, r, "/practical/shopping", http.StatusSeeOther)
}

// ToggleItem bascule l'état coché / décoché d'un article.
func (h *ShoppingHandler) ToggleItem(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	itemID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || itemID <= 0 {
		http.Error(w, "identifiant invalide", http.StatusBadRequest)
		return
	}

	if _, err := h.service.ToggleItem(ctx, itemID); err != nil {
		slog.ErrorContext(ctx, "shopping toggle item", "id", itemID, "error", err)
		http.Error(w, "impossible de modifier l'état de l'article", http.StatusInternalServerError)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		run, _ := h.service.GetActiveShoppingList(ctx)
		catalog, _ := h.service.GetCatalogItems(ctx)
		total, checked := computeItemStats(run.Items)

		data := ShoppingPageData{
			Page:         "shopping-active",
			ActiveRun:    run,
			CurrentRun:   run,
			CatalogItems: catalog,
			TotalItems:   total,
			CheckedItems: checked,
		}
		_ = h.renderer.Render(w, "shopping-items-fragment", data)
		return
	}

	http.Redirect(w, r, "/practical/shopping", http.StatusSeeOther)
}

// DeleteItem retire un article de la liste en cours.
func (h *ShoppingHandler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	itemID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || itemID <= 0 {
		http.Error(w, "identifiant invalide", http.StatusBadRequest)
		return
	}

	if err := h.service.RemoveItem(ctx, itemID); err != nil {
		slog.ErrorContext(ctx, "shopping delete item", "id", itemID, "error", err)
		http.Error(w, "impossible de supprimer l'article", http.StatusInternalServerError)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		run, _ := h.service.GetActiveShoppingList(ctx)
		catalog, _ := h.service.GetCatalogItems(ctx)
		total, checked := computeItemStats(run.Items)

		data := ShoppingPageData{
			Page:         "shopping-active",
			ActiveRun:    run,
			CurrentRun:   run,
			CatalogItems: catalog,
			TotalItems:   total,
			CheckedItems: checked,
		}
		_ = h.renderer.Render(w, "shopping-items-fragment", data)
		return
	}

	http.Redirect(w, r, "/practical/shopping", http.StatusSeeOther)
}

// CompleteRun archive les articles cochés dans la session passée et renvoie la nouvelle vue active avec les articles reportés.
func (h *ShoppingHandler) CompleteRun(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if _, err := h.service.CompleteShopping(ctx); err != nil {
		slog.ErrorContext(ctx, "shopping complete run", "error", err)
		http.Error(w, "impossible de valider les courses", http.StatusInternalServerError)
		return
	}

	newActive, err := h.service.GetActiveShoppingList(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "shopping complete run: get new active list", "error", err)
		http.Error(w, "impossible de charger la nouvelle liste", http.StatusInternalServerError)
		return
	}

	catalog, err := h.service.GetCatalogItems(ctx)
	if err != nil {
		slog.WarnContext(ctx, "shopping complete run: list catalog", "error", err)
	}

	total, checked := computeItemStats(newActive.Items)

	data := ShoppingPageData{
		Title:        "Liste de courses | Adytum",
		Page:         "shopping-active",
		ActiveRun:    newActive,
		CurrentRun:   newActive,
		CatalogItems: catalog,
		TotalItems:   total,
		CheckedItems: checked,
	}

	if r.Header.Get("HX-Request") == "true" {
		if r.Header.Get("HX-Target") == "shopping-items-container" {
			_ = h.renderer.Render(w, "shopping-items-fragment", data)
			return
		}
		_ = h.renderer.Render(w, "shopping-active", data)
		return
	}

	http.Redirect(w, r, "/practical/shopping", http.StatusSeeOther)
}

// HistoryList liste les sessions de courses archivées.
func (h *ShoppingHandler) HistoryList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	runs, err := h.service.ListHistory(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "shopping history: list", "error", err)
		http.Error(w, "impossible de charger l'historique", http.StatusInternalServerError)
		return
	}

	data := ShoppingPageData{
		Title:       "Historique des courses | Adytum",
		Page:        "shopping-history",
		HistoryRuns: runs,
	}

	if r.Header.Get("HX-Request") == "true" && r.URL.Query().Get("partial") == "true" {
		_ = h.renderer.Render(w, "shopping-history", data)
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(ctx, "shopping history: render home", "error", err)
		http.Error(w, "erreur de rendu", http.StatusInternalServerError)
	}
}

// HistoryDetail affiche le détail d'une session de courses archivée.
func (h *ShoppingHandler) HistoryDetail(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	runID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || runID <= 0 {
		http.Error(w, "identifiant invalide", http.StatusBadRequest)
		return
	}

	run, err := h.service.GetRunDetails(ctx, runID)
	if err != nil {
		slog.ErrorContext(ctx, "shopping history: get run", "id", runID, "error", err)
		http.Error(w, "session de courses introuvable", http.StatusNotFound)
		return
	}

	total, checked := computeItemStats(run.Items)

	data := ShoppingPageData{
		Title:        "Détail des courses | Adytum",
		Page:         "shopping-history-detail",
		SelectedRun:  run,
		TotalItems:   total,
		CheckedItems: checked,
	}

	if r.Header.Get("HX-Request") == "true" && r.URL.Query().Get("partial") == "true" {
		_ = h.renderer.Render(w, "shopping-history-detail", data)
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(ctx, "shopping history detail: render", "error", err)
		http.Error(w, "erreur de rendu", http.StatusInternalServerError)
	}
}
