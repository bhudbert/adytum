package application

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"adytum/internal/core/knowledge/domain"
	"github.com/google/uuid"
)

var nonAlphaNumRegex = regexp.MustCompile(`[^a-z0-9]+`)

func GenerateSlug(title string) string {
	slug := strings.ToLower(strings.TrimSpace(title))
	slug = nonAlphaNumRegex.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	return slug
}

type KnowledgeService struct {
	entryRepo     domain.KnowledgeEntryRepository
	hierarchyRepo domain.KnowledgeHierarchyRepository
}

func NewKnowledgeService(
	entryRepo domain.KnowledgeEntryRepository,
	hierarchyRepo domain.KnowledgeHierarchyRepository,
) *KnowledgeService {
	return &KnowledgeService{
		entryRepo:     entryRepo,
		hierarchyRepo: hierarchyRepo,
	}
}

func (s *KnowledgeService) CreateBook(ctx context.Context, title, summary string, categoryID int64) (*domain.KnowledgeEntry, error) {
	return s.CreateBookWithOptions(ctx, title, summary, categoryID, nil, domain.StatusDraft, nil)
}

func (s *KnowledgeService) CreateBookWithOptions(ctx context.Context, title, summary string, categoryID int64, typeID *int64, status domain.EntryStatus, tagIDs []int64) (*domain.KnowledgeEntry, error) {
	if status == "" {
		status = domain.StatusDraft
	}
	entry := &domain.KnowledgeEntry{
		ID:              uuid.NewString(),
		CategoryID:      categoryID,
		TypeID:          typeID,
		Status:          status,
		TagIDs:          tagIDs,
		Title:           strings.TrimSpace(title),
		Slug:            GenerateSlug(title),
		Summary:         strings.TrimSpace(summary),
		EntryType:       domain.EntryTypeBook,
		IsPublished:     true,
	}
	if err := s.entryRepo.Create(ctx, entry); err != nil {
		return nil, fmt.Errorf("knowledge service create book: %w", err)
	}
	return entry, nil
}

func (s *KnowledgeService) nextChildDisplayOrder(ctx context.Context, parentID string) int {
	children, err := s.hierarchyRepo.GetChildren(ctx, parentID)
	if err != nil || len(children) == 0 {
		return 1
	}
	maxOrder := len(children)
	for _, child := range children {
		if child.DisplayOrder > maxOrder {
			maxOrder = child.DisplayOrder
		}
	}
	return maxOrder + 1
}

func (s *KnowledgeService) CreateChapter(ctx context.Context, parentID, title string) (*domain.KnowledgeEntry, error) {
	parent, err := s.entryRepo.GetByID(ctx, parentID)
	if err != nil {
		return nil, fmt.Errorf("knowledge service create chapter parent lookup: %w", err)
	}

	entry := &domain.KnowledgeEntry{
		ID:          uuid.NewString(),
		CategoryID:  parent.CategoryID,
		Status:      domain.StatusDraft,
		Title:       strings.TrimSpace(title),
		Slug:        GenerateSlug(title),
		EntryType:   domain.EntryTypeChapter,
		IsPublished: true,
	}
	if err := s.entryRepo.Create(ctx, entry); err != nil {
		return nil, fmt.Errorf("knowledge service create chapter: %w", err)
	}

	order := s.nextChildDisplayOrder(ctx, parentID)

	if err := s.hierarchyRepo.AddChild(ctx, parentID, entry.ID, order); err != nil {
		return nil, fmt.Errorf("knowledge service link chapter to parent: %w", err)
	}

	return entry, nil
}

func (s *KnowledgeService) CreatePage(ctx context.Context, parentID, title, markdownContent string) (*domain.KnowledgeEntry, error) {
	return s.CreatePageWithOptions(ctx, parentID, title, markdownContent, nil, domain.StatusDraft, nil)
}

