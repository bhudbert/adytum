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
	notesapp "adytum/internal/core/notes/application"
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

type HubRootDomain struct {
	Domain         knowledgedomain.KnowledgeDomain
	SubDomainCount int
	TotalBookCount int
}

type HubDomainCard struct {
	RootID         string
	RootTitle      string
	Number         string
	Domain         knowledgedomain.KnowledgeDomain
	Books          []knowledgedomain.KnowledgeEntry
	SubDomains     []HubDomainCard
	TotalBookCount int
}

type HubPageData struct {
	Title           string
	Page            string
	RootDomains     []HubRootDomain
	ActiveRootID    string
	Domains         []HubDomainCard
	UnassignedBooks []knowledgedomain.KnowledgeEntry
	AllDomains      []knowledgedomain.KnowledgeDomain
	BookCardCounts  map[string]int
}

type DomainFormPageData struct {
	Title         string
	Page          string
	Domain        knowledgedomain.KnowledgeDomain
	ParentDomains []knowledgedomain.KnowledgeDomain
	HasChildren   bool
	ErrorMessage  string
}

type BreadcrumbItem struct {
	ID     string
	Number string
	Title  string
}

type DomainBreadcrumbItem struct {
	ID     string
	RootID string
	Title  string
}

type ReaderPageData struct {
	Title        string
	Page         string
	Navigation   *knowledgedomain.PageNavigation
	ContentHTML  template.HTML
	Book         knowledgedomain.KnowledgeEntry
	CurrentPage  knowledgedomain.KnowledgeEntry
	DomainTrail  []DomainBreadcrumbItem
	Breadcrumb   []BreadcrumbItem
	TOC          knowledgedomain.TableOfContents
	PrevPage     *knowledgedomain.KnowledgeEntry
	NextPage     *knowledgedomain.KnowledgeEntry
	CardCount    int
	ErrorMessage string
}

type TOCPageData struct {
	Title         string
	Page          string
	Book          knowledgedomain.KnowledgeEntry
	BookDomainID  string
	AllDomains    []knowledgedomain.KnowledgeDomain
	TOC           knowledgedomain.TableOfContents
	CurrentPage   knowledgedomain.KnowledgeEntry
	PrevPage      *knowledgedomain.KnowledgeEntry
	NextPage      *knowledgedomain.KnowledgeEntry
	CardCount     int
	SwapOOBReader bool
	ErrorMessage  string
}

type Handler struct {
	knowledge  *knowledgeapp.KnowledgeService
	revisions  *notesapp.RevisionService
	categories *classificationapp.MetadataCategoryService
	types      *classificationapp.MetadataTypeService
	tags       *classificationapp.MetadataTagService
	renderer   *view.Renderer
}

