package sqlite_test

import (
	"context"
	"strconv"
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
	typesPlural, err := typeRepo.ListForEntity(ctx, "tasks")
	if err != nil || len(typesPlural) != 1 {
		t.Fatalf("expected 1 type for tasks (plural), got %d, err: %v", len(typesPlural), err)
	}

	// 2. Category
	cat, err := catRepo.Create(ctx, classificationdomain.MetadataCategory{
		Name:                  "Ampli",
		Description:           "Amplificateur audio",
		ApplicableEntityTypes: "knowledge,tasks",
	})
	if err != nil {
		t.Fatalf("create category: %v", err)
	}
	if cat.ID <= 0 {
		t.Fatalf("expected ID > 0, got %d", cat.ID)
	}
	catsKnowledge, err := catRepo.ListForEntity(ctx, "knowledge")
	if err != nil || len(catsKnowledge) != 1 {
		t.Fatalf("expected 1 category for knowledge, got %d, err: %v", len(catsKnowledge), err)
	}
	catsTasks, err := catRepo.ListForEntity(ctx, "task")
	if err != nil || len(catsTasks) != 1 {
		t.Fatalf("expected 1 category for task (singular against tasks), got %d, err: %v", len(catsTasks), err)
	}

	parentStr := strconv.FormatInt(cat.ID, 10)
	subCat, err := catRepo.Create(ctx, classificationdomain.MetadataCategory{
		ParentID:              &parentStr,
		Name:                  "Lampe",
		Description:           "Ampli à lampes",
		ApplicableEntityTypes: "knowledge,tasks",
	})
	if err != nil {
		t.Fatalf("create subcategory: %v", err)
	}
	if subCat.ParentIDValue() != parentStr {
		t.Fatalf("expected ParentID %s, got %s", parentStr, subCat.ParentIDValue())
	}

	subCats, err := catRepo.ListByParent(ctx, cat.ID)
	if err != nil || len(subCats) != 1 || subCats[0].Name != "Lampe" {
		t.Fatalf("unexpected ListByParent result: %#v, err: %v", subCats, err)
	}

	rootCats, err := catRepo.ListByParent(ctx, 0)
	if err != nil || len(rootCats) != 1 || rootCats[0].Name != "Ampli" {
		t.Fatalf("unexpected ListByParent(0) result: %#v, err: %v", rootCats, err)
	}

	// ListChildren test
	rootChildren, err := catRepo.ListChildren(ctx, nil, "knowledge")
	if err != nil || len(rootChildren) != 1 || rootChildren[0].Name != "Ampli" {
		t.Fatalf("unexpected ListChildren(nil) result: %#v, err: %v", rootChildren, err)
	}
	subChildren, err := catRepo.ListChildren(ctx, &parentStr, "knowledge")
	if err != nil || len(subChildren) != 1 || subChildren[0].Name != "Lampe" {
		t.Fatalf("unexpected ListChildren(&parentStr) result: %#v, err: %v", subChildren, err)
	}

	// Type ListChildren test
	subTypeStr := strconv.FormatInt(mt.ID, 10)
	subType, err := typeRepo.Create(ctx, classificationdomain.MetadataType{
		ParentID:              &subTypeStr,
		Name:                  "Critical Bug",
		Description:           "A critical bug",
		ApplicableEntityTypes: "task,project",
	})
	if err != nil {
		t.Fatalf("create sub type: %v", err)
	}
	if subType.ParentIDValue() != subTypeStr {
		t.Fatalf("expected subType ParentID %s, got %s", subTypeStr, subType.ParentIDValue())
	}
	rootTypes, err := typeRepo.ListChildren(ctx, nil, "task")
	if err != nil || len(rootTypes) != 1 || rootTypes[0].Name != "Bug" {
		t.Fatalf("unexpected type ListChildren(nil): %#v, err: %v", rootTypes, err)
	}
	childTypes, err := typeRepo.ListChildren(ctx, &subTypeStr, "task")
	if err != nil || len(childTypes) != 1 || childTypes[0].Name != "Critical Bug" {
		t.Fatalf("unexpected type ListChildren(&subTypeStr): %#v, err: %v", childTypes, err)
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
