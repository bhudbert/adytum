package view

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProjectRoot(t *testing.T) {
	root, err := ProjectRoot()
	if err != nil {
		t.Fatalf("unexpected error getting project root: %v", err)
	}

	if root == "" {
		t.Fatal("expected non-empty project root path")
	}

	// Verify go.mod exists in the returned project root
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("go.mod not found in project root %s: %v", root, err)
	}
}

func TestTemplatesFiles(t *testing.T) {
	files, err := TemplatesFiles()
	if err != nil {
		t.Fatalf("unexpected error getting templates files: %v", err)
	}

	if len(files) == 0 {
		t.Fatal("expected at least one template file path")
	}

	for _, file := range files {
		if file == "" {
			t.Errorf("found empty path in template files slice")
		}
	}
}

func TestStaticDir(t *testing.T) {
	dir, err := StaticDir()
	if err != nil {
		t.Fatalf("unexpected error getting static dir: %v", err)
	}

	if dir == "" {
		t.Fatal("expected non-empty static dir path")
	}
}