func (h *Handler) WithRevisions(revisions *notesapp.RevisionService) *Handler {
	h.revisions = revisions
	return h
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

// buildOrderedDomainOptions returns domains ordered recursively (root -> "↳ level 2" -> "↳↳ level 3").
func buildOrderedDomainOptions(domains []knowledgedomain.KnowledgeDomain) []knowledgedomain.KnowledgeDomain {
	domainSet := make(map[string]bool, len(domains))
	for _, d := range domains {
		domainSet[d.ID] = true
	}
	childrenByParent := make(map[string][]knowledgedomain.KnowledgeDomain)
	var roots []knowledgedomain.KnowledgeDomain
	for _, d := range domains {
		if d.ParentID != nil && *d.ParentID != "" && domainSet[*d.ParentID] {
			childrenByParent[*d.ParentID] = append(childrenByParent[*d.ParentID], d)
		} else {
			roots = append(roots, d)
		}
	}
	ordered := make([]knowledgedomain.KnowledgeDomain, 0, len(domains))
	var appendNode func(d knowledgedomain.KnowledgeDomain, depth int)
	appendNode = func(d knowledgedomain.KnowledgeDomain, depth int) {
		opt := d
		if depth == 1 {
			opt.Title = "↳ " + d.Title
		} else if depth >= 2 {
			opt.Title = "↳↳ " + d.Title
		}
		ordered = append(ordered, opt)
		for _, child := range childrenByParent[d.ID] {
			appendNode(child, depth+1)
		}
	}
	for _, root := range roots {
		appendNode(root, 0)
	}
	return ordered
}

// eligibleParentDomains returns domains eligible as parent for excludeID while keeping max 3 levels (depth 0, 1, 2).
func eligibleParentDomains(domains []knowledgedomain.KnowledgeDomain, excludeID string) ([]knowledgedomain.KnowledgeDomain, bool) {
	domainByID := make(map[string]knowledgedomain.KnowledgeDomain, len(domains))
	childrenByParent := make(map[string][]knowledgedomain.KnowledgeDomain)
	for _, d := range domains {
		domainByID[d.ID] = d
	}
	for _, d := range domains {
		if d.ParentID != nil && *d.ParentID != "" {
			if _, ok := domainByID[*d.ParentID]; ok {
				childrenByParent[*d.ParentID] = append(childrenByParent[*d.ParentID], d)
			}
		}
	}

	depthOf := func(id string) int {
		depth := 0
		curr := id
		seen := make(map[string]bool)
		for curr != "" && !seen[curr] {
			seen[curr] = true
			d, ok := domainByID[curr]
			if !ok || d.ParentID == nil || *d.ParentID == "" {
				break
			}
			if _, ok := domainByID[*d.ParentID]; !ok {
				break
			}
			depth++
			curr = *d.ParentID
		}
		return depth
	}

	var subtreeHeight func(id string) int
	subtreeHeight = func(id string) int {
		maxH := 0
		for _, c := range childrenByParent[id] {
			h := 1 + subtreeHeight(c.ID)
			if h > maxH {
				maxH = h
			}
		}
		return maxH
	}

	excluded := make(map[string]bool)
	var markExcluded func(id string)
	markExcluded = func(id string) {
		if id == "" || excluded[id] {
			return
		}
		excluded[id] = true
		for _, c := range childrenByParent[id] {
			markExcluded(c.ID)
		}
	}

	subH := 0
	if excludeID != "" {
		subH = subtreeHeight(excludeID)
		markExcluded(excludeID)
	}
	if subH >= 2 {
		return nil, true
	}

	ordered := buildOrderedDomainOptions(domains)
	var parents []knowledgedomain.KnowledgeDomain
	for _, d := range ordered {
		if excluded[d.ID] {
			continue
		}
		if depthOf(d.ID)+1+subH <= 2 {
			parents = append(parents, d)
		}
	}
	return parents, false
}

// HubPage displays all knowledge domains (Level 1 big filter buttons, Level 2 cards, Level 3 nested sub-domains).
func (h *Handler) HubPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	domains, _ := h.knowledge.ListDomains(ctx)
	allBooks, _ := h.knowledge.ListAllBooks(ctx)

	booksByDomain := make(map[string][]knowledgedomain.KnowledgeEntry, len(domains))
	domainSet := make(map[string]bool, len(domains))
	for _, d := range domains {
		domainSet[d.ID] = true
	}

	var unassigned []knowledgedomain.KnowledgeEntry
	for _, b := range allBooks {
		if b.DomainID != nil && *b.DomainID != "" && domainSet[*b.DomainID] {
			booksByDomain[*b.DomainID] = append(booksByDomain[*b.DomainID], b)
		} else {
			unassigned = append(unassigned, b)
		}
	}

	childrenByParent := make(map[string][]knowledgedomain.KnowledgeDomain)
	var roots []knowledgedomain.KnowledgeDomain
	for _, d := range domains {
		if d.ParentID != nil && *d.ParentID != "" && domainSet[*d.ParentID] {
			childrenByParent[*d.ParentID] = append(childrenByParent[*d.ParentID], d)
		} else {
			roots = append(roots, d)
		}
	}

	rootDomains := make([]HubRootDomain, 0, len(roots))
	cards := make([]HubDomainCard, 0)

	for _, root := range roots {
		rootBooks := booksByDomain[root.ID]
		root.BookCount = len(rootBooks)
		rootTotalBooks := len(rootBooks)
		level2List := childrenByParent[root.ID]

		// Si le domaine racine a des manuels directs OU n'a pas encore de niveau 2, on l'affiche aussi comme bloc-carte
		if len(rootBooks) > 0 || len(level2List) == 0 {
			cards = append(cards, HubDomainCard{
				RootID:         root.ID,
				RootTitle:      root.Title,
				Domain:         root,
				Books:          rootBooks,
				TotalBookCount: len(rootBooks),
			})
		}

		// Chaque enfant de niveau 2 devient un bloc-carte numéroté 1, 2, 3... dans le scope du domaine racine (niveau 0)
		for idx2, lvl2 := range level2List {
			lvl2Num := strconv.Itoa(idx2 + 1)
			lvl2Books := booksByDomain[lvl2.ID]
			lvl2.BookCount = len(lvl2Books)
			lvl2Total := len(lvl2Books)

			var lvl3Cards []HubDomainCard
			for idx3, lvl3 := range childrenByParent[lvl2.ID] {
				lvl3Num := lvl2Num + "." + strconv.Itoa(idx3+1)
				lvl3Books := booksByDomain[lvl3.ID]
				lvl3.BookCount = len(lvl3Books)
				lvl2Total += len(lvl3Books)
				lvl3Cards = append(lvl3Cards, HubDomainCard{
					RootID:         root.ID,
					RootTitle:      root.Title,
					Number:         lvl3Num,
					Domain:         lvl3,
					Books:          lvl3Books,
					TotalBookCount: len(lvl3Books),
				})
			}

			rootTotalBooks += lvl2Total
			cards = append(cards, HubDomainCard{
				RootID:         root.ID,
				RootTitle:      root.Title,
				Number:         lvl2Num,
				Domain:         lvl2,
				Books:          lvl2Books,
				SubDomains:     lvl3Cards,
				TotalBookCount: lvl2Total,
			})
		}

		rootDomains = append(rootDomains, HubRootDomain{
			Domain:         root,
			SubDomainCount: len(level2List),
			TotalBookCount: rootTotalBooks,
		})
	}

	cardCounts := make(map[string]int, len(allBooks))
	if h.revisions != nil {
		for _, b := range allBooks {
			if c, err := h.revisions.CountCardsByBook(ctx, b.ID); err == nil {
				cardCounts[b.ID] = c
			}
		}
	}

	activeRootID := strings.TrimSpace(r.URL.Query().Get("root"))

	data := HubPageData{
		Title:           "Connaissances - Adytum",
		Page:            "knowledge-hub",
		RootDomains:     rootDomains,
		ActiveRootID:    activeRootID,
		Domains:         cards,
		UnassignedBooks: unassigned,
		AllDomains:      buildOrderedDomainOptions(domains),
		BookCardCounts:  cardCounts,
	}

	if r.Header.Get("HX-Request") == "true" {
		if err := h.renderer.Render(w, "knowledge-hub", data); err != nil {
			http.Error(w, "render hub error: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		http.Error(w, "render hub error: "+err.Error(), http.StatusInternalServerError)
	}
}

// NewDomainForm renders the creation form for a new KnowledgeDomain.
func (h *Handler) NewDomainForm(w http.ResponseWriter, r *http.Request) {
	allDomains, _ := h.knowledge.ListDomains(r.Context())
	parents, _ := eligibleParentDomains(allDomains, "")
	var preselectedParent *string
	if pid := strings.TrimSpace(r.URL.Query().Get("parent_id")); pid != "" {
		preselectedParent = &pid
	}
	data := DomainFormPageData{
		Title: "Nouveau Domaine - Connaissances",
		Page:  "knowledge-domain-form",
		Domain: knowledgedomain.KnowledgeDomain{
			Color:    "#4f46e5",
			IconTone: knowledgedomain.IconToneLight,
			ParentID: preselectedParent,
		},
		ParentDomains: parents,
	}
	if err := h.renderer.Render(w, "home", data); err != nil {
		http.Error(w, "render domain form error: "+err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) resolveRootDomainID(ctx context.Context, domainID string) string {
	currID := strings.TrimSpace(domainID)
	visited := make(map[string]bool)
	for currID != "" && !visited[currID] {
		visited[currID] = true
		d, err := h.knowledge.GetDomain(ctx, currID)
		if err != nil || d == nil {
			break
		}
		if d.ParentID == nil || strings.TrimSpace(*d.ParentID) == "" {
			return d.ID
		}
		currID = strings.TrimSpace(*d.ParentID)
	}
	return strings.TrimSpace(domainID)
}

// CreateDomain handles POST /knowledge/domains.
func (h *Handler) CreateDomain(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	description := strings.TrimSpace(r.FormValue("description"))
	color := strings.TrimSpace(r.FormValue("color"))
	icon := strings.TrimSpace(r.FormValue("icon"))
	iconTone := strings.TrimSpace(r.FormValue("icon_tone"))
	if color == "" {
		color = "#4f46e5"
	}
	if iconTone == "" {
		iconTone = knowledgedomain.IconToneLight
	}
	var parentID *string
	if rawParent := strings.TrimSpace(r.FormValue("parent_id")); rawParent != "" {
		parentID = &rawParent
	}

	created, err := h.knowledge.CreateDomain(r.Context(), title, description, color, icon, iconTone, parentID)
	if err != nil {
		allDomains, _ := h.knowledge.ListDomains(r.Context())
		parents, _ := eligibleParentDomains(allDomains, "")
		data := DomainFormPageData{
			Title:         "Nouveau Domaine - Connaissances",
			Page:          "knowledge-domain-form",
			Domain:        knowledgedomain.KnowledgeDomain{Title: title, Description: description, Color: color, Icon: icon, IconTone: iconTone, ParentID: parentID},
			ParentDomains: parents,
			ErrorMessage:  err.Error(),
		}
		w.WriteHeader(http.StatusBadRequest)
		_ = h.renderer.Render(w, "home", data)
		return
	}

	redirectURL := "/knowledge/books"
	if rootID := h.resolveRootDomainID(r.Context(), created.ID); rootID != "" {
		redirectURL = "/knowledge/books?root=" + rootID
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

// ReorderDomains handles POST /knowledge/domains/reorder for Drag & Drop ordering & cross-domain moves.
func (h *Handler) ReorderDomains(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Groups []struct {
			ParentID   string   `json:"parent_id"`
			OrderedIDs []string `json:"ordered_ids"`
		} `json:"groups"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid json payload", http.StatusBadRequest)
		return
	}

	groups := make([]knowledgeapp.DomainReorderGroup, 0, len(payload.Groups))
	for _, g := range payload.Groups {
		var pid *string
		if trimmed := strings.TrimSpace(g.ParentID); trimmed != "" {
			p := trimmed
			pid = &p
		}
		groups = append(groups, knowledgeapp.DomainReorderGroup{
			ParentID:   pid,
			OrderedIDs: g.OrderedIDs,
		})
	}

	if err := h.knowledge.ReorderDomains(r.Context(), groups); err != nil {
		http.Error(w, "reorder domains error: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

// DeleteDomain handles DELETE /knowledge/domains/{id}.
func (h *Handler) DeleteDomain(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		http.Error(w, "domain id is required", http.StatusBadRequest)
		return
	}
	if err := h.knowledge.DeleteDomain(r.Context(), id); err != nil {
		http.Error(w, "delete domain error: "+err.Error(), http.StatusNotFound)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		h.HubPage(w, r)
		return
	}
	http.Redirect(w, r, "/knowledge/books", http.StatusSeeOther)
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
		DomainTrail: h.buildDomainTrail(ctx, nav.TOC.Book.DomainID),
		Breadcrumb:  buildBreadcrumbPath(nav.TOC.Nodes, nav.CurrentPage.ID),
		TOC:         nav.TOC,
		PrevPage:    nav.PrevPage,
		NextPage:    nav.NextPage,
		CardCount:   h.countBookCards(r, nav.TOC.Book.ID),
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

// buildDomainTrail returns the ordered chain of domains from level 0 (root) down to domainID.
func (h *Handler) buildDomainTrail(ctx context.Context, domainID *string) []DomainBreadcrumbItem {
	if domainID == nil || strings.TrimSpace(*domainID) == "" {
		return nil
	}
	var chain []knowledgedomain.KnowledgeDomain
	currID := strings.TrimSpace(*domainID)
	visited := make(map[string]bool)
	for currID != "" && !visited[currID] {
		visited[currID] = true
		d, err := h.knowledge.GetDomain(ctx, currID)
		if err != nil || d == nil {
			break
		}
		chain = append(chain, *d)
		if d.ParentID == nil || strings.TrimSpace(*d.ParentID) == "" {
			break
		}
		currID = strings.TrimSpace(*d.ParentID)
	}
	if len(chain) == 0 {
		return nil
	}
	rootID := chain[len(chain)-1].ID
	trail := make([]DomainBreadcrumbItem, 0, len(chain))
	for i := len(chain) - 1; i >= 0; i-- {
		trail = append(trail, DomainBreadcrumbItem{
			ID:     chain[i].ID,
			RootID: rootID,
			Title:  chain[i].Title,
		})
	}
	return trail
}

// buildBreadcrumbPath returns the chain of ancestor chapter nodes leading to targetID.
func buildBreadcrumbPath(nodes []knowledgedomain.TOCNode, targetID string) []BreadcrumbItem {
	if targetID == "" {
		return nil
	}
	var path []BreadcrumbItem
	var walk func(items []knowledgedomain.TOCNode, ancestors []BreadcrumbItem) bool
	walk = func(items []knowledgedomain.TOCNode, ancestors []BreadcrumbItem) bool {
		for _, node := range items {
			if node.Entry.ID == targetID {
				path = append([]BreadcrumbItem(nil), ancestors...)
				return true
			}
			nextAncestors := append(append([]BreadcrumbItem(nil), ancestors...), BreadcrumbItem{
				ID:     node.Entry.ID,
				Number: node.Number,
				Title:  node.Entry.Title,
			})
			for _, p := range node.Pages {
				if p.ID == targetID {
					path = nextAncestors
					return true
				}
			}
			if walk(node.SubChapters, nextAncestors) {
				return true
			}
		}
		return false
	}
	walk(nodes, nil)
	return path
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
		CardCount:   h.countBookCards(r, nav.TOC.Book.ID),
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

// MoveTreeNode handles cross-container drag-and-drop reparenting and reordering (PUT /knowledge/courses/{course_id}/tree/move)
func (h *Handler) MoveTreeNode(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	courseID := strings.TrimSpace(r.PathValue("course_id"))
	if courseID == "" {
		courseID = strings.TrimSpace(r.PathValue("bookID"))
	}
	if courseID == "" {
		courseID = strings.TrimSpace(r.PathValue("id"))
	}
	if courseID == "" {
		http.Error(w, "course_id is required", http.StatusBadRequest)
		return
	}

	var movedItemID string
	var itemType string
	var newParentID *string
	var orderedSiblingIDs []string
	var currentPageID string

	if strings.Contains(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		var payload struct {
			MovedItemID       string   `json:"moved_item_id"`
			ItemType          string   `json:"item_type"`
			NewParentID       *string  `json:"new_parent_id"`
			OrderedSiblingIDs []string `json:"ordered_sibling_ids"`
			CurrentPageID     string   `json:"current_page_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "invalid json payload", http.StatusBadRequest)
			return
		}
		movedItemID = strings.TrimSpace(payload.MovedItemID)
		itemType = strings.TrimSpace(payload.ItemType)
		if payload.NewParentID != nil {
			trimmed := strings.TrimSpace(*payload.NewParentID)
			if trimmed != "" && trimmed != "null" && trimmed != courseID {
				newParentID = &trimmed
			}
		}
		orderedSiblingIDs = payload.OrderedSiblingIDs
		currentPageID = strings.TrimSpace(payload.CurrentPageID)
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		movedItemID = strings.TrimSpace(r.FormValue("moved_item_id"))
		itemType = strings.TrimSpace(r.FormValue("item_type"))
		rawParent := strings.TrimSpace(r.FormValue("new_parent_id"))
		if rawParent != "" && rawParent != "null" && rawParent != courseID {
			newParentID = &rawParent
		}
		currentPageID = strings.TrimSpace(r.FormValue("current_page_id"))
		for _, key := range []string{"ordered_sibling_ids[]", "ordered_sibling_ids"} {
			if vals := r.Form[key]; len(vals) > 0 {
				orderedSiblingIDs = vals
				break
			}
		}
	}

	if len(orderedSiblingIDs) == 1 && strings.Contains(orderedSiblingIDs[0], ",") {
		parts := strings.Split(orderedSiblingIDs[0], ",")
		expanded := make([]string, 0, len(parts))
		for _, p := range parts {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				expanded = append(expanded, trimmed)
			}
		}
		orderedSiblingIDs = expanded
	}

	err := h.knowledge.MoveAndReorderNode(ctx, knowledgedomain.MoveNodeRequest{
		CourseID:          courseID,
		MovedItemID:       movedItemID,
		ItemType:          itemType,
		NewParentID:       newParentID,
		OrderedSiblingIDs: orderedSiblingIDs,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	nav, err := h.knowledge.GetPageNavigation(ctx, courseID, currentPageID)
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
	if err := h.renderer.Render(w, "knowledge-toc-tree", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// EditDomainForm renders the full edit form for an autonomous KnowledgeDomain,
// or falls back to the inline edit form for a root book title (GET /knowledge/domains/{id}/edit)
func (h *Handler) EditDomainForm(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		http.Error(w, "domain id is required", http.StatusBadRequest)
		return
	}

	if dom, err := h.knowledge.GetDomain(ctx, id); err == nil && dom != nil {
		allDomains, _ := h.knowledge.ListDomains(ctx)
		parents, hasChildren := eligibleParentDomains(allDomains, dom.ID)
		data := DomainFormPageData{
			Title:         "Modifier le Domaine - Connaissances",
			Page:          "knowledge-domain-form",
			Domain:        *dom,
			ParentDomains: parents,
			HasChildren:   hasChildren,
		}
		if err := h.renderer.Render(w, "home", data); err != nil {
			http.Error(w, "render domain edit form error: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	entry, err := h.knowledge.GetEntry(ctx, id)
	if err != nil {
		if h.categories != nil {
			if catID, pErr := strconv.ParseInt(id, 10, 64); pErr == nil && catID > 0 {
				if cat, cErr := h.categories.FindByID(ctx, catID); cErr == nil {
					entry = &knowledgedomain.KnowledgeEntry{
						ID:    id,
						Title: cat.Name,
					}
					err = nil
				}
			}
		}
	}
	if err != nil || entry == nil {
		http.Error(w, "domain not found", http.StatusNotFound)
		return
	}

	allDomains, _ := h.knowledge.ListDomains(ctx)
	bookDomainID := ""
	if entry.DomainID != nil {
		bookDomainID = *entry.DomainID
	}
	data := TOCPageData{
		Book:         *entry,
		BookDomainID: bookDomainID,
		AllDomains:   buildOrderedDomainOptions(allDomains),
	}
	if err := h.renderer.Render(w, "knowledge-domain-edit", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// DomainHeader renders the domain/book header fragment (GET /knowledge/domains/{id}/header)
func (h *Handler) DomainHeader(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := strings.TrimSpace(r.PathValue("id"))
	entry, err := h.knowledge.GetEntry(ctx, id)
	if err != nil {
		if h.categories != nil {
			if catID, pErr := strconv.ParseInt(id, 10, 64); pErr == nil && catID > 0 {
				if cat, cErr := h.categories.FindByID(ctx, catID); cErr == nil {
					entry = &knowledgedomain.KnowledgeEntry{
						ID:    id,
						Title: cat.Name,
					}
					err = nil
				}
			}
		}
	}
	if err != nil || entry == nil {
		http.Error(w, "domain not found", http.StatusNotFound)
		return
	}

	data := TOCPageData{
		Book: *entry,
	}
	if err := h.renderer.Render(w, "knowledge-domain-header", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// UpdateDomain updates a domain / root book title (PUT /knowledge/domains/{id})
func (h *Handler) UpdateDomain(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		http.Error(w, "domain id is required", http.StatusBadRequest)
		return
	}

	if dom, err := h.knowledge.GetDomain(ctx, id); err == nil && dom != nil {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		title := strings.TrimSpace(r.FormValue("title"))
		description := strings.TrimSpace(r.FormValue("description"))
		color := strings.TrimSpace(r.FormValue("color"))
		icon := strings.TrimSpace(r.FormValue("icon"))
		iconTone := strings.TrimSpace(r.FormValue("icon_tone"))
		if color == "" {
			color = dom.Color
		}
		if iconTone == "" {
			iconTone = dom.IconTone
		}
		var parentID *string
		if rawParent := strings.TrimSpace(r.FormValue("parent_id")); rawParent != "" {
			parentID = &rawParent
		}
		updated, err := h.knowledge.UpdateDomainInfo(ctx, id, title, description, color, icon, iconTone, parentID)
		if err != nil {
			allDomains, _ := h.knowledge.ListDomains(ctx)
			parents, hasChildren := eligibleParentDomains(allDomains, id)
			data := DomainFormPageData{
				Title:         "Modifier le Domaine - Connaissances",
				Page:          "knowledge-domain-form",
				Domain:        knowledgedomain.KnowledgeDomain{ID: id, Title: title, Description: description, Color: color, Icon: icon, IconTone: iconTone, ParentID: parentID},
				ParentDomains: parents,
				HasChildren:   hasChildren,
				ErrorMessage:  err.Error(),
			}
			w.WriteHeader(http.StatusBadRequest)
			_ = h.renderer.Render(w, "home", data)
			return
		}
		redirectURL := "/knowledge/books"
		if rootID := h.resolveRootDomainID(ctx, updated.ID); rootID != "" {
			redirectURL = "/knowledge/books?root=" + rootID
		}
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
		return
	}

	var newTitle string
	var newDomainID *string
	hasDomainField := false
	if strings.Contains(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		var payload struct {
			Title    string  `json:"title"`
			NewTitle string  `json:"new_title"`
			Name     string  `json:"name"`
			DomainID *string `json:"domain_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		newTitle = strings.TrimSpace(payload.Title)
		if newTitle == "" {
			newTitle = strings.TrimSpace(payload.NewTitle)
		}
		if newTitle == "" {
			newTitle = strings.TrimSpace(payload.Name)
		}
		if payload.DomainID != nil {
			hasDomainField = true
			newDomainID = payload.DomainID
		}
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		for _, key := range []string{"title", "new_title", "name"} {
			if v := strings.TrimSpace(r.FormValue(key)); v != "" {
				newTitle = v
				break
			}
		}
		if _, exists := r.Form["domain_id"]; exists {
			hasDomainField = true
			v := strings.TrimSpace(r.FormValue("domain_id"))
			if v != "" {
				newDomainID = &v
			}
		}
	}

	if newTitle == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	updated, err := h.knowledge.UpdateBookMeta(ctx, id, newTitle, newDomainID, hasDomainField)
	if err != nil && h.categories != nil {
		if catID, pErr := strconv.ParseInt(id, 10, 64); pErr == nil && catID > 0 {
			if cat, cErr := h.categories.FindByID(ctx, catID); cErr == nil {
				cat.Name = newTitle
				if uCat, uErr := h.categories.Update(ctx, cat); uErr == nil {
					updated = &knowledgedomain.KnowledgeEntry{
						ID:    id,
						Title: uCat.Name,
					}
					err = nil
				}
			}
		}
	}
	if err != nil || updated == nil {
		http.Error(w, "update domain error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if hasDomainField && r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Refresh", "true")
	}

	data := TOCPageData{
		Book: *updated,
	}
	if err := h.renderer.Render(w, "knowledge-domain-header", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// CreateBook creates a new book (notebook) — requires a domain_id when created from the Knowledge hub.
func (h *Handler) CreateBook(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	summary := strings.TrimSpace(r.FormValue("summary"))
	domainIDStr := strings.TrimSpace(r.FormValue("domain_id"))
	catIDStr := r.FormValue("category_id")
	catID, _ := strconv.ParseInt(catIDStr, 10, 64)

	if title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	var book *knowledgedomain.KnowledgeEntry
	var err error
	if domainIDStr != "" || catID == 0 {
		if domainIDStr == "" {
			http.Error(w, "un domaine est obligatoire pour créer un notebook", http.StatusBadRequest)
			return
		}
		dID := &domainIDStr
		book, err = h.knowledge.CreateBookInDomain(r.Context(), title, summary, dID)
	} else {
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

		book, err = h.knowledge.CreateBookWithOptions(r.Context(), title, summary, catID, typeID, status, nil)
	}
	if err != nil {
		http.Error(w, "create book error: "+err.Error(), http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/knowledge/books/"+book.ID+"/read", http.StatusSeeOther)
}

// ReorderBooks handles POST /knowledge/books/reorder for Drag & Drop ordering & moving notes across domains.
func (h *Handler) ReorderBooks(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Groups []struct {
			DomainID   string   `json:"domain_id"`
			OrderedIDs []string `json:"ordered_ids"`
		} `json:"groups"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid json payload", http.StatusBadRequest)
		return
	}

	groups := make([]knowledgeapp.BookReorderGroup, 0, len(payload.Groups))
	for _, g := range payload.Groups {
		groups = append(groups, knowledgeapp.BookReorderGroup{
			DomainID:   strings.TrimSpace(g.DomainID),
			OrderedIDs: g.OrderedIDs,
		})
	}

	if err := h.knowledge.ReorderBooks(r.Context(), groups); err != nil {
		http.Error(w, "reorder books error: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

// CreateChapter creates a chapter or sub-chapter under a book or parent chapter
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

	parentID := strings.TrimSpace(r.FormValue("parent_id"))
	if parentID == "" {
		parentID = strings.TrimSpace(r.PathValue("parentID"))
	}
	if parentID == "" {
		parentID = bookID
	}
	if bookID == "" {
		bookID = strings.TrimSpace(r.FormValue("book_id"))
	}

	_, err := h.knowledge.CreateChapter(r.Context(), parentID, title)
	if err != nil {
		http.Error(w, "create chapter error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if bookID == "" {
		bookID, _ = h.knowledge.GetBookIDForEntry(r.Context(), parentID)
	}

	if r.Header.Get("HX-Request") == "true" {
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

	if r.Header.Get("HX-Request") == "true" {
		if r.Header.Get("HX-Target") == "knowledge-hub-container" {
			h.HubPage(w, r)
			return
		}
		w.Header().Set("HX-Redirect", "/knowledge/books")
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, "/knowledge/books", http.StatusSeeOther)
}
