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
	domainRepo    domain.KnowledgeDomainRepository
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

func (s *KnowledgeService) WithDomainRepository(repo domain.KnowledgeDomainRepository) *KnowledgeService {
	s.domainRepo = repo
	return s
}

func (s *KnowledgeService) ListDomains(ctx context.Context) ([]domain.KnowledgeDomain, error) {
	if s.domainRepo == nil {
		return nil, nil
	}
	return s.domainRepo.List(ctx)
}

func (s *KnowledgeService) GetDomain(ctx context.Context, id string) (*domain.KnowledgeDomain, error) {
	if s.domainRepo == nil {
		return nil, domain.ErrDomainNotFound
	}
	return s.domainRepo.GetByID(ctx, strings.TrimSpace(id))
}

func (s *KnowledgeService) domainDepth(ctx context.Context, id string) (int, error) {
	depth := 0
	currID := strings.TrimSpace(id)
	visited := make(map[string]bool)
	for currID != "" {
		if visited[currID] {
			return depth, nil
		}
		visited[currID] = true
		d, err := s.domainRepo.GetByID(ctx, currID)
		if err != nil {
			return 0, err
		}
		if d.ParentID == nil || strings.TrimSpace(*d.ParentID) == "" {
			break
		}
		depth++
		currID = strings.TrimSpace(*d.ParentID)
	}
	return depth, nil
}

func (s *KnowledgeService) nextDomainDisplayOrder(ctx context.Context, parentID *string) int {
	domains, err := s.domainRepo.List(ctx)
	if err != nil {
		return 1
	}
	targetParent := ""
	if parentID != nil {
		targetParent = strings.TrimSpace(*parentID)
	}
	maxOrder := 0
	siblingCount := 0
	for _, d := range domains {
		if d.ParentIDValue() == targetParent {
			siblingCount++
			if d.DisplayOrder > maxOrder {
				maxOrder = d.DisplayOrder
			}
		}
	}
	if siblingCount > maxOrder {
		maxOrder = siblingCount
	}
	return maxOrder + 1
}

type DomainReorderGroup struct {
	ParentID   *string
	OrderedIDs []string
}

func (s *KnowledgeService) ReorderDomains(ctx context.Context, groups []DomainReorderGroup) error {
	if s.domainRepo == nil {
		return fmt.Errorf("knowledge domain repository not configured")
	}
	for _, g := range groups {
		var cleanParent *string
		if g.ParentID != nil && strings.TrimSpace(*g.ParentID) != "" {
			pid := strings.TrimSpace(*g.ParentID)
			parentDepth, err := s.domainDepth(ctx, pid)
			if err != nil {
				return fmt.Errorf("knowledge service reorder parent lookup: %w", err)
			}
			if parentDepth >= 2 {
				return fmt.Errorf("profondeur maximale atteinte (3 niveaux de domaines maximum)")
			}
			cleanParent = &pid
		}
		cleanIDs := make([]string, 0, len(g.OrderedIDs))
		for _, id := range g.OrderedIDs {
			trimmed := strings.TrimSpace(id)
			if trimmed == "" {
				continue
			}
			if cleanParent != nil && trimmed == *cleanParent {
				return domain.ErrInvalidDomainParent
			}
			cleanIDs = append(cleanIDs, trimmed)
		}
		if err := s.domainRepo.Reorder(ctx, cleanParent, cleanIDs); err != nil {
			return fmt.Errorf("knowledge service reorder domains: %w", err)
		}
	}
	return nil
}

func (s *KnowledgeService) CreateDomain(ctx context.Context, title, description, color, icon, iconTone string, parentID *string) (*domain.KnowledgeDomain, error) {
	if s.domainRepo == nil {
		return nil, fmt.Errorf("knowledge domain repository not configured")
	}
	var cleanParentID *string
	if parentID != nil && strings.TrimSpace(*parentID) != "" {
		pid := strings.TrimSpace(*parentID)
		parentDepth, err := s.domainDepth(ctx, pid)
		if err != nil {
			return nil, fmt.Errorf("knowledge service create domain parent lookup: %w", err)
		}
		// 3 niveaux max : 0 (Principal) -> 1 (Domaine) -> 2 (Sous-domaine)
		if parentDepth >= 2 {
			return nil, fmt.Errorf("profondeur maximale atteinte (3 niveaux de domaines maximum)")
		}
		cleanParentID = &pid
	}
	d := &domain.KnowledgeDomain{
		ID:           uuid.NewString(),
		ParentID:     cleanParentID,
		Title:        strings.TrimSpace(title),
		Slug:         GenerateSlug(title),
		Description:  strings.TrimSpace(description),
		Color:        strings.TrimSpace(color),
		Icon:         strings.TrimSpace(icon),
		IconTone:     strings.TrimSpace(iconTone),
		DisplayOrder: s.nextDomainDisplayOrder(ctx, cleanParentID),
	}
	if err := s.domainRepo.Create(ctx, d); err != nil {
		return nil, fmt.Errorf("knowledge service create domain: %w", err)
	}
	return d, nil
}

