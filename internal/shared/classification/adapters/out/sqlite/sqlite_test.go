package sqlite_test

import (
	"context"
	"testing"

	classificationsqlite "adytum/internal/shared/classification/adapters/out/sqlite"
	classificationdomain "adytum/internal/shared/classification/domain"
	"adytum/internal/shared/sqlite"
)

func TestClassificationRepositories_SQLite(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	if err := classificationsqlite.EnsureMetadataTypeSchema(ctx, db); err != nil {
		t.Fatalf("ensure type schema: %v", err)
	}
	if err := classificationsqlite.EnsureMetadataCategorySchema(ctx, db); err != nil {
		t.Fatalf("ensure category schema: %v", err)
	}
	if err := classificationsqlite.EnsureCategoryFieldDefinitionSchema(ctx, db); err != nil {
		t.Fatalf("ensure category fields schema: %v", err)
	}
	if err := classificationsqlite.EnsureMetadataTagSchema(ctx, db); err != nil {
		t.Fatalf("ensure tag schema: %v", err)
	}

	typeRepo := classificationsqlite.NewMetadataTypeRepository(db)
	catRepo := classificationsqlite.NewMetadataCategoryRepository(db)
	fieldRepo := classificationsqlite.NewCategoryFieldRepository(db)
	tagRepo := classificationsqlite.NewMetadataTagRepository(db)

	// 1. Type
	mt, err := typeRepo.Create(ctx, classificationdomain.MetadataType{
		Name:                  "Bug",
		Description:           "An issue",
		ApplicableEntityTypes: "task,project",
	})
	if err != nil {
		t.Fatalf("create type: %v", err)
	}
	if mt.ID <= 0 {
		t.Fatalf("expected ID > 0, got %d", mt.ID)
	}
	types, err := typeRepo.ListForEntity(ctx, "task")
	if err != nil || len(types) != 1 {
		t.Fatalf("expected 1 type for task, got %d, err: %v", len(types), err)
	}

	// 2. Category
	cat, err := catRepo.Create(ctx, classificationdomain.MetadataCategory{
		Name:                  "Ampli",
		Description:           "Amplificateur audio",
		ApplicableEntityTypes: "knowledge_entry",
	})
	if err != nil {
		t.Fatalf("create category: %v", err)
	}
	if cat.ID <= 0 {
		t.Fatalf("expected ID > 0, got %d", cat.ID)
	}

	// 3. Field Definition
	field := &classificationdomain.FieldDefinition{
		CategoryID:   cat.ID,
		FieldKey:     "power_watts",
		Label:        "Puissance (W)",
		FieldType:    classificationdomain.FieldTypeInt,
		IsRequired:   true,
		DisplayOrder: 1,
	}
	if err := fieldRepo.Create(ctx, field); err != nil {
		t.Fatalf("create field def: %v", err)
	}
	if field.ID <= 0 {
		t.Fatalf("expected field ID > 0, got %d", field.ID)
	}

	fields, err := fieldRepo.ListByCategoryID(ctx, cat.ID)
	if err != nil || len(fields) != 1 {
		t.Fatalf("expected 1 field for category, got %d, err: %v", len(fields), err)
	}

	// 4. Tag & Association
	tag, err := tagRepo.Create(ctx, classificationdomain.MetadataTag{
		Name:                  "Urgent",
		ApplicableEntityTypes: "task",
	})
	if err != nil {
		t.Fatalf("create tag: %v", err)
	}
	if err := tagRepo.AddTagToEntity(ctx, "task", 42, tag.ID); err != nil {
		t.Fatalf("add tag to entity: %v", err)
	}
	entityTags, err := tagRepo.FindEntityTags(ctx, "task", 42)
	if err != nil || len(entityTags) != 1 {
		t.Fatalf("expected 1 tag for entity, got %d, err: %v", len(entityTags), err)
	}
}
