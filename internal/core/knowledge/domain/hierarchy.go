package domain

import "time"

type KnowledgeHierarchy struct {
	ID            int64     `json:"id"`
	ParentEntryID string    `json:"parent_entry_id"`
	ChildEntryID  string    `json:"child_entry_id"`
	DisplayOrder  int       `json:"display_order"`
	CreatedAt     time.Time `json:"created_at"`

	ChildTitle string    `json:"child_title,omitempty"`
	ChildType  EntryType `json:"child_type,omitempty"`
}

type TOCNode struct {
	Entry    KnowledgeEntry `json:"entry"`
	Children []TOCNode      `json:"children"`
}

type TableOfContents struct {
	Book  KnowledgeEntry `json:"book"`
	Nodes []TOCNode      `json:"nodes"`
}

type PageNavigation struct {
	CurrentPage KnowledgeEntry  `json:"current_page"`
	BookID      string          `json:"book_id"`
	PrevPage    *KnowledgeEntry `json:"prev_page,omitempty"`
	NextPage    *KnowledgeEntry `json:"next_page,omitempty"`
	TOC         TableOfContents `json:"toc"`
}