func (s *KnowledgeService) UpdateDomainInfo(ctx context.Context, id, title, description, color, icon, iconTone string, parentID *string) (*domain.KnowledgeDomain, error) {
	if s.domainRepo == nil {
		return nil, domain.ErrDomainNotFound
	}
	existing, err := s.domainRepo.GetByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, fmt.Errorf("knowledge service update domain lookup: %w", err)
	}
	var cleanParentID *string
	if parentID != nil && strings.TrimSpace(*parentID) != "" {
		pid := strings.TrimSpace(*parentID)
		if pid == existing.ID {
			return nil, domain.ErrInvalidDomainParent
		}
		parentDepth, err := s.domainDepth(ctx, pid)
		if err != nil {
			return nil, fmt.Errorf("knowledge service update domain parent lookup: %w", err)
		}
		if parentDepth >= 2 {
			return nil, fmt.Errorf("profondeur maximale atteinte (3 niveaux de domaines maximum)")
		}
		cleanParentID = &pid
	}
	prevParent := existing.ParentIDValue()
	nextParent := ""
	if cleanParentID != nil {
		nextParent = *cleanParentID
	}
	if prevParent != nextParent {
		existing.DisplayOrder = s.nextDomainDisplayOrder(ctx, cleanParentID)
	}
	existing.ParentID = cleanParentID
	existing.Title = strings.TrimSpace(title)
	existing.Slug = GenerateSlug(existing.Title)
	existing.Description = strings.TrimSpace(description)
	existing.Color = strings.TrimSpace(color)
	existing.Icon = strings.TrimSpace(icon)
	existing.IconTone = strings.TrimSpace(iconTone)
	if err := s.domainRepo.Update(ctx, existing); err != nil {
		return nil, fmt.Errorf("knowledge service update domain: %w", err)
	}
	return existing, nil
}

func (s *KnowledgeService) DeleteDomain(ctx context.Context, id string) error {
	if s.domainRepo == nil {
		return domain.ErrDomainNotFound
	}
	if err := s.domainRepo.Delete(ctx, strings.TrimSpace(id)); err != nil {
		return fmt.Errorf("knowledge service delete domain: %w", err)
	}
	return nil
}

type BookReorderGroup struct {
	DomainID   string
	OrderedIDs []string
}

func (s *KnowledgeService) ReorderBooks(ctx context.Context, groups []BookReorderGroup) error {
	for _, g := range groups {
		domID := strings.TrimSpace(g.DomainID)
		if domID == "" {
			return fmt.Errorf("le domaine est obligatoire pour classer une note")
		}
		if s.domainRepo != nil {
			if _, err := s.domainRepo.GetByID(ctx, domID); err != nil {
				return fmt.Errorf("knowledge service reorder books domain lookup: %w", err)
			}
		}
		cleanIDs := make([]string, 0, len(g.OrderedIDs))
		for _, id := range g.OrderedIDs {
			if trimmed := strings.TrimSpace(id); trimmed != "" {
				cleanIDs = append(cleanIDs, trimmed)
			}
		}
		if err := s.entryRepo.ReorderBooks(ctx, domID, cleanIDs); err != nil {
			return fmt.Errorf("knowledge service reorder books: %w", err)
		}
	}
	return nil
}

func (s *KnowledgeService) nextBookDisplayOrder(ctx context.Context, domainID string) int {
	books, err := s.entryRepo.ListAllBooks(ctx)
	if err != nil {
		return 1
	}
	maxOrder := 0
	count := 0
	for _, b := range books {
		if b.DomainID != nil && strings.TrimSpace(*b.DomainID) == domainID {
			count++
			if b.DisplayOrder > maxOrder {
				maxOrder = b.DisplayOrder
			}
		}
	}
	if count > maxOrder {
		maxOrder = count
	}
	return maxOrder + 1
}