func (s *KnowledgeService) CreatePageWithOptions(ctx context.Context, parentID, title, markdownContent string, typeID *int64, status domain.EntryStatus, tagIDs []int64) (*domain.KnowledgeEntry, error) {
	parent, err := s.entryRepo.GetByID(ctx, parentID)
	if err != nil {
		return nil, fmt.Errorf("knowledge service create page parent lookup: %w", err)
	}

	if status == "" {
		status = domain.StatusDraft
	}

	entry := &domain.KnowledgeEntry{
		ID:              uuid.NewString(),
		CategoryID:      parent.CategoryID,
		TypeID:          typeID,
		Status:          status,
		TagIDs:          tagIDs,
		Title:           strings.TrimSpace(title),
		Slug:            GenerateSlug(title),
		ContentMarkdown: markdownContent,
		EntryType:       domain.EntryTypePage,
		IsPublished:     true,
	}
	if err := s.entryRepo.Create(ctx, entry); err != nil {
		return nil, fmt.Errorf("knowledge service create page: %w", err)
	}

	order := s.nextChildDisplayOrder(ctx, parentID)

	if err := s.hierarchyRepo.AddChild(ctx, parentID, entry.ID, order); err != nil {
		return nil, fmt.Errorf("knowledge service link page to parent: %w", err)
	}

	return entry, nil
}

func (s *KnowledgeService) GetEntry(ctx context.Context, id string) (*domain.KnowledgeEntry, error) {
	entry, err := s.entryRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("knowledge service get entry: %w", err)
	}
	return entry, nil
}

func (s *KnowledgeService) UpdateEntry(ctx context.Context, entry *domain.KnowledgeEntry) error {
	if entry.Slug == "" && entry.Title != "" {
		entry.Slug = GenerateSlug(entry.Title)
	}
	if err := s.entryRepo.Update(ctx, entry); err != nil {
		return fmt.Errorf("knowledge service update entry: %w", err)
	}
	return nil
}

func (s *KnowledgeService) DeleteEntry(ctx context.Context, id string) error {
	if err := s.entryRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("knowledge service delete entry: %w", err)
	}
	return nil
}

func (s *KnowledgeService) ListBooksByCategory(ctx context.Context, categoryID int64) ([]domain.KnowledgeEntry, error) {
	books, err := s.entryRepo.ListBooksByCategory(ctx, categoryID)
	if err != nil {
		return nil, fmt.Errorf("knowledge service list books by category: %w", err)
	}
	return books, nil
}

func (s *KnowledgeService) ListAllBooks(ctx context.Context) ([]domain.KnowledgeEntry, error) {
	books, err := s.entryRepo.ListAllBooks(ctx)
	if err != nil {
		return nil, fmt.Errorf("knowledge service list all books: %w", err)
	}
	return books, nil
}

func (s *KnowledgeService) ListFiltered(ctx context.Context, filter domain.EntryFilter) ([]domain.KnowledgeEntry, error) {
	items, err := s.entryRepo.ListFiltered(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("knowledge service list filtered: %w", err)
	}
	return items, nil
}

func (s *KnowledgeService) GetEntryTags(ctx context.Context, entryID string) ([]int64, []string, error) {
	return s.entryRepo.GetEntryTags(ctx, entryID)
}

func (s *KnowledgeService) SetEntryTags(ctx context.Context, entryID string, tagIDs []int64) error {
	return s.entryRepo.SetEntryTags(ctx, entryID, tagIDs)
}

func (s *KnowledgeService) GetTableOfContents(ctx context.Context, bookID string) (domain.TableOfContents, error) {
	book, err := s.entryRepo.GetByID(ctx, bookID)
	if err != nil {
		return domain.TableOfContents{}, fmt.Errorf("knowledge service get TOC book: %w", err)
	}

	nodes, err := s.buildTOCNodes(ctx, bookID, 0, 10)
	if err != nil {
		return domain.TableOfContents{}, fmt.Errorf("knowledge service build TOC nodes: %w", err)
	}

	return domain.TableOfContents{
		Book:  *book,
		Nodes: nodes,
	}, nil
}

func (s *KnowledgeService) buildTOCNodes(ctx context.Context, parentID string, depth, maxDepth int) ([]domain.TOCNode, error) {
	if depth >= maxDepth {
		return nil, nil
	}

	entries, err := s.hierarchyRepo.GetChildrenEntries(ctx, parentID)
	if err != nil {
		return nil, err
	}

	nodes := make([]domain.TOCNode, 0, len(entries))
	for _, entry := range entries {
		childNodes, err := s.buildTOCNodes(ctx, entry.ID, depth+1, maxDepth)
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, domain.TOCNode{
			Entry:    entry,
			Children: childNodes,
		})
	}
	return nodes, nil
}

