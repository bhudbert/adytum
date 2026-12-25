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

func TestSQLite_LegacyRevisionCardsAutoMigration(t *testing.T) {
	ctx := context.Background()
	db, err := sharedsqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	_, err = db.ExecContext(ctx, `
		CREATE TABLE metadata_categories (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE metadata_types (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE metadata_tags (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE revision_subjects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			color TEXT NOT NULL DEFAULT '#4f46e5',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			deleted_at DATETIME NULL
		);
		CREATE TABLE revision_cards (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			subject_id INTEGER,
			book_id TEXT,
			title TEXT NOT NULL,
			format TEXT NOT NULL DEFAULT 'TWO_STEPS',
			step1_content TEXT NOT NULL DEFAULT '',
			step2_content TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			deleted_at DATETIME NULL
		);
	`)
	if err != nil {
		t.Fatalf("setup legacy tables: %v", err)
	}

	if err := sqlite.EnsureKnowledgeSchema(ctx, db); err != nil {
		t.Fatalf("initial ensure schema: %v", err)
	}

	_, err = db.ExecContext(ctx, `INSERT INTO knowledge_entries (id, title, entry_type, is_published) VALUES ('existing-book-go', 'Go Avancé', 'BOOK', 1)`)
	if err != nil {
		t.Fatalf("insert existing book: %v", err)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO revision_subjects (id, title, description, color) VALUES
			(1, 'go avancé', 'Ancien sujet Go', '#059669'),
			(2, 'Vocabulaire Japonais', 'JLPT N5', '#e11d48');
		INSERT INTO revision_cards (subject_id, title, step1_content) VALUES
			(1, 'Goroutines', 'Lightweight threads'),
			(2, 'Arigatou', 'Merci');
	`)
	if err != nil {
		t.Fatalf("insert legacy subjects/cards: %v", err)
	}

	// Run schema migration twice to confirm idempotency
	if err := sqlite.EnsureKnowledgeSchema(ctx, db); err != nil {
		t.Fatalf("migrate 1: %v", err)
	}
	if err := sqlite.EnsureKnowledgeSchema(ctx, db); err != nil {
		t.Fatalf("migrate 2: %v", err)
	}

	var bookID1, bookID2 string
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(book_id, '') FROM revision_cards WHERE title = 'Goroutines'`).Scan(&bookID1); err != nil {
		t.Fatalf("query card 1: %v", err)
	}
	if bookID1 != "existing-book-go" {
		t.Fatalf("expected card 1 to attach to existing-book-go, got %q", bookID1)
	}

	if err := db.QueryRowContext(ctx, `SELECT COALESCE(book_id, '') FROM revision_cards WHERE title = 'Arigatou'`).Scan(&bookID2); err != nil {
		t.Fatalf("query card 2: %v", err)
	}
	if bookID2 != "migrated-rev-book-2" {
		t.Fatalf("expected card 2 to attach to migrated-rev-book-2, got %q", bookID2)
	}

	var domTitle, domColor string
	if err := db.QueryRowContext(ctx, `SELECT title, color FROM knowledge_domains WHERE id = 'migrated-rev-subj-2'`).Scan(&domTitle, &domColor); err != nil {
		t.Fatalf("query migrated domain: %v", err)
	}
	if domTitle != "Vocabulaire Japonais" || domColor != "#e11d48" {
		t.Fatalf("unexpected migrated domain: %q / %q", domTitle, domColor)
	}
}

