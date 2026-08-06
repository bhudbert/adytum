package view

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRenderer(t *testing.T) {
	r, err := NewRenderer()
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	w := httptest.NewRecorder()
	err = r.Render(w, "home", struct {
		Title       string
		Page        string
		TaskCount   int
		PersonCount int
	}{
		Title: "Test Title",
		Page:  "dashboard",
	})
	if err != nil {
		t.Fatalf("failed to render 'home' template: %v", err)
	}

	if w.Code != 200 {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	if contentType := w.Header().Get("Content-Type"); !strings.Contains(contentType, "text/html") {
		t.Errorf("expected Content-Type text/html, got %s", contentType)
	}
}

func TestRenderer_InvalidTemplate(t *testing.T) {
	r, err := NewRenderer()
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	w := httptest.NewRecorder()
	err = r.Render(w, "non_existent_template_xyz", nil)
	if err == nil {
		t.Fatal("expected error when rendering non-existent template, got nil")
	}
}