func (s *KnowledgeService) GetPageNavigation(ctx context.Context, bookID, pageID string) (*domain.PageNavigation, error) {
	toc, err := s.GetTableOfContents(ctx, bookID)
	if err != nil {
		return nil, err
	}

	flattened := flattenTOC(toc.Nodes)

	// If pageID is empty or equal to bookID, pick the first readable page if available
	if (pageID == "" || pageID == bookID) && len(flattened) > 0 {
		pageID = flattened[0].ID
	}

	var current *domain.KnowledgeEntry
	var prev *domain.KnowledgeEntry
	var next *domain.KnowledgeEntry

	if pageID == bookID {
		current = &toc.Book
		if len(flattened) > 0 {
			next = &flattened[0]
		}
	} else {
		for i := range flattened {
			if flattened[i].ID == pageID {
				current = &flattened[i]
				if i > 0 {
					prev = &flattened[i-1]
				} else {
					prev = &toc.Book
				}
				if i+1 < len(flattened) {
					next = &flattened[i+1]
				}
				break
			}
		}
	}

	if current == nil {
		// Fallback to book if page was not found in TOC
		current = &toc.Book
	}

	return &domain.PageNavigation{
		CurrentPage: *current,
		BookID:      bookID,
		PrevPage:    prev,
		NextPage:    next,
		TOC:         toc,
	}, nil
}

func flattenTOC(nodes []domain.TOCNode) []domain.KnowledgeEntry {
	res := make([]domain.KnowledgeEntry, 0)
	for _, node := range nodes {
		res = append(res, node.Entry)
		if len(node.Children) > 0 {
			res = append(res, flattenTOC(node.Children)...)
		}
	}
	return res
}

func (s *KnowledgeService) ReorderChildren(ctx context.Context, parentID string, orderedIDs []string) error {
	parentID = strings.TrimSpace(parentID)
	if parentID == "" {
		return fmt.Errorf("knowledge service reorder children: parent_id is required")
	}

	cleaned := make([]string, 0, len(orderedIDs))
	seen := make(map[string]bool, len(orderedIDs))
	for _, id := range orderedIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		cleaned = append(cleaned, id)
	}
	if len(cleaned) == 0 {
		return nil
	}

	if existing, err := s.hierarchyRepo.GetChildren(ctx, parentID); err == nil && len(existing) > 0 {
		for _, child := range existing {
			if !seen[child.ChildEntryID] {
				seen[child.ChildEntryID] = true
				cleaned = append(cleaned, child.ChildEntryID)
			}
		}
	}

	if err := s.hierarchyRepo.ReorderChildren(ctx, parentID, cleaned); err != nil {
		return fmt.Errorf("knowledge service reorder children: %w", err)
	}
	return nil
}

func (s *KnowledgeService) MoveItem(ctx context.Context, parentID, itemID, direction string) error {
	parentID = strings.TrimSpace(parentID)
	itemID = strings.TrimSpace(itemID)
	direction = strings.ToLower(strings.TrimSpace(direction))
	if parentID == "" || itemID == "" {
		return fmt.Errorf("knowledge service move item: parent_id and item_id are required")
	}

	children, err := s.hierarchyRepo.GetChildren(ctx, parentID)
	if err != nil {
		return fmt.Errorf("knowledge service move item get children: %w", err)
	}
	if len(children) <= 1 {
		return nil
	}

	orderedIDs := make([]string, len(children))
	targetIdx := -1
	for i, child := range children {
		orderedIDs[i] = child.ChildEntryID
		if child.ChildEntryID == itemID {
			targetIdx = i
		}
	}
	if targetIdx == -1 {
		return fmt.Errorf("knowledge service move item: item %s not found under parent %s", itemID, parentID)
	}

	switch direction {
	case "up", "-1", "prev":
		if targetIdx == 0 {
			return nil
		}
		orderedIDs[targetIdx-1], orderedIDs[targetIdx] = orderedIDs[targetIdx], orderedIDs[targetIdx-1]
	case "down", "1", "+1", "next":
		if targetIdx >= len(orderedIDs)-1 {
			return nil
		}
		orderedIDs[targetIdx+1], orderedIDs[targetIdx] = orderedIDs[targetIdx], orderedIDs[targetIdx+1]
	default:
		return fmt.Errorf("knowledge service move item: invalid direction %q", direction)
	}

	if err := s.hierarchyRepo.ReorderChildren(ctx, parentID, orderedIDs); err != nil {
		return fmt.Errorf("knowledge service move item reorder: %w", err)
	}
	return nil
}

func (s *KnowledgeService) GetBookIDForEntry(ctx context.Context, entryID string) (string, error) {
	bookID, err := s.hierarchyRepo.GetBookIDForEntry(ctx, entryID)
	if err != nil {
		return "", fmt.Errorf("knowledge service get book id: %w", err)
	}
	return bookID, nil
}
