package tui_test

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	knowledgetui "adytum/internal/core/knowledge/adapters/in/tui"
	knowledgesqlite "adytum/internal/core/knowledge/adapters/out/sqlite"
	knowledgeapp "adytum/internal/core/knowledge/application"
	knowledgedomain "adytum/internal/core/knowledge/domain"
	classificationsqlite "adytum/internal/shared/classification/adapters/out/sqlite"
	classificationapp "adytum/internal/shared/classification/application"
	"adytum/internal/shared/sqlite"
)

func TestKnowledgeCLIModel(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure schemas: %v", err)
	}

	entryRepo := knowledgesqlite.NewKnowledgeEntryRepository(db)
	fieldDefRepo := knowledgesqlite.NewCategoryFieldDefinitionRepository(db)
	propRepo := knowledgesqlite.NewEntryPropertyValueRepository(db)
	linkRepo := knowledgesqlite.NewKnowledgeLinkRepository(db)
	courseRepo := knowledgesqlite.NewCourseRepository(db)

	catRepo := classificationsqlite.NewMetadataCategoryRepository(db)
	catService := classificationapp.NewMetadataCategoryService(catRepo)

	knowledgeService := knowledgeapp.NewKnowledgeService(
		entryRepo,
		fieldDefRepo,
		propRepo,
		linkRepo,
		courseRepo,
	)

	if err := knowledgeService.CreateEntry(ctx, &knowledgedomain.KnowledgeEntry{
		Title:           "Fiche Filtre Moog",
		Summary:         "Spécifications du filtre en échelle",
		EntryType:       knowledgedomain.EntryTypeSpecSheet,
		ContentMarkdown: "## Caractéristiques techniques\n- Pente: 24dB/oct",
		IsPublished:     true,
	}); err != nil {
		t.Fatalf("create entry: %v", err)
	}

	model := knowledgetui.NewModel(knowledgeService, catService)
	model.SetSize(120, 35)

	view := model.View()
	if !strings.Contains(view, "Fiche Filtre Moog") {
		t.Errorf("expected view to contain 'Fiche Filtre Moog', got: %s", view)
	}

	// Ouvrir la fiche avec Entrée
	_, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	detailView := model.View()
	if !strings.Contains(detailView, "FICHE : Fiche Filtre Moog") {
		t.Errorf("expected detail view to contain 'FICHE : Fiche Filtre Moog', got: %s", detailView)
	}
}
