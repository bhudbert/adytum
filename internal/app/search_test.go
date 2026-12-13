package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"adytum/internal/view"
)

func TestSearchHandlerEmptyQueryReturnsQuickNav(t *testing.T) {
	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("new renderer: %v", err)
	}

	h := newSearchHandler(renderer, nil, nil, nil, nil, nil, nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/search", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, "Navigation rapide") || !strings.Contains(body, "/metadata/categories") {
		t.Errorf("expected quick navigation links in empty search response, got:\n%s", body)
	}
}

func TestSearchHandlerNoResults(t *testing.T) {
	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("new renderer: %v", err)
	}

	h := newSearchHandler(renderer, nil, nil, nil, nil, nil, nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/search?q=inexistant-xyz", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Aucun résultat") {
		t.Errorf("expected empty-state message, got:\n%s", w.Body.String())
	}
}
