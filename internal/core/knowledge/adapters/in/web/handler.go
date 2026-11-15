package web

import (
	"context"
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	knowledgeapp "adytum/internal/core/knowledge/application"
	knowledgedomain "adytum/internal/core/knowledge/domain"
	classificationapp "adytum/internal/shared/classification/application"
	classificationdomain "adytum/internal/shared/classification/domain"
	"adytum/internal/view"
)

type CategoryFlatOption struct {
	ID   int64
	Name string
}

type CategoryTree struct {
	Category            classificationdomain.MetadataCategory
	Subcategories       []CategoryTree
	Books               []knowledgedomain.KnowledgeEntry
	HasSubcategoryBooks bool
	TotalBooksCount     int
}

func (c CategoryTree) HasBooks() bool {
	return len(c.Books) > 0
}

func (c CategoryTree) HasAnyBooks() bool {
	return len(c.Books) > 0 || c.HasSubcategoryBooks
}

func (c CategoryTree) FlattenOptions(prefix string) []CategoryFlatOption {
	var opts []CategoryFlatOption
	opts = append(opts, CategoryFlatOption{
		ID:   c.Category.ID,
		Name: prefix + c.Category.Name,
	})
	for _, sub := range c.Subcategories {
		opts = append(opts, sub.FlattenOptions(prefix+"  ↳ ")...)
	}
	return opts
}

type SidebarData struct {
	RootCategories []CategoryTree
	ActiveBookID   string
}

type ReaderPageData struct {
	Title        string
	Page         string
	Navigation   *knowledgedomain.PageNavigation
	ContentHTML  template.HTML
	Book         knowledgedomain.KnowledgeEntry
	CurrentPage  knowledgedomain.KnowledgeEntry
	TOC          knowledgedomain.TableOfContents
	PrevPage     *knowledgedomain.KnowledgeEntry
	NextPage     *knowledgedomain.KnowledgeEntry
	ErrorMessage string
}

type TOCPageData struct {
	Title         string
	Page          string
	Book          knowledgedomain.KnowledgeEntry
	TOC           knowledgedomain.TableOfContents
	CurrentPage   knowledgedomain.KnowledgeEntry
	PrevPage      *knowledgedomain.KnowledgeEntry
	NextPage      *knowledgedomain.KnowledgeEntry
	SwapOOBReader bool
	ErrorMessage  string
}

type Handler struct {
	knowledge  *knowledgeapp.KnowledgeService
	categories *classificationapp.MetadataCategoryService
	types      *classificationapp.MetadataTypeService
	tags       *classificationapp.MetadataTagService
	renderer   *view.Renderer
}

func NewHandler(
	knowledge *knowledgeapp.KnowledgeService,
	categories *classificationapp.MetadataCategoryService,
	types *classificationapp.MetadataTypeService,
	tags *classificationapp.MetadataTagService,
	renderer *view.Renderer,
) *Handler {
	return &Handler{
		knowledge:  knowledge,
		categories: categories,
		types:      types,
		tags:       tags,
		renderer:   renderer,
	}
}