func (s *KnowledgeService) CreateBookInDomain(ctx context.Context, title, summary string, domainID *string) (*domain.KnowledgeEntry, error) {
	if domainID == nil || strings.TrimSpace(*domainID) == "" {
		return nil, fmt.Errorf("un domaine est obligatoire pour créer un notebook")
	}
	v := strings.TrimSpace(*domainID)
	cleanDomainID := &v
	if s.domainRepo != nil {
		if _, err := s.domainRepo.GetByID(ctx, v); err != nil {
			return nil, fmt.Errorf("knowledge service create book domain lookup: %w", err)
		}
	}
	entry := &domain.KnowledgeEntry{
		ID:           uuid.NewString(),
		DomainID:     cleanDomainID,
		Status:       domain.StatusDraft,
		Title:        strings.TrimSpace(title),
		Slug:         GenerateSlug(title),
		Summary:      strings.TrimSpace(summary),
		EntryType:    domain.EntryTypeBook,
		IsPublished:  true,
		DisplayOrder: s.nextBookDisplayOrder(ctx, v),
	}
	if err := s.entryRepo.Create(ctx, entry); err != nil {
		return nil, fmt.Errorf("knowledge service create book in domain: %w", err)
	}
	return entry, nil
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

func (s *KnowledgeService) CreateSubChapter(ctx context.Context, parentChapterID, title string) (*domain.KnowledgeEntry, error) {
	return s.CreateChapter(ctx, parentChapterID, title)
}

func (s *KnowledgeService) UpdateDomain(ctx context.Context, id, newTitle string) (*domain.KnowledgeEntry, error) {
	return s.UpdateBookMeta(ctx, id, newTitle, nil, false)
}

func (s *KnowledgeService) UpdateBookMeta(ctx context.Context, id, newTitle string, domainID *string, updateDomain bool) (*domain.KnowledgeEntry, error) {
	newTitle = strings.TrimSpace(newTitle)
	if newTitle == "" {
		return nil, fmt.Errorf("knowledge service update book meta: %w", domain.ErrInvalidEntry)
	}

	entry, err := s.entryRepo.GetByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, fmt.Errorf("knowledge service update book meta lookup: %w", err)
	}

	entry.Title = newTitle
	entry.Slug = GenerateSlug(newTitle)
	if updateDomain {
		if domainID != nil && strings.TrimSpace(*domainID) != "" {
			v := strings.TrimSpace(*domainID)
			entry.DomainID = &v
		} else {
			entry.DomainID = nil
		}
	}
	if err := s.entryRepo.Update(ctx, entry); err != nil {
		return nil, fmt.Errorf("knowledge service update book meta: %w", err)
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

	visited := map[string]bool{bookID: true}
	nodes, err := s.buildTOCNodes(ctx, bookID, bookID, "", true, 0, 32, visited)
	if err != nil {
		return domain.TableOfContents{}, fmt.Errorf("knowledge service build TOC nodes: %w", err)
	}

	flat := flattenTOC(nodes)

	return domain.TableOfContents{
		Book:     *book,
		Nodes:    nodes,
		Chapters: nodes,
		FlatList: flat,
	}, nil
}

func (s *KnowledgeService) buildTOCNodes(
	ctx context.Context,
	bookID, parentID, numberPrefix string,
	isRoot bool,
	depth, maxDepth int,
	visited map[string]bool,
) ([]domain.TOCNode, error) {
	if depth >= maxDepth {
		return nil, nil
	}

	entries, err := s.hierarchyRepo.GetChildrenEntries(ctx, parentID)
	if err != nil {
		return nil, err
	}

	// Count chapter siblings for numbering and IsFirst/IsLast flags
	totalChapters := 0
	for _, entry := range entries {
		if entry.EntryType == domain.EntryTypeChapter {
			totalChapters++
		}
	}

	nodes := make([]domain.TOCNode, 0, len(entries))
	chapCounter := 0

	for _, entry := range entries {
		if visited[entry.ID] {
			continue
		}
		visited[entry.ID] = true

		var nodeNumber string
		var isFirstChap, isLastChap bool
		if entry.EntryType == domain.EntryTypeChapter {
			chapCounter++
			if numberPrefix == "" {
				nodeNumber = fmt.Sprintf("%d", chapCounter)
			} else {
				nodeNumber = fmt.Sprintf("%s.%d", numberPrefix, chapCounter)
			}
			isFirstChap = chapCounter == 1
			isLastChap = chapCounter == totalChapters
		}

		childNodes, err := s.buildTOCNodes(ctx, bookID, entry.ID, nodeNumber, false, depth+1, maxDepth, visited)
		if err != nil {
			return nil, err
		}

		var subChapters []domain.TOCNode
		var pages []domain.KnowledgeEntry
		for _, cn := range childNodes {
			if cn.Entry.EntryType == domain.EntryTypeChapter {
				subChapters = append(subChapters, cn)
			} else if cn.Entry.EntryType == domain.EntryTypePage {
				pages = append(pages, cn.Entry)
			}
		}

		var nodeParentID *string
		if !isRoot {
			p := parentID
			nodeParentID = &p
		}

		nodes = append(nodes, domain.TOCNode{
			Entry:        entry,
			BookID:       bookID,
			ParentID:     nodeParentID,
			EffectivePID: parentID,
			Number:       nodeNumber,
			Depth:        depth,
			IsFirst:      isFirstChap,
			IsLast:       isLastChap,
			Children:     childNodes,
			SubChapters:  subChapters,
			Pages:        pages,
		})
	}
	return nodes, nil
}

func setActivePageInNodes(nodes []domain.TOCNode, activeID string) {
	for i := range nodes {
		nodes[i].CurrentPageID = activeID
		if len(nodes[i].Children) > 0 {
			setActivePageInNodes(nodes[i].Children, activeID)
		}
		if len(nodes[i].SubChapters) > 0 {
			setActivePageInNodes(nodes[i].SubChapters, activeID)
		}
	}
}

func (s *KnowledgeService) GetPageNavigation(ctx context.Context, bookID, pageID string) (*domain.PageNavigation, error) {
	toc, err := s.GetTableOfContents(ctx, bookID)
	if err != nil {
		return nil, err
	}

	flattened := flattenTOC(toc.Nodes)

	// Default to the notebook's cover page (bookID) when no specific page is requested
	if pageID == "" {
		pageID = bookID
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

	setActivePageInNodes(toc.Nodes, current.ID)
	toc.Chapters = toc.Nodes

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
	var targetType domain.EntryType
	for i, child := range children {
		orderedIDs[i] = child.ChildEntryID
		if child.ChildEntryID == itemID {
			targetIdx = i
			targetType = child.ChildType
		}
	}
	if targetIdx == -1 {
		return fmt.Errorf("knowledge service move item: item %s not found under parent %s", itemID, parentID)
	}

	swapIdx := -1
	switch direction {
	case "up", "-1", "prev":
		for i := targetIdx - 1; i >= 0; i-- {
			if targetType == "" || children[i].ChildType == "" || children[i].ChildType == targetType {
				swapIdx = i
				break
			}
		}
	case "down", "1", "+1", "next":
		for i := targetIdx + 1; i < len(children); i++ {
			if targetType == "" || children[i].ChildType == "" || children[i].ChildType == targetType {
				swapIdx = i
				break
			}
		}
	default:
		return fmt.Errorf("knowledge service move item: invalid direction %q", direction)
	}

	if swapIdx == -1 {
		return nil
	}
	orderedIDs[swapIdx], orderedIDs[targetIdx] = orderedIDs[targetIdx], orderedIDs[swapIdx]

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

func (s *KnowledgeService) MoveAndReorderNode(ctx context.Context, req domain.MoveNodeRequest) error {
	courseID := strings.TrimSpace(req.CourseID)
	movedID := strings.TrimSpace(req.MovedItemID)
	itemType := strings.ToUpper(strings.TrimSpace(req.ItemType))

	if courseID == "" || movedID == "" {
		return fmt.Errorf("knowledge service move node: course_id and moved_item_id are required")
	}
	if itemType != string(domain.EntryTypeChapter) && itemType != string(domain.EntryTypePage) {
		return fmt.Errorf("knowledge service move node: invalid item_type %q", req.ItemType)
	}

	targetParentID := ""
	if req.NewParentID != nil {
		targetParentID = strings.TrimSpace(*req.NewParentID)
	}
	if targetParentID == "" {
		if itemType == string(domain.EntryTypePage) {
			return fmt.Errorf("knowledge service move node: page requires a target chapter parent_id")
		}
		targetParentID = courseID
	}

	// Strict cycle prevention for chapters moved under another chapter
	if itemType == string(domain.EntryTypeChapter) && targetParentID != courseID {
		if targetParentID == movedID {
			return fmt.Errorf("knowledge service move node: cannot move a chapter into itself")
		}
		curr := targetParentID
		visited := map[string]bool{curr: true}
		for i := 0; i < 64; i++ {
			if curr == movedID {
				return fmt.Errorf("knowledge service move node: cannot move a chapter into one of its descendants")
			}
			if curr == courseID {
				break
			}
			parent, err := s.hierarchyRepo.GetParent(ctx, curr)
			if err != nil || parent == nil {
				break
			}
			next := strings.TrimSpace(parent.ParentEntryID)
			if next == "" || visited[next] {
				break
			}
			if next == movedID {
				return fmt.Errorf("knowledge service move node: cannot move a chapter into one of its descendants")
			}
			visited[next] = true
			curr = next
		}
	}

	cleaned := make([]string, 0, len(req.OrderedSiblingIDs)+1)
	seen := make(map[string]bool, len(req.OrderedSiblingIDs)+1)
	for _, id := range req.OrderedSiblingIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		cleaned = append(cleaned, id)
	}
	if !seen[movedID] {
		cleaned = append(cleaned, movedID)
	}

	if err := s.hierarchyRepo.MoveAndReorderNode(ctx, targetParentID, movedID, cleaned); err != nil {
		return fmt.Errorf("knowledge service move node: %w", err)
	}
	return nil
}
