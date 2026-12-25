package domain

import "context"

type EntryFilter struct {
	CategoryID *int64
	TypeID     *int64
	TagID      *int64
	Status     *EntryStatus
	EntryType  *EntryType
}

type KnowledgeEntryRepository interface {
	Create(ctx context.Context, entry *KnowledgeEntry) error
	GetByID(ctx context.Context, id string) (*KnowledgeEntry, error)
	GetBySlug(ctx context.Context, slug string) (*KnowledgeEntry, error)
	Update(ctx context.Context, entry *KnowledgeEntry) error
	Delete(ctx context.Context, id string) error
	ListBooksByCategory(ctx context.Context, categoryID int64) ([]KnowledgeEntry, error)
	ListAllBooks(ctx context.Context) ([]KnowledgeEntry, error)
	ListAll(ctx context.Context) ([]KnowledgeEntry, error)
	ListFiltered(ctx context.Context, filter EntryFilter) ([]KnowledgeEntry, error)
	GetEntryTags(ctx context.Context, entryID string) ([]int64, []string, error)
	SetEntryTags(ctx context.Context, entryID string, tagIDs []int64) error
	ReorderBooks(ctx context.Context, domainID string, orderedIDs []string) error
}

type KnowledgeHierarchyRepository interface {
	AddChild(ctx context.Context, parentID, childID string, displayOrder int) error
	RemoveChild(ctx context.Context, parentID, childID string) error
	GetChildren(ctx context.Context, parentID string) ([]KnowledgeHierarchy, error)
	GetChildrenEntries(ctx context.Context, parentID string) ([]KnowledgeEntry, error)
	UpdateOrder(ctx context.Context, parentID, childID string, displayOrder int) error
	ReorderChildren(ctx context.Context, parentID string, orderedIDs []string) error
	MoveAndReorderNode(ctx context.Context, targetParentID, movedItemID string, orderedSiblingIDs []string) error
	GetParent(ctx context.Context, childID string) (*KnowledgeHierarchy, error)
	GetBookIDForEntry(ctx context.Context, entryID string) (string, error)
}
