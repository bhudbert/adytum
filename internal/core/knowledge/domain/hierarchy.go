package domain

import "time"

type KnowledgeHierarchy struct {
	ID            int64     `json:"id"`
	ParentEntryID string    `json:"parent_entry_id"`
	ParentID      *string   `json:"parent_id,omitempty"`
	ChildEntryID  string    `json:"child_entry_id"`
	DisplayOrder  int       `json:"display_order"`
	CreatedAt     time.Time `json:"created_at"`

	ChildTitle string    `json:"child_title,omitempty"`
	ChildType  EntryType `json:"child_type,omitempty"`
}

type ChapterNode = TOCNode

type TOCNode struct {
	Entry         KnowledgeEntry   `json:"entry"`
	BookID        string           `json:"book_id,omitempty"`
	ParentID      *string          `json:"parent_id,omitempty"`
	EffectivePID  string           `json:"effective_parent_id,omitempty"`
	Number        string           `json:"number,omitempty"`
	Depth         int              `json:"depth,omitempty"`
	IsFirst       bool             `json:"is_first,omitempty"`
	IsLast        bool             `json:"is_last,omitempty"`
	CurrentPageID string           `json:"-"`
	Children      []TOCNode        `json:"children"`
	SubChapters   []TOCNode        `json:"sub_chapters,omitempty"`
	Pages         []KnowledgeEntry `json:"pages,omitempty"`
}

type TableOfContents struct {
	Book     KnowledgeEntry   `json:"book"`
	Nodes    []TOCNode        `json:"nodes"`
	Chapters []TOCNode        `json:"chapters,omitempty"`
	FlatList []KnowledgeEntry `json:"flat_list,omitempty"`
}

type PageNavigation struct {
	CurrentPage KnowledgeEntry  `json:"current_page"`
	BookID      string          `json:"book_id"`
	PrevPage    *KnowledgeEntry `json:"prev_page,omitempty"`
	NextPage    *KnowledgeEntry `json:"next_page,omitempty"`
	TOC         TableOfContents `json:"toc"`
}

type MoveNodeRequest struct {
	CourseID          string   `json:"course_id"`
	MovedItemID       string   `json:"moved_item_id"`
	ItemType          string   `json:"item_type"`               // "CHAPTER" or "PAGE"
	NewParentID       *string  `json:"new_parent_id,omitempty"` // nil if chapter moved to root of course
	OrderedSiblingIDs []string `json:"ordered_sibling_ids"`
}