func TestSQLite_DeleteDomainCascadesBooksPagesAndRevisionCards(t *testing.T) {
	ctx := context.Background()
	db, err := sharedsqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	_, err = db.ExecContext(ctx, `
		CREATE TABLE metadata_categories (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE metadata_types (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE metadata_tags (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE revision_cards (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			subject_id INTEGER,
			book_id TEXT,
			title TEXT NOT NULL,
			format TEXT NOT NULL DEFAULT 'TWO_STEPS',
			step1_content TEXT NOT NULL DEFAULT '',
			step2_content TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			deleted_at DATETIME NULL
		);
	`)
	if err != nil {
		t.Fatalf("setup tables: %v", err)
	}
	if err := sqlite.EnsureKnowledgeSchema(ctx, db); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}

	domRepo := sqlite.NewKnowledgeDomainRepository(db)
	entryRepo := sqlite.NewKnowledgeEntryRepository(db)
	hierRepo := sqlite.NewKnowledgeHierarchyRepository(db)

	dom := &domain.KnowledgeDomain{ID: "dom-del", Title: "À supprimer", Color: "#e11d48"}
	if err := domRepo.Create(ctx, dom); err != nil {
		t.Fatalf("create domain: %v", err)
	}
	book := &domain.KnowledgeEntry{ID: "book-del", DomainID: &dom.ID, Title: "Manuel 1", EntryType: domain.EntryTypeBook}
	chap := &domain.KnowledgeEntry{ID: "chap-del", Title: "Chap 1", EntryType: domain.EntryTypeChapter}
	page := &domain.KnowledgeEntry{ID: "page-del", Title: "Page 1", EntryType: domain.EntryTypePage}
	for _, e := range []*domain.KnowledgeEntry{book, chap, page} {
		if err := entryRepo.Create(ctx, e); err != nil {
			t.Fatalf("create entry %s: %v", e.ID, err)
		}
	}
	if err := hierRepo.AddChild(ctx, book.ID, chap.ID, 1); err != nil {
		t.Fatalf("link book->chap: %v", err)
	}
	if err := hierRepo.AddChild(ctx, chap.ID, page.ID, 1); err != nil {
		t.Fatalf("link chap->page: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO revision_cards (book_id, title, step1_content) VALUES (?, 'Q1', 'R1')`, book.ID); err != nil {
		t.Fatalf("insert card: %v", err)
	}

	// Delete the domain
	if err := domRepo.Delete(ctx, dom.ID); err != nil {
		t.Fatalf("delete domain: %v", err)
	}

	// Verify domain, book, chapter, page, and revision card are all soft-deleted
	var activeEntries, activeCards int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM knowledge_entries WHERE deleted_at IS NULL`).Scan(&activeEntries)
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM revision_cards WHERE deleted_at IS NULL`).Scan(&activeCards)
	if activeEntries != 0 {
		t.Fatalf("expected 0 active knowledge_entries after domain delete, got %d", activeEntries)
	}
	if activeCards != 0 {
		t.Fatalf("expected 0 active revision_cards after domain delete, got %d", activeCards)
	}
}

func TestSQLite_SubDomainAndIconCascadeDelete(t *testing.T) {
	ctx := context.Background()
	db, err := sharedsqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	_, err = db.ExecContext(ctx, `
		CREATE TABLE metadata_categories (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE metadata_types (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE metadata_tags (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE revision_cards (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			subject_id INTEGER,
			book_id TEXT,
			title TEXT NOT NULL,
			format TEXT NOT NULL DEFAULT 'TWO_STEPS',
			step1_content TEXT NOT NULL DEFAULT '',
			step2_content TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			deleted_at DATETIME NULL
		);
	`)
	if err != nil {
		t.Fatalf("setup tables: %v", err)
	}
	if err := sqlite.EnsureKnowledgeSchema(ctx, db); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}

	domRepo := sqlite.NewKnowledgeDomainRepository(db)
	entryRepo := sqlite.NewKnowledgeEntryRepository(db)

	parent := &domain.KnowledgeDomain{ID: "dom-parent", Title: "Informatique", Color: "#4f46e5", Icon: "💻"}
	if err := domRepo.Create(ctx, parent); err != nil {
		t.Fatalf("create parent domain: %v", err)
	}
	child := &domain.KnowledgeDomain{ID: "dom-child", ParentID: &parent.ID, Title: "DevOps", Color: "#059669", Icon: "⚙️"}
	if err := domRepo.Create(ctx, child); err != nil {
		t.Fatalf("create child domain: %v", err)
	}

	fetched, err := domRepo.GetByID(ctx, child.ID)
	if err != nil {
		t.Fatalf("get child domain: %v", err)
	}
	if fetched.ParentIDValue() != parent.ID || fetched.Icon != "⚙️" || fetched.Color != "#059669" {
		t.Fatalf("unexpected child domain: %+v", fetched)
	}

	book := &domain.KnowledgeEntry{ID: "book-sub", DomainID: &child.ID, Title: "Kubernetes", EntryType: domain.EntryTypeBook}
	if err := entryRepo.Create(ctx, book); err != nil {
		t.Fatalf("create book in sub-domain: %v", err)
	}

	if err := domRepo.Delete(ctx, parent.ID); err != nil {
		t.Fatalf("delete parent domain: %v", err)
	}

	var activeDomains, activeEntries int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM knowledge_domains WHERE deleted_at IS NULL`).Scan(&activeDomains)
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM knowledge_entries WHERE deleted_at IS NULL`).Scan(&activeEntries)
	if activeDomains != 0 || activeEntries != 0 {
		t.Fatalf("expected 0 active domains and entries after parent delete, got domains=%d entries=%d", activeDomains, activeEntries)
	}
}

