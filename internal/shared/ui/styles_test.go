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
