package sqlite_test

import (
	"context"
	"testing"

	"adytum/internal/core/knowledge/adapters/out/sqlite"
	"adytum/internal/core/knowledge/domain"
	classificationsqlite "adytum/internal/shared/classification/adapters/out/sqlite"
	classificationdomain "adytum/internal/shared/classification/domain"
	sharedsqlite "adytum/internal/shared/sqlite"
)

func TestStructuredKnowledge_SQLite(t *testing.T) {
	ctx := context.Background()
	db, err := sharedsqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open in-memory db: %v", err)
	}
	defer db.Close()

	if err := classificationsqlite.EnsureMetadataTypeSchema(ctx, db); err != nil {
		t.Fatalf("ensure type schema: %v", err)
	}
	if err := classificationsqlite.EnsureMetadataCategorySchema(ctx, db); err != nil {
		t.Fatalf("ensure category schema: %v", err)
	}
	if err := classificationsqlite.EnsureMetadataTagSchema(ctx, db); err != nil {
		t.Fatalf("ensure tag schema: %v", err)
	}
	if err := sqlite.EnsureKnowledgeSchema(ctx, db); err != nil {
		t.Fatalf("ensure knowledge schema: %v", err)
	}

	typeRepo := classificationsqlite.NewMetadataTypeRepository(db)
	docType, err := typeRepo.Create(ctx, classificationdomain.MetadataType{
		Name:                  "Manuel de Référence",
		Description:           "Documentation technique structurée",
		ApplicableEntityTypes: "knowledge",
	})
	if err != nil {
		t.Fatalf("create type: %v", err)
	}

	tagRepo := classificationsqlite.NewMetadataTagRepository(db)
	tag, err := tagRepo.Create(ctx, classificationdomain.MetadataTag{
		Name:                  "Débutant",
		Description:           "Niveau débutant",
		ApplicableEntityTypes: "knowledge",
	})
	if err != nil {
		t.Fatalf("create tag: %v", err)
	}

	catRepo := classificationsqlite.NewMetadataCategoryRepository(db)
	cat, err := catRepo.Create(ctx, classificationdomain.MetadataCategory{
		Name:                  "Musique",
		Description:           "Théorie et pratique musicale",
		ApplicableEntityTypes: "knowledge",
	})
	if err != nil {
		t.Fatalf("create category: %v", err)
	}

	entryRepo := sqlite.NewKnowledgeEntryRepository(db)
	hierRepo := sqlite.NewKnowledgeHierarchyRepository(db)

	// 1. Create Book
	book := &domain.KnowledgeEntry{
		ID:          "book-1",
		CategoryID:  cat.ID,
		TypeID:      &docType.ID,
		Status:      domain.StatusCompleted,
		TagIDs:      []int64{tag.ID},
		Title:       "Manuel de Guitare Moderne",
		Slug:        "manuel-de-guitare-moderne",
		Summary:     "Guide complet de la guitare",
		EntryType:   domain.EntryTypeBook,
		IsPublished: true,
	}
	if err := entryRepo.Create(ctx, book); err != nil {
		t.Fatalf("create book: %v", err)
	}

	gotBook, err := entryRepo.GetByID(ctx, "book-1")
	if err != nil {
		t.Fatalf("get book: %v", err)
	}
	if gotBook.Title != "Manuel de Guitare Moderne" || gotBook.CategoryName != "Musique" || gotBook.TypeName != "Manuel de Référence" || gotBook.Status != domain.StatusCompleted {
		t.Fatalf("unexpected book: %+v", gotBook)
	}
	if len(gotBook.TagIDs) != 1 || gotBook.TagIDs[0] != tag.ID || len(gotBook.TagNames) != 1 || gotBook.TagNames[0] != "Débutant" {
		t.Fatalf("unexpected tags for book: IDs=%v Names=%v", gotBook.TagIDs, gotBook.TagNames)
	}

	// Test Filtering
	filterType := docType.ID
	filtered, err := entryRepo.ListFiltered(ctx, domain.EntryFilter{TypeID: &filterType})
	if err != nil || len(filtered) != 1 {
		t.Fatalf("expected 1 filtered by type, got %d, err: %v", len(filtered), err)
	}

	// 2. Create Chapter 1 and Chapter 2
	chap1 := &domain.KnowledgeEntry{
		ID:          "chap-1",
		CategoryID:  cat.ID,
		Title:       "Chapitre 1 : Les Gammes",
		EntryType:   domain.EntryTypeChapter,
		IsPublished: true,
	}
	if err := entryRepo.Create(ctx, chap1); err != nil {
		t.Fatalf("create chap1: %v", err)
	}
	if err := hierRepo.AddChild(ctx, book.ID, chap1.ID, 1); err != nil {
		t.Fatalf("add chap1 to book: %v", err)
	}

	chap2 := &domain.KnowledgeEntry{
		ID:          "chap-2",
		CategoryID:  cat.ID,
		Title:       "Chapitre 2 : Les Accords",
		EntryType:   domain.EntryTypeChapter,
		IsPublished: true,
	}
	if err := entryRepo.Create(ctx, chap2); err != nil {
		t.Fatalf("create chap2: %v", err)
	}
	if err := hierRepo.AddChild(ctx, book.ID, chap2.ID, 2); err != nil {
		t.Fatalf("add chap2 to book: %v", err)
	}

	// 3. Create Pages under Chapter 1
	p1 := &domain.KnowledgeEntry{
		ID:              "page-1",
		CategoryID:      cat.ID,
		Title:           "Gamme Pentatonique",
		ContentMarkdown: "# Gamme Pentatonique\n\nVoici les 5 positions...",
		EntryType:       domain.EntryTypePage,
		IsPublished:     true,
	}
	if err := entryRepo.Create(ctx, p1); err != nil {
		t.Fatalf("create p1: %v", err)
	}
	if err := hierRepo.AddChild(ctx, chap1.ID, p1.ID, 1); err != nil {
		t.Fatalf("add p1 to chap1: %v", err)
	}

	// 4. Verify Children
	bookChildren, err := hierRepo.GetChildren(ctx, book.ID)
	if err != nil || len(bookChildren) != 2 {
		t.Fatalf("expected 2 chapters, got %d, err: %v", len(bookChildren), err)
	}
	if bookChildren[0].ChildEntryID != "chap-1" || bookChildren[1].ChildEntryID != "chap-2" {
		t.Fatalf("unexpected order: %+v", bookChildren)
	}

	// 5. Test Reordering
	if err := hierRepo.ReorderChildren(ctx, book.ID, []string{"chap-2", "chap-1"}); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	reordered, err := hierRepo.GetChildren(ctx, book.ID)
	if err != nil || len(reordered) != 2 {
		t.Fatalf("reorder query error: %v", err)
	}
	if reordered[0].ChildEntryID != "chap-2" || reordered[1].ChildEntryID != "chap-1" {
		t.Fatalf("expected chap-2 first, got: %+v", reordered)
	}

	// 6. Test Book Traversal
	rootBookID, err := hierRepo.GetBookIDForEntry(ctx, "page-1")
	if err != nil || rootBookID != "book-1" {
		t.Fatalf("expected root book-1, got %s, err: %v", rootBookID, err)
	}

	// 7. Test ListBooksByCategory
	books, err := entryRepo.ListBooksByCategory(ctx, cat.ID)
	if err != nil || len(books) != 1 || books[0].ID != "book-1" {
		t.Fatalf("expected 1 book, got: %+v, err: %v", books, err)
	}

	// 8. Test MoveAndReorderNode (reparenting chap-1 under chap-2, and moving page-1 under chap-2)
	if err := hierRepo.MoveAndReorderNode(ctx, chap2.ID, chap1.ID, []string{chap1.ID}); err != nil {
		t.Fatalf("move chap1 under chap2: %v", err)
	}
	chap2Children, err := hierRepo.GetChildren(ctx, chap2.ID)
	if err != nil || len(chap2Children) != 1 || chap2Children[0].ChildEntryID != chap1.ID {
		t.Fatalf("expected chap1 under chap2, got: %+v, err: %v", chap2Children, err)
	}
	rootBookAfterMove, err := hierRepo.GetBookIDForEntry(ctx, "page-1")
	if err != nil || rootBookAfterMove != "book-1" {
		t.Fatalf("expected root book-1 after reparenting, got %s, err: %v", rootBookAfterMove, err)
	}
}
