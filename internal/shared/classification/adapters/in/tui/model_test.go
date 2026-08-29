package tui_test

import (
	"context"
	"strings"
	"testing"

	classificationtui "adytum/internal/shared/classification/adapters/in/tui"
	classificationsqlite "adytum/internal/shared/classification/adapters/out/sqlite"
	classificationapp "adytum/internal/shared/classification/application"
	classificationdomain "adytum/internal/shared/classification/domain"
	"adytum/internal/shared/sqlite"
)

func TestClassificationCLIModel(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure schemas: %v", err)
	}

	catRepo := classificationsqlite.NewMetadataCategoryRepository(db)
	fieldRepo := classificationsqlite.NewCategoryFieldRepository(db)

	catService := classificationapp.NewMetadataCategoryService(catRepo)
	fieldService := classificationapp.NewCategoryFieldService(fieldRepo)

	_, err = catService.Create(ctx, classificationdomain.MetadataCategory{
		Name:                  "Synthétiseurs",
		Description:           "Instruments analogiques et numériques",
		ApplicableEntityTypes: "knowledge_entry",
	})
	if err != nil {
		t.Fatalf("create category: %v", err)
	}

	model := classificationtui.NewModel(catService, fieldService)
	model.SetSize(120, 35)

	view := model.View()
	if !strings.Contains(view, "CATÉGORIES D'ENTITÉS") {
		t.Errorf("expected view to contain 'CATÉGORIES D'ENTITÉS', got: %s", view)
	}
	if !strings.Contains(view, "Synthétiseurs") {
		t.Errorf("expected view to contain 'Synthétiseurs', got: %s", view)
	}
}