// Sidebar renders the drawer navigation (Level 2 contextual menu)
func (h *Handler) Sidebar(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	activeBookID := r.URL.Query().Get("book_id")

	var allKnowledgeCats []classificationdomain.MetadataCategory
	if h.categories != nil {
		allKnowledgeCats, _ = h.categories.ListForEntity(ctx, "knowledge")
	}

	trees := h.buildKnowledgeCategoryTrees(ctx, allKnowledgeCats)

	data := SidebarData{
		RootCategories: trees,
		ActiveBookID:   activeBookID,
	}

	if err := h.renderer.Render(w, "knowledge-sidebar", data); err != nil {
		http.Error(w, "render sidebar error: "+err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) buildKnowledgeCategoryTrees(ctx context.Context, allCats []classificationdomain.MetadataCategory) []CategoryTree {
	catMap := make(map[int64]classificationdomain.MetadataCategory, len(allCats))
	childrenMap := make(map[int64][]classificationdomain.MetadataCategory)

	for _, cat := range allCats {
		catMap[cat.ID] = cat
		pID := cat.ParentIDInt64()
		childrenMap[pID] = append(childrenMap[pID], cat)
	}

	var buildTree func(cat classificationdomain.MetadataCategory) CategoryTree
	buildTree = func(cat classificationdomain.MetadataCategory) CategoryTree {
		books, _ := h.knowledge.ListBooksByCategory(ctx, cat.ID)
		var subtrees []CategoryTree
		hasSubBooks := false
		totalBooks := len(books)
		for _, child := range childrenMap[cat.ID] {
			sub := buildTree(child)
			if len(sub.Books) > 0 || sub.HasSubcategoryBooks {
				hasSubBooks = true
			}
			totalBooks += sub.TotalBooksCount
			subtrees = append(subtrees, sub)
		}
		return CategoryTree{
			Category:            cat,
			Subcategories:       subtrees,
			Books:               books,
			HasSubcategoryBooks: hasSubBooks,
			TotalBooksCount:     totalBooks,
		}
	}

	var rootTrees []CategoryTree
	for _, cat := range allCats {
		// A root category in this filtered set is one where ParentID is nil/0
		// or where its ParentID does not exist in the filtered knowledge categories
		pID := cat.ParentIDInt64()
		if pID == 0 || catMap[pID].ID == 0 {
			rootTrees = append(rootTrees, buildTree(cat))
		}
	}

	return rootTrees
}

// ReaderPage displays a book page with Markdown rendered and Next/Prev navigation
func (h *Handler) ReaderPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	bookID := r.PathValue("bookID")
	pageID := r.PathValue("pageID")

	if bookID == "" {
		http.Redirect(w, r, "/knowledge/sidebar", http.StatusSeeOther)
		return
	}

	nav, err := h.knowledge.GetPageNavigation(ctx, bookID, pageID)
	if err != nil {
		http.Error(w, "book not found: "+err.Error(), http.StatusNotFound)
		return
	}

	// Make sure tags are populated on CurrentPage
	if len(nav.CurrentPage.TagNames) == 0 && nav.CurrentPage.ID != "" {
		tagIDs, tagNames, _ := h.knowledge.GetEntryTags(ctx, nav.CurrentPage.ID)
		nav.CurrentPage.TagIDs = tagIDs
		nav.CurrentPage.TagNames = tagNames
	}

	htmlContent, err := knowledgeapp.RenderMarkdown(nav.CurrentPage.ContentMarkdown)
	if err != nil {
		htmlContent = "<p class=\"text-rose-500\">Erreur de rendu Markdown: " + template.HTMLEscapeString(err.Error()) + "</p>"
	}

	data := ReaderPageData{
		Title:       nav.CurrentPage.Title + " - " + nav.TOC.Book.Title,
		Page:        "knowledge-reader",
		Navigation:  nav,
		ContentHTML: template.HTML(htmlContent),
		Book:        nav.TOC.Book,
		CurrentPage: nav.CurrentPage,
		TOC:         nav.TOC,
		PrevPage:    nav.PrevPage,
		NextPage:    nav.NextPage,
	}

	if r.Header.Get("HX-Request") == "true" {
		if err := h.renderer.Render(w, "knowledge-reader-content", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// TOCPage displays the table of contents and management view
func (h *Handler) TOCPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	bookID := r.PathValue("bookID")
	if bookID == "" {
		bookID = r.PathValue("course_id")
	}
	if bookID == "" {
		bookID = r.PathValue("id")
	}

	nav, err := h.knowledge.GetPageNavigation(ctx, bookID, "")
	if err != nil {
		http.Error(w, "book not found: "+err.Error(), http.StatusNotFound)
		return
	}

	data := TOCPageData{
		Title:       "Sommaire - " + nav.TOC.Book.Title,
		Page:        "knowledge-toc-manage",
		Book:        nav.TOC.Book,
		TOC:         nav.TOC,
		CurrentPage: nav.CurrentPage,
		PrevPage:    nav.PrevPage,
		NextPage:    nav.NextPage,
	}

	if r.Header.Get("HX-Request") == "true" {
		if err := h.renderer.Render(w, "knowledge-toc-manage-content", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Reorder handles HTMX reordering of chapters (under a course/book) or pages (under a chapter)
func (h *Handler) Reorder(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	bookID := r.PathValue("bookID")
	if bookID == "" {
		bookID = r.PathValue("course_id")
	}
	if bookID == "" {
		bookID = r.PathValue("id")
	}

	var parentID string
	var orderedIDs []string
	var itemID string
	var direction string
	var currentPageID string

	if strings.Contains(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		var payload struct {
			ParentID      string   `json:"parent_id"`
			ItemIDs       []string `json:"item_ids"`
			ChildIDs      []string `json:"child_ids"`
			ItemID        string   `json:"item_id"`
			ChildID       string   `json:"child_id"`
			Direction     string   `json:"direction"`
			CurrentPageID string   `json:"current_page_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "invalid json payload", http.StatusBadRequest)
			return
		}
		parentID = strings.TrimSpace(payload.ParentID)
		orderedIDs = payload.ItemIDs
		if len(orderedIDs) == 0 {
			orderedIDs = payload.ChildIDs
		}
		itemID = strings.TrimSpace(payload.ItemID)
		if itemID == "" {
			itemID = strings.TrimSpace(payload.ChildID)
		}
		direction = strings.TrimSpace(payload.Direction)
		currentPageID = strings.TrimSpace(payload.CurrentPageID)
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		parentID = strings.TrimSpace(r.FormValue("parent_id"))
		direction = strings.TrimSpace(r.FormValue("direction"))
		itemID = strings.TrimSpace(r.FormValue("item_id"))
		if itemID == "" {
			itemID = strings.TrimSpace(r.FormValue("child_id"))
		}
		currentPageID = strings.TrimSpace(r.FormValue("current_page_id"))

		for _, key := range []string{"item_ids[]", "item_ids", "child_ids[]", "child_ids"} {
			if vals := r.Form[key]; len(vals) > 0 {
				orderedIDs = vals
				break
			}
		}
		if len(orderedIDs) == 0 && direction == "" {
			if vals := r.Form["item_id"]; len(vals) > 0 {
				orderedIDs = vals
			} else if vals := r.Form["child_id"]; len(vals) > 0 {
				orderedIDs = vals
			}
		}
	}

	// Expand any comma-separated values in orderedIDs
	if len(orderedIDs) == 1 && strings.Contains(orderedIDs[0], ",") {
		parts := strings.Split(orderedIDs[0], ",")
		expanded := make([]string, 0, len(parts))
		for _, p := range parts {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				expanded = append(expanded, trimmed)
			}
		}
		orderedIDs = expanded
	}

	if parentID == "" {
		parentID = bookID
	}

	if direction != "" && itemID != "" {
		if err := h.knowledge.MoveItem(ctx, parentID, itemID, direction); err != nil {
			http.Error(w, "move item error: "+err.Error(), http.StatusInternalServerError)
			return
		}
	} else if len(orderedIDs) > 0 {
		if err := h.knowledge.ReorderChildren(ctx, parentID, orderedIDs); err != nil {
			http.Error(w, "reorder error: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	if bookID == "" && parentID != "" {
		if resolved, err := h.knowledge.GetBookIDForEntry(ctx, parentID); err == nil && resolved != "" {
			bookID = resolved
		} else {
			bookID = parentID
		}
	}

	nav, err := h.knowledge.GetPageNavigation(ctx, bookID, currentPageID)
	if err != nil && parentID != "" && parentID != bookID {
		if resolved, rErr := h.knowledge.GetBookIDForEntry(ctx, parentID); rErr == nil && resolved != "" {
			bookID = resolved
			nav, err = h.knowledge.GetPageNavigation(ctx, bookID, currentPageID)
		}
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := TOCPageData{
		Book:          nav.TOC.Book,
		TOC:           nav.TOC,
		CurrentPage:   nav.CurrentPage,
		PrevPage:      nav.PrevPage,
		NextPage:      nav.NextPage,
		SwapOOBReader: true,
	}
	_ = h.renderer.Render(w, "knowledge-toc-tree", data)
}

// CreateBook creates a new book
func (h *Handler) CreateBook(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	summary := strings.TrimSpace(r.FormValue("summary"))
	catIDStr := r.FormValue("category_id")
	catID, _ := strconv.ParseInt(catIDStr, 10, 64)

	if title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	typeIDStr := r.FormValue("type_id")
	var typeID *int64
	if typeIDStr != "" && typeIDStr != "0" {
		if tid, err := strconv.ParseInt(typeIDStr, 10, 64); err == nil && tid > 0 {
			typeID = &tid
		}
	}

	statusStr := strings.TrimSpace(r.FormValue("status"))
	status := knowledgedomain.StatusDraft
	if statusStr != "" {
		status = knowledgedomain.EntryStatus(statusStr)
	}

	book, err := h.knowledge.CreateBookWithOptions(r.Context(), title, summary, catID, typeID, status, nil)
	if err != nil {
		http.Error(w, "create book error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/knowledge/books/"+book.ID+"/read", http.StatusSeeOther)
}

// CreateChapter creates a chapter under a book
func (h *Handler) CreateChapter(w http.ResponseWriter, r *http.Request) {
	bookID := r.PathValue("bookID")
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	parentID := r.FormValue("parent_id")
	if parentID == "" {
		parentID = bookID
	}

	_, err := h.knowledge.CreateChapter(r.Context(), parentID, title)
	if err != nil {
		http.Error(w, "create chapter error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		toc, _ := h.knowledge.GetTableOfContents(r.Context(), bookID)
		_ = h.renderer.Render(w, "knowledge-toc-tree", TOCPageData{Book: toc.Book, TOC: toc})
		return
	}

	http.Redirect(w, r, "/knowledge/books/"+bookID+"/toc", http.StatusSeeOther)
}

// CreatePage creates a page under a chapter
func (h *Handler) CreatePage(w http.ResponseWriter, r *http.Request) {
	parentID := r.PathValue("parentID")
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := r.FormValue("content_markdown")
	bookID := r.FormValue("book_id")

	if title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	typeIDStr := r.FormValue("type_id")
	var typeID *int64
	if typeIDStr != "" && typeIDStr != "0" {
		if tid, err := strconv.ParseInt(typeIDStr, 10, 64); err == nil && tid > 0 {
			typeID = &tid
		}
	}

	statusStr := strings.TrimSpace(r.FormValue("status"))
	status := knowledgedomain.StatusDraft
	if statusStr != "" {
		status = knowledgedomain.EntryStatus(statusStr)
	}

	tagIDStrs := r.Form["tag_ids[]"]
	if len(tagIDStrs) == 0 {
		tagIDStrs = r.Form["tag_ids"]
	}
	var tagIDs []int64
	for _, tidStr := range tagIDStrs {
		if tid, err := strconv.ParseInt(tidStr, 10, 64); err == nil && tid > 0 {
			tagIDs = append(tagIDs, tid)
		}
	}

	page, err := h.knowledge.CreatePageWithOptions(r.Context(), parentID, title, content, typeID, status, tagIDs)
	if err != nil {
		http.Error(w, "create page error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if bookID == "" {
		bookID, _ = h.knowledge.GetBookIDForEntry(r.Context(), parentID)
	}

	targetURL := "/knowledge/books/" + bookID + "/read/" + page.ID
	if r.Header.Get("HX-Request") == "true" {
		if r.Header.Get("HX-Target") == "toc-tree-container" && bookID != "" {
			if nav, err := h.knowledge.GetPageNavigation(r.Context(), bookID, ""); err == nil {
				_ = h.renderer.Render(w, "knowledge-toc-tree", TOCPageData{
					Book:          nav.TOC.Book,
					TOC:           nav.TOC,
					CurrentPage:   nav.CurrentPage,
					PrevPage:      nav.PrevPage,
					NextPage:      nav.NextPage,
					SwapOOBReader: true,
				})
				return
			}
		}
		w.Header().Set("HX-Redirect", targetURL)
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, targetURL, http.StatusSeeOther)
}

// EditPageForm displays the form to edit a page's markdown content and classification
func (h *Handler) EditPageForm(w http.ResponseWriter, r *http.Request) {
	pageID := r.PathValue("id")
	entry, err := h.knowledge.GetEntry(r.Context(), pageID)
	if err != nil {
		http.Error(w, "entry not found", http.StatusNotFound)
		return
	}

	bookID, _ := h.knowledge.GetBookIDForEntry(r.Context(), pageID)

	var allTypes []classificationdomain.MetadataType
	if h.types != nil {
		allTypes, _ = h.types.ListForEntity(r.Context(), "knowledge")
		if entry.TypeID != nil && *entry.TypeID > 0 {
			var found bool
			for _, t := range allTypes {
				if t.ID == *entry.TypeID {
					found = true
					break
				}
			}
			if !found {
				if existingType, err := h.types.FindByID(r.Context(), *entry.TypeID); err == nil {
					allTypes = append(allTypes, existingType)
				}
			}
		}
	}

	var allTags []classificationdomain.MetadataTag
	if h.tags != nil {
		allTags, _ = h.tags.ListForEntity(r.Context(), "knowledge")
		for _, tid := range entry.TagIDs {
			var found bool
			for _, t := range allTags {
				if t.ID == tid {
					found = true
					break
				}
			}
			if !found {
				if existingTag, err := h.tags.FindByID(r.Context(), tid); err == nil {
					allTags = append(allTags, existingTag)
				}
			}
		}
	}

	hasTagMap := make(map[int64]bool)
	for _, tid := range entry.TagIDs {
		hasTagMap[tid] = true
	}

	var selectedTypeID int64
	if entry.TypeID != nil {
		selectedTypeID = *entry.TypeID
	}

	data := struct {
		Title          string
		Page           string
		Entry          *knowledgedomain.KnowledgeEntry
		BookID         string
		Types          []classificationdomain.MetadataType
		SelectedTypeID int64
		AllTags        []classificationdomain.MetadataTag
		HasTag         map[int64]bool
		Statuses       []knowledgedomain.EntryStatus
	}{
		Title:          "Modifier la page - " + entry.Title,
		Page:           "knowledge-page-edit",
		Entry:          entry,
		BookID:         bookID,
		Types:          allTypes,
		SelectedTypeID: selectedTypeID,
		AllTags:        allTags,
		HasTag:         hasTagMap,
		Statuses:       []knowledgedomain.EntryStatus{knowledgedomain.StatusDraft, knowledgedomain.StatusReview, knowledgedomain.StatusCompleted},
	}

	if r.Header.Get("HX-Request") == "true" {
		if err := h.renderer.Render(w, "knowledge-page-edit", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// UpdatePage updates a page's content, type, status, and tags
func (h *Handler) UpdatePage(w http.ResponseWriter, r *http.Request) {
	pageID := r.PathValue("id")
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	entry, err := h.knowledge.GetEntry(r.Context(), pageID)
	if err != nil {
		http.Error(w, "entry not found", http.StatusNotFound)
		return
	}

	entry.Title = strings.TrimSpace(r.FormValue("title"))
	entry.ContentMarkdown = r.FormValue("content_markdown")
	bookID := r.FormValue("book_id")

	// Parse TypeID
	typeIDStr := r.FormValue("type_id")
	if typeIDStr != "" && typeIDStr != "0" {
		if tid, err := strconv.ParseInt(typeIDStr, 10, 64); err == nil && tid > 0 {
			entry.TypeID = &tid
		} else {
			entry.TypeID = nil
		}
	} else {
		entry.TypeID = nil
	}

	// Parse Status
	statusStr := strings.TrimSpace(r.FormValue("status"))
	if statusStr != "" {
		entry.Status = knowledgedomain.EntryStatus(statusStr)
	} else {
		entry.Status = knowledgedomain.StatusDraft
	}

	// Parse TagIDs
	tagIDStrs := r.Form["tag_ids[]"]
	if len(tagIDStrs) == 0 {
		tagIDStrs = r.Form["tag_ids"]
	}
	var tagIDs []int64
	for _, tidStr := range tagIDStrs {
		if tid, err := strconv.ParseInt(tidStr, 10, 64); err == nil && tid > 0 {
			tagIDs = append(tagIDs, tid)
		}
	}
	entry.TagIDs = tagIDs

	if err := h.knowledge.UpdateEntry(r.Context(), entry); err != nil {
		http.Error(w, "update error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if bookID == "" {
		bookID, _ = h.knowledge.GetBookIDForEntry(r.Context(), pageID)
	}

	targetURL := "/knowledge/books/" + bookID + "/read/" + pageID
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", targetURL)
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, targetURL, http.StatusSeeOther)
}

// DeleteEntry deletes an entry (book, chapter, or page)
func (h *Handler) DeleteEntry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	bookID := r.URL.Query().Get("book_id")

	if err := h.knowledge.DeleteEntry(r.Context(), id); err != nil {
		http.Error(w, "delete error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if bookID != "" && bookID != id {
		if r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-Target") == "toc-tree-container" {
			if nav, err := h.knowledge.GetPageNavigation(r.Context(), bookID, ""); err == nil {
				_ = h.renderer.Render(w, "knowledge-toc-tree", TOCPageData{
					Book:          nav.TOC.Book,
					TOC:           nav.TOC,
					CurrentPage:   nav.CurrentPage,
					PrevPage:      nav.PrevPage,
					NextPage:      nav.NextPage,
					SwapOOBReader: true,
				})
				return
			}
		}
		http.Redirect(w, r, "/knowledge/books/"+bookID+"/toc", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
