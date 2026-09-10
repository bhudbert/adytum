package web_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	knowledgeweb "adytum/internal/core/knowledge/adapters/in/web"
	"adytum/internal/view"
)

func setupTestRenderer(t *testing.T) *view.Renderer {
	t.Helper()
	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("failed to initialize renderer: %v", err)
	}
	return renderer
}

func TestMusicDemoHandler_SecondaryNav(t *testing.T) {
	renderer := setupTestRenderer(t)
	handler := knowledgeweb.NewMusicDemoHandler(renderer)

	req := httptest.NewRequest(http.MethodGet, "/nav/secondary/music", nil)
	w := httptest.NewRecorder()

	handler.SecondaryNav(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200 OK, got %d", resp.StatusCode)
	}

	body := w.Body.String()
	expectedTerms := []string{
		"Musique",
		"Connaissances",
		"Guitare",
		"Synthé",
		"Piano",
		"Amplis & Pédales",
		"Batterie / Rythmes",
	}

	for _, term := range expectedTerms {
		if !strings.Contains(body, term) {
			t.Errorf("expected response body to contain %q, but it was missing", term)
		}
	}
}

func TestMusicDemoHandler_MusicIndex(t *testing.T) {
	renderer := setupTestRenderer(t)
	handler := knowledgeweb.NewMusicDemoHandler(renderer)

	req := httptest.NewRequest(http.MethodGet, "/demo/music", nil)
	w := httptest.NewRecorder()

	handler.MusicIndex(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("expected status 303 See Other, got %d", resp.StatusCode)
	}

	loc := resp.Header.Get("Location")
	if loc != "/demo/music/guitare" {
		t.Fatalf("expected redirect to /demo/music/guitare, got %q", loc)
	}
}

func TestMusicDemoHandler_TopicDetail_HTMX(t *testing.T) {
	renderer := setupTestRenderer(t)
	handler := knowledgeweb.NewMusicDemoHandler(renderer)

	topics := []struct {
		topic        string
		expectedName string
	}{
		{"guitare", "Guitare"},
		{"synthe", "Synthétiseurs"},
		{"piano", "Piano"},
		{"amplis", "Amplificateurs"},
		{"batterie", "Batterie"},
	}

	for _, tt := range topics {
		t.Run(tt.topic, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/demo/music/"+tt.topic, nil)
			req.Header.Set("HX-Request", "true")
			w := httptest.NewRecorder()

			handler.TopicDetail(w, req)

			resp := w.Result()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("expected status 200 OK, got %d", resp.StatusCode)
			}

			body := w.Body.String()
			if !strings.Contains(body, tt.expectedName) {
				t.Errorf("expected body to contain %q, got: %s", tt.expectedName, body)
			}

			// In HTMX mode, it should be a partial, NOT the full document
			if strings.Contains(body, "<!doctype html>") {
				t.Errorf("expected partial fragment in HTMX mode, but received full HTML document")
			}
		})
	}
}

func TestMusicDemoHandler_TopicDetail_FullPage(t *testing.T) {
	renderer := setupTestRenderer(t)
	handler := knowledgeweb.NewMusicDemoHandler(renderer)

	req := httptest.NewRequest(http.MethodGet, "/demo/music/guitare", nil)
	w := httptest.NewRecorder()

	handler.TopicDetail(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200 OK, got %d", resp.StatusCode)
	}

	body := w.Body.String()
	if !strings.Contains(body, "<!doctype html>") {
		t.Errorf("expected full HTML document for non-HTMX request")
	}

	if !strings.Contains(body, "Guitare") {
		t.Errorf("expected body to contain topic title")
	}
}