func TestSQLite_ReorderAndMoveSubDomain(t *testing.T) {
	ctx := context.Background()
	db, err := sharedsqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	_, _ = db.ExecContext(ctx, `
		CREATE TABLE metadata_categories (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE metadata_types (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE metadata_tags (id INTEGER PRIMARY KEY, name TEXT);
	`)
	if err := sqlite.EnsureKnowledgeSchema(ctx, db); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}

	domRepo := sqlite.NewKnowledgeDomainRepository(db)
	root := &domain.KnowledgeDomain{ID: "r1", Title: "Tech", DisplayOrder: 1}
	domA := &domain.KnowledgeDomain{ID: "d1", ParentID: &root.ID, Title: "Dev", DisplayOrder: 1}
	domB := &domain.KnowledgeDomain{ID: "d2", ParentID: &root.ID, Title: "Ops", DisplayOrder: 2}
	sub1 := &domain.KnowledgeDomain{ID: "s1", ParentID: &domA.ID, Title: "Go", DisplayOrder: 1}
	sub2 := &domain.KnowledgeDomain{ID: "s2", ParentID: &domA.ID, Title: "Rust", DisplayOrder: 2}
	for _, d := range []*domain.KnowledgeDomain{root, domA, domB, sub1, sub2} {
		if err := domRepo.Create(ctx, d); err != nil {
			t.Fatalf("create %s: %v", d.ID, err)
		}
	}

	// Reorder domB before domA under root
	if err := domRepo.Reorder(ctx, &root.ID, []string{domB.ID, domA.ID}); err != nil {
		t.Fatalf("reorder lvl1: %v", err)
	}
	// Move sub2 from domA into domB
	if err := domRepo.Reorder(ctx, &domB.ID, []string{sub2.ID}); err != nil {
		t.Fatalf("move sub2 to domB: %v", err)
	}
	if err := domRepo.Reorder(ctx, &domA.ID, []string{sub1.ID}); err != nil {
		t.Fatalf("reorder domA remaining: %v", err)
	}

	gotB, err := domRepo.GetByID(ctx, domB.ID)
	if err != nil || gotB.DisplayOrder != 1 {
		t.Fatalf("expected domB DisplayOrder=1, got %+v (err=%v)", gotB, err)
	}
	gotSub2, err := domRepo.GetByID(ctx, sub2.ID)
	if err != nil || gotSub2.ParentIDValue() != domB.ID || gotSub2.DisplayOrder != 1 {
		t.Fatalf("expected sub2 moved to domB with DisplayOrder=1, got %+v (err=%v)", gotSub2, err)
	}
}
