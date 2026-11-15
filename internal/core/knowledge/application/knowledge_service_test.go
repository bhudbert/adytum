package application_test

import (
	"context"
	"testing"

	"adytum/internal/core/knowledge/application"
	"adytum/internal/core/knowledge/domain"
)

type mockEntryRepo struct {
	entries map[string]*domain.KnowledgeEntry
}

func newMockEntryRepo() *mockEntryRepo {
	return &mockEntryRepo{entries: make(map[string]*domain.KnowledgeEntry)}
}

func (m *mockEntryRepo) Create(ctx context.Context, entry *domain.KnowledgeEntry) error {
	m.entries[entry.ID] = entry
	return nil
}

func (m *mockEntryRepo) GetByID(ctx context.Context, id string) (*domain.KnowledgeEntry, error) {
	entry, ok := m.entries[id]
	if !ok || entry.DeletedAt != nil {
		return nil, domain.ErrNotFound
	}
	return entry, nil
}

func (m *mockEntryRepo) GetBySlug(ctx context.Context, slug string) (*domain.KnowledgeEntry, error) {
	for _, entry := range m.entries {
		if entry.Slug == slug && entry.DeletedAt == nil {
			return entry, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockEntryRepo) Update(ctx context.Context, entry *domain.KnowledgeEntry) error {
	if _, ok := m.entries[entry.ID]; !ok {
		return domain.ErrNotFound
	}
	m.entries[entry.ID] = entry
	return nil
}

func (m *mockEntryRepo) Delete(ctx context.Context, id string) error {
	entry, ok := m.entries[id]
	if !ok {
		return domain.ErrNotFound
	}
	now := entry.UpdatedAt
	entry.DeletedAt = &now
	return nil
}

func (m *mockEntryRepo) ListBooksByCategory(ctx context.Context, categoryID int64) ([]domain.KnowledgeEntry, error) {
	books := make([]domain.KnowledgeEntry, 0)
	for _, entry := range m.entries {
		if entry.CategoryID == categoryID && entry.EntryType == domain.EntryTypeBook && entry.DeletedAt == nil {
			books = append(books, *entry)
		}
	}
	return books, nil
}

func (m *mockEntryRepo) ListAllBooks(ctx context.Context) ([]domain.KnowledgeEntry, error) {
	books := make([]domain.KnowledgeEntry, 0)
	for _, entry := range m.entries {
		if entry.EntryType == domain.EntryTypeBook && entry.DeletedAt == nil {
			books = append(books, *entry)
		}
	}
	return books, nil
}

func (m *mockEntryRepo) ListAll(ctx context.Context) ([]domain.KnowledgeEntry, error) {
	all := make([]domain.KnowledgeEntry, 0)
	for _, entry := range m.entries {
		if entry.DeletedAt == nil {
			all = append(all, *entry)
		}
	}
	return all, nil
}

func (m *mockEntryRepo) ListFiltered(ctx context.Context, filter domain.EntryFilter) ([]domain.KnowledgeEntry, error) {
	var res []domain.KnowledgeEntry
	for _, entry := range m.entries {
		if entry.DeletedAt != nil {
			continue
		}
		if filter.CategoryID != nil && entry.CategoryID != *filter.CategoryID {
			continue
		}
		if filter.TypeID != nil && (entry.TypeID == nil || *entry.TypeID != *filter.TypeID) {
			continue
		}
		if filter.Status != nil && entry.Status != *filter.Status {
			continue
		}
		if filter.EntryType != nil && entry.EntryType != *filter.EntryType {
			continue
		}
		res = append(res, *entry)
	}
	return res, nil
}

func (m *mockEntryRepo) GetEntryTags(ctx context.Context, entryID string) ([]int64, []string, error) {
	entry, ok := m.entries[entryID]
	if !ok {
		return nil, nil, domain.ErrNotFound
	}
	return entry.TagIDs, entry.TagNames, nil
}

func (m *mockEntryRepo) SetEntryTags(ctx context.Context, entryID string, tagIDs []int64) error {
	entry, ok := m.entries[entryID]
	if !ok {
		return domain.ErrNotFound
	}
	entry.TagIDs = tagIDs
	return nil
}

type mockHierarchyRepo struct {
	entryRepo *mockEntryRepo
	children  map[string][]domain.KnowledgeHierarchy
}

func newMockHierarchyRepo(entryRepo *mockEntryRepo) *mockHierarchyRepo {
	return &mockHierarchyRepo{
		entryRepo: entryRepo,
		children:  make(map[string][]domain.KnowledgeHierarchy),
	}
}

func (m *mockHierarchyRepo) AddChild(ctx context.Context, parentID, childID string, displayOrder int) error {
	m.children[parentID] = append(m.children[parentID], domain.KnowledgeHierarchy{
		ParentEntryID: parentID,
		ChildEntryID:  childID,
		DisplayOrder:  displayOrder,
	})
	return nil
}

func (m *mockHierarchyRepo) RemoveChild(ctx context.Context, parentID, childID string) error {
	list := m.children[parentID]
	newList := make([]domain.KnowledgeHierarchy, 0, len(list))
	for _, h := range list {
		if h.ChildEntryID != childID {
			newList = append(newList, h)
		}
	}
	m.children[parentID] = newList
	return nil
}

func (m *mockHierarchyRepo) GetChildren(ctx context.Context, parentID string) ([]domain.KnowledgeHierarchy, error) {
	return m.children[parentID], nil
}

func (m *mockHierarchyRepo) GetChildrenEntries(ctx context.Context, parentID string) ([]domain.KnowledgeEntry, error) {
	list := m.children[parentID]
	res := make([]domain.KnowledgeEntry, 0, len(list))
	for _, h := range list {
		if entry, ok := m.entryRepo.entries[h.ChildEntryID]; ok && entry.DeletedAt == nil {
			res = append(res, *entry)
		}
	}
	return res, nil
}

func (m *mockHierarchyRepo) UpdateOrder(ctx context.Context, parentID, childID string, displayOrder int) error {
	for i := range m.children[parentID] {
		if m.children[parentID][i].ChildEntryID == childID {
			m.children[parentID][i].DisplayOrder = displayOrder
			return nil
		}
	}
	return nil
}

func (m *mockHierarchyRepo) ReorderChildren(ctx context.Context, parentID string, childIDs []string) error {
	newChildren := make([]domain.KnowledgeHierarchy, 0, len(childIDs))
	for i, id := range childIDs {
		newChildren = append(newChildren, domain.KnowledgeHierarchy{
			ParentEntryID: parentID,
			ChildEntryID:  id,
			DisplayOrder:  i + 1,
		})
	}
	m.children[parentID] = newChildren
	return nil
}

func (m *mockHierarchyRepo) GetParent(ctx context.Context, childID string) (*domain.KnowledgeHierarchy, error) {
	for parentID, list := range m.children {
		for _, h := range list {
			if h.ChildEntryID == childID {
				return &domain.KnowledgeHierarchy{
					ParentEntryID: parentID,
					ChildEntryID:  childID,
					DisplayOrder:  h.DisplayOrder,
				}, nil
			}
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockHierarchyRepo) GetBookIDForEntry(ctx context.Context, entryID string) (string, error) {
	currentID := entryID
	for i := 0; i < 20; i++ {
		entry, ok := m.entryRepo.entries[currentID]
		if !ok || entry.DeletedAt != nil {
			return "", domain.ErrNotFound
		}
		if entry.EntryType == domain.EntryTypeBook {
			return currentID, nil
		}
		parent, err := m.GetParent(ctx, currentID)
		if err != nil {
			return "", err
		}
		currentID = parent.ParentEntryID
	}
	return "", domain.ErrNotFound
}

func TestKnowledgeService(t *testing.T) {
	ctx := context.Background()
	entryRepo := newMockEntryRepo()
	hierRepo := newMockHierarchyRepo(entryRepo)
	svc := application.NewKnowledgeService(entryRepo, hierRepo)

	// 1. Create Book
	book, err := svc.CreateBook(ctx, "Manuel de Jazz", "Apprendre le jazz", 42)
	if err != nil {
		t.Fatalf("create book: %v", err)
	}
	if book.ID == "" || book.EntryType != domain.EntryTypeBook {
		t.Fatalf("unexpected book: %+v", book)
	}

	// 2. Create Chapters
	chap1, err := svc.CreateChapter(ctx, book.ID, "Harmonie")
	if err != nil {
		t.Fatalf("create chap1: %v", err)
	}
	chap2, err := svc.CreateChapter(ctx, book.ID, "Improvisation")
	if err != nil {
		t.Fatalf("create chap2: %v", err)
	}
	_ = chap2

	// 3. Create Pages
	p1, err := svc.CreatePage(ctx, chap1.ID, "Accords 7ème", "Contenu accords 7ème")
	if err != nil {
		t.Fatalf("create p1: %v", err)
	}
	p2, err := svc.CreatePage(ctx, chap1.ID, "Accords Majeur 7", "Contenu Maj7")
	if err != nil {
		t.Fatalf("create p2: %v", err)
	}

	// 4. Test Table of Contents
	toc, err := svc.GetTableOfContents(ctx, book.ID)
	if err != nil {
		t.Fatalf("get TOC: %v", err)
	}
	if toc.Book.Title != "Manuel de Jazz" {
		t.Fatalf("unexpected TOC book: %+v", toc.Book)
	}
	if len(toc.Nodes) != 2 {
		t.Fatalf("expected 2 chapter nodes, got %d", len(toc.Nodes))
	}
	if len(toc.Nodes[0].Children) != 2 {
		t.Fatalf("expected 2 pages in chap1, got %d", len(toc.Nodes[0].Children))
	}

	// 5. Test Sequential Navigation
	navP1, err := svc.GetPageNavigation(ctx, book.ID, p1.ID)
	if err != nil {
		t.Fatalf("get page nav p1: %v", err)
	}
	if navP1.CurrentPage.Title != "Accords 7ème" {
		t.Fatalf("unexpected current: %+v", navP1.CurrentPage)
	}
	if navP1.NextPage == nil || navP1.NextPage.ID != p2.ID {
		t.Fatalf("expected next page to be p2, got: %+v", navP1.NextPage)
	}

	navP2, err := svc.GetPageNavigation(ctx, book.ID, p2.ID)
	if err != nil {
		t.Fatalf("get page nav p2: %v", err)
	}
	if navP2.PrevPage == nil || navP2.PrevPage.ID != p1.ID {
		t.Fatalf("expected prev page to be p1, got: %+v", navP2.PrevPage)
	}

	// 6. Test Reorder & MoveItem
	err = svc.ReorderChildren(ctx, chap1.ID, []string{p2.ID, p1.ID})
	if err != nil {
		t.Fatalf("reorder: %v", err)
	}
	newTOC, _ := svc.GetTableOfContents(ctx, book.ID)
	if newTOC.Nodes[0].Children[0].Entry.ID != p2.ID {
		t.Fatalf("expected p2 first after reordering, got: %s", newTOC.Nodes[0].Children[0].Entry.ID)
	}

	// Move p1 up (back to first position)
	if err := svc.MoveItem(ctx, chap1.ID, p1.ID, "up"); err != nil {
		t.Fatalf("move item up: %v", err)
	}
	newTOC, _ = svc.GetTableOfContents(ctx, book.ID)
	if newTOC.Nodes[0].Children[0].Entry.ID != p1.ID {
		t.Fatalf("expected p1 first after move up, got: %s", newTOC.Nodes[0].Children[0].Entry.ID)
	}

	// Move chap1 down (after chap2)
	if err := svc.MoveItem(ctx, book.ID, chap1.ID, "down"); err != nil {
		t.Fatalf("move chapter down: %v", err)
	}
	newTOC, _ = svc.GetTableOfContents(ctx, book.ID)
	if newTOC.Nodes[0].Entry.ID != chap2.ID || newTOC.Nodes[1].Entry.ID != chap1.ID {
		t.Fatalf("expected chap2 first after move down, got: %s then %s", newTOC.Nodes[0].Entry.ID, newTOC.Nodes[1].Entry.ID)
	}
}

func TestKnowledgeService_ClassificationAndFiltering(t *testing.T) {
	ctx := context.Background()
	entryRepo := newMockEntryRepo()
	hierarchyRepo := newMockHierarchyRepo(entryRepo)
	svc := application.NewKnowledgeService(entryRepo, hierarchyRepo)

	typeID := int64(10)
	book, err := svc.CreateBookWithOptions(ctx, "Manuel Rust", "Rust avancé", 1, &typeID, domain.StatusCompleted, []int64{101, 102})
	if err != nil {
		t.Fatalf("create book with options: %v", err)
	}
	if book.Status != domain.StatusCompleted || book.TypeID == nil || *book.TypeID != 10 {
		t.Fatalf("unexpected book fields: status=%s typeID=%v", book.Status, book.TypeID)
	}

	page, err := svc.CreatePageWithOptions(ctx, book.ID, "Ownership", "Concepts d'ownership", &typeID, domain.StatusReview, []int64{101})
	if err != nil {
		t.Fatalf("create page with options: %v", err)
	}
	if page.Status != domain.StatusReview {
		t.Fatalf("expected status REVIEW, got %s", page.Status)
	}

	// Test Filtering
	status := domain.StatusCompleted
	filtered, err := svc.ListFiltered(ctx, domain.EntryFilter{Status: &status})
	if err != nil {
		t.Fatalf("list filtered: %v", err)
	}
	if len(filtered) != 1 || filtered[0].ID != book.ID {
		t.Fatalf("expected 1 completed entry (book), got %d", len(filtered))
	}
}
