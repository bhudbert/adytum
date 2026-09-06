package ui_test

import (
	"strings"
	"testing"

	"adytum/internal/shared/ui"
)

func TestRenderHeader(t *testing.T) {
	header := ui.RenderHeader(0, 100)
	if !strings.Contains(header, "ADYTUM") {
		t.Errorf("expected header to contain 'ADYTUM', got: %s", header)
	}
	if !strings.Contains(header, "Agenda") {
		t.Errorf("expected header to contain 'Agenda', got: %s", header)
	}
	if !strings.Contains(header, "uConsole") {
		t.Errorf("expected header to contain 'uConsole', got: %s", header)
	}
}

func TestRenderTwoTierHeader(t *testing.T) {
	// Menu 0: Organisation
	h0 := ui.RenderTwoTierHeader(0, 0, 120)
	if !strings.Contains(h0, "Organisation") || !strings.Contains(h0, "Agenda") {
		t.Errorf("expected menu 0 to have Organisation and Agenda, got: %s", h0)
	}

	// Menu 1: Connaissances
	h1 := ui.RenderTwoTierHeader(1, 1, 120)
	if !strings.Contains(h1, "Connaissances") || !strings.Contains(h1, "Révisions") {
		t.Errorf("expected menu 1 to have Connaissances and Révisions, got: %s", h1)
	}

	// Menu 2: Pratique
	h2 := ui.RenderTwoTierHeader(2, 0, 120)
	if !strings.Contains(h2, "Pratique") || !strings.Contains(h2, "Courses") {
		t.Errorf("expected menu 2 to have Pratique and Courses, got: %s", h2)
	}

	// Menu 3: Paramètres
	h3 := ui.RenderTwoTierHeader(3, 3, 120)
	if !strings.Contains(h3, "Paramètres") || !strings.Contains(h3, "Synchronisation") {
		t.Errorf("expected menu 3 to have Paramètres and Synchronisation, got: %s", h3)
	}

	// Menu 4: Documents
	h4 := ui.RenderTwoTierHeader(4, 0, 120)
	if !strings.Contains(h4, "Documents") || !strings.Contains(h4, "PDF") || !strings.Contains(h4, "Audio") {
		t.Errorf("expected menu 4 to have Documents, PDF, and Audio, got: %s", h4)
	}
}

func TestRenderFooter(t *testing.T) {
	shortcuts := []ui.Shortcut{
		{Key: "j/k", Desc: "Naviguer"},
		{Key: "Enter", Desc: "Ouvrir"},
	}
	footer := ui.RenderFooter(shortcuts, "Test message", 100)
	if !strings.Contains(footer, "Naviguer") {
		t.Errorf("expected footer to contain 'Naviguer', got: %s", footer)
	}
	if !strings.Contains(footer, "Test message") {
		t.Errorf("expected footer to contain 'Test message', got: %s", footer)
	}
}
