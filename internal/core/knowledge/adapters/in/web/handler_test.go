package web_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"adytum/internal/core/knowledge/adapters/in/web"
	"adytum/internal/core/knowledge/adapters/out/sqlite"
	"adytum/internal/core/knowledge/application"
	classificationsqlite "adytum/internal/shared/classification/adapters/out/sqlite"
	classificationapp "adytum/internal/shared/classification/application"
	classificationdomain "adytum/internal/shared/classification/domain"
	sharedsqlite "adytum/internal/shared/sqlite"
	"adytum/internal/view"
)

func setupTestRenderer(t *testing.T) *view.Renderer {
	t.Helper()
	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("failed to initialize renderer: %v", err)
	}
	return renderer
}

func TestKnowledgeWebHandler(t *testing.T) {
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
	typeSvc := classificationapp.NewMetadataTypeService(typeRepo)
	docType, err := typeSvc.Create(ctx, classificationdomain.MetadataType{
		Name:                  "Manuel de Référence",
		Description:           "Documentation de référence",
		ApplicableEntityTypes: "knowledge",
	})
	if err != nil {
		t.Fatalf("create type: %v", err)
	}

	tagRepo := classificationsqlite.NewMetadataTagRepository(db)
	tagSvc := classificationapp.NewMetadataTagService(tagRepo)
	tag, err := tagSvc.Create(ctx, classificationdomain.MetadataTag{
		Name:                  "Harmonie",
		Description:           "Concepts harmoniques",
		ApplicableEntityTypes: "knowledge",
	})
	if err != nil {
		t.Fatalf("create tag: %v", err)
	}

	catRepo := classificationsqlite.NewMetadataCategoryRepository(db)
	catSvc := classificationapp.NewMetadataCategoryService(catRepo)
	cat, err := catSvc.Create(ctx, classificationdomain.MetadataCategory{
		Name:                  "Musique",
		Description:           "Domaine musique",
		ApplicableEntityTypes: "knowledge",
	})
	if err != nil {
		t.Fatalf("create category: %v", err)
	}

	entryRepo := sqlite.NewKnowledgeEntryRepository(db)
	hierRepo := sqlite.NewKnowledgeHierarchyRepository(db)
	domRepo := sqlite.NewKnowledgeDomainRepository(db)
	svc := application.NewKnowledgeService(entryRepo, hierRepo).WithDomainRepository(domRepo)

	dom, err := svc.CreateDomain(ctx, "Musique & Théorie", "Manuels musicaux", "#059669", "music", "light", nil)
	if err != nil {
		t.Fatalf("create domain: %v", err)
	}

	renderer := setupTestRenderer(t)
	handler := web.NewHandler(svc, catSvc, typeSvc, tagSvc, renderer)

	// 1. Create Book via Service
	book, err := svc.CreateBook(ctx, "Guitare Moderne", "Manuel complet", cat.ID)
	if err != nil {
		t.Fatalf("create book: %v", err)
	}
	chap, err := svc.CreateChapter(ctx, book.ID, "Chapitre 1 : Les Gammes")
	if err != nil {
		t.Fatalf("create chapter: %v", err)
	}
	page, err := svc.CreatePage(ctx, chap.ID, "Pentatonique", "# Gamme Pentatonique\n\nContenu détaillé")
	if err != nil {
		t.Fatalf("create page: %v", err)
	}

	// 2. Test Sidebar endpoint
	t.Run("Sidebar", func(t *testing.T) {
		// Category 1: empty domain without any books or subcategories
		_, err := catSvc.Create(ctx, classificationdomain.MetadataCategory{
			Name:                  "Sciences Pures",
			Description:           "Domaine vide",
			ApplicableEntityTypes: "knowledge",
		})
		if err != nil {
			t.Fatalf("create empty cat: %v", err)
		}

		// Category 2: parent domain with NO direct books, but with a child that HAS a book
		itCat, err := catSvc.Create(ctx, classificationdomain.MetadataCategory{
			Name:                  "Informatique",
			Description:           "Domaine IT",
			ApplicableEntityTypes: "knowledge",
		})
		if err != nil {
			t.Fatalf("create IT cat: %v", err)
		}

		itCatIDStr := fmt.Sprintf("%d", itCat.ID)
		devopsCat, err := catSvc.Create(ctx, classificationdomain.MetadataCategory{
			Name:                  "DevOps",
			Description:           "Sous-domaine DevOps",
			ApplicableEntityTypes: "knowledge",
			ParentID:              &itCatIDStr,
		})
		if err != nil {
			t.Fatalf("create DevOps subcat: %v", err)
		}

		_, err = svc.CreateBook(ctx, "Guide Kubernetes", "Manuel K8s", devopsCat.ID)
		if err != nil {
			t.Fatalf("create devops book: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/knowledge/sidebar", nil)
		w := httptest.NewRecorder()
		handler.Sidebar(w, req)

		resp := w.Result()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
		}
		body := w.Body.String()
		if !strings.Contains(body, "Musique") || !strings.Contains(body, "Guitare Moderne") {
			t.Errorf("expected body to contain Musique and Guitare Moderne, got:\n%s", body)
		}

		// The empty domain "Sciences Pures" must display "Aucun livre dans ce domaine"
		if !strings.Contains(body, "Sciences Pures") || !strings.Contains(body, "Aucun livre dans ce domaine") {
			t.Errorf("expected body to display empty domain message for Sciences Pures")
		}

		// The domain "Informatique" has a subcategory "DevOps" with a book,
		// so it should display "Guide Kubernetes" and "DevOps",
		// but should NOT display "Aucun livre dans ce domaine" for Informatique!
		if !strings.Contains(body, "Informatique") || !strings.Contains(body, "DevOps") || !strings.Contains(body, "Guide Kubernetes") {
			t.Errorf("expected body to contain Informatique, DevOps, and Guide Kubernetes")
		}

		// Check section for Informatique specifically
		itIdx := strings.Index(body, "Informatique")
		if itIdx != -1 {
			// Find closing details tag for Informatique
			itSection := body[itIdx:]
			if closeIdx := strings.Index(itSection, "</details>"); closeIdx != -1 {
				itSection = itSection[:closeIdx]
			}
			if strings.Contains(itSection, "Aucun livre dans ce domaine") {
				t.Errorf("expected Informatique section to NOT contain 'Aucun livre dans ce domaine', but got:\n%s", itSection)
			}
		}
	})

	// 3. Test EditPageForm & UpdatePage endpoint with type, status, tags
	t.Run("EditPageForm_and_UpdatePage", func(t *testing.T) {
		// GET Edit Form (Full page non-HTMX)
		reqEdit := httptest.NewRequest(http.MethodGet, "/knowledge/pages/"+page.ID+"/edit", nil)
		reqEdit.SetPathValue("id", page.ID)
		wEdit := httptest.NewRecorder()
		handler.EditPageForm(wEdit, reqEdit)

		if wEdit.Result().StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on edit form, got %d", wEdit.Result().StatusCode)
		}
		editBody := wEdit.Body.String()
		if !strings.Contains(editBody, "Manuel de Référence") || !strings.Contains(editBody, "Harmonie") {
			t.Errorf("expected edit form to include type and tag, got:\n%s", editBody)
		}

		// GET Edit Form (HTMX partial)
		reqEditHTMX := httptest.NewRequest(http.MethodGet, "/knowledge/pages/"+page.ID+"/edit", nil)
		reqEditHTMX.SetPathValue("id", page.ID)
		reqEditHTMX.Header.Set("HX-Request", "true")
		wEditHTMX := httptest.NewRecorder()
		handler.EditPageForm(wEditHTMX, reqEditHTMX)

		if wEditHTMX.Result().StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on htmx edit form, got %d", wEditHTMX.Result().StatusCode)
		}
		editHTMXBody := wEditHTMX.Body.String()
		if !strings.Contains(editHTMXBody, "Manuel de Référence") || !strings.Contains(editHTMXBody, "Harmonie") {
			t.Errorf("expected htmx edit form to include type and tag, got:\n%s", editHTMXBody)
		}

		// POST Update Page
		form := url.Values{
			"title":            {"Gamme Pentatonique Avancée"},
			"content_markdown": {"# Gamme Pentatonique Avancée\n\nContenu enrichi avec tags."},
			"type_id":          {fmt.Sprintf("%d", docType.ID)},
			"status":           {"COMPLETED"},
			"tag_ids[]":        {fmt.Sprintf("%d", tag.ID)},
			"book_id":          {book.ID},
		}
		reqUpdate := httptest.NewRequest(http.MethodPost, "/knowledge/pages/"+page.ID+"/update", strings.NewReader(form.Encode()))
		reqUpdate.SetPathValue("id", page.ID)
		reqUpdate.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		wUpdate := httptest.NewRecorder()
		handler.UpdatePage(wUpdate, reqUpdate)

		if wUpdate.Result().StatusCode != http.StatusSeeOther {
			t.Fatalf("expected 303 See Other, got %d", wUpdate.Result().StatusCode)
		}

		// Verify page updated
		updated, err := svc.GetEntry(ctx, page.ID)
		if err != nil {
			t.Fatalf("get updated entry: %v", err)
		}
		if updated.Status != "COMPLETED" || updated.TypeID == nil || *updated.TypeID != docType.ID {
			t.Fatalf("unexpected updated fields: status=%s typeID=%v", updated.Status, updated.TypeID)
		}

		// POST Update Page via HTMX (HX-Redirect header)
		formHTMX := url.Values{
			"title":            {"Gamme Pentatonique Avancée"},
			"content_markdown": {"# Gamme Pentatonique Avancée\n\nMise à jour par requête HTMX."},
			"type_id":          {fmt.Sprintf("%d", docType.ID)},
			"status":           {"COMPLETED"},
			"tag_ids[]":        {fmt.Sprintf("%d", tag.ID)},
			"book_id":          {book.ID},
		}
		reqUpdateHTMX := httptest.NewRequest(http.MethodPost, "/knowledge/pages/"+page.ID+"/update", strings.NewReader(formHTMX.Encode()))
		reqUpdateHTMX.SetPathValue("id", page.ID)
		reqUpdateHTMX.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		reqUpdateHTMX.Header.Set("HX-Request", "true")
		wUpdateHTMX := httptest.NewRecorder()
		handler.UpdatePage(wUpdateHTMX, reqUpdateHTMX)

		if wUpdateHTMX.Result().StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on HTMX update, got %d", wUpdateHTMX.Result().StatusCode)
		}
		if redirectHeader := wUpdateHTMX.Header().Get("HX-Redirect"); !strings.Contains(redirectHeader, page.ID) {
			t.Errorf("expected HX-Redirect header containing page ID, got %q", redirectHeader)
		}
	})

	// 4. Test ReaderPage endpoint with badges
	t.Run("ReaderPage", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/knowledge/books/"+book.ID+"/read/"+page.ID, nil)
		req.SetPathValue("bookID", book.ID)
		req.SetPathValue("pageID", page.ID)
		req.Header.Set("HX-Request", "true")

		w := httptest.NewRecorder()
		handler.ReaderPage(w, req)

		resp := w.Result()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
		}
		body := w.Body.String()
		if !strings.Contains(body, "Gamme Pentatonique Avancée") || !strings.Contains(body, "Guitare Moderne") {
			t.Errorf("expected body to contain Pentatonique and book title, got:\n%s", body)
		}
		if !strings.Contains(body, "Validé") {
			t.Errorf("expected body to contain Validé status badge, got:\n%s", body)
		}
		if !strings.Contains(body, "#Harmonie") {
			t.Errorf("expected body to contain #Harmonie tag pill, got:\n%s", body)
		}
		if !strings.Contains(body, "Chapitre 1 : Les Gammes") {
			t.Errorf("expected breadcrumb to contain ancestor chapter title")
		}
		if !strings.Contains(body, `id="reader-toc-filter"`) || !strings.Contains(body, `id="reader-focus-toggle"`) {
			t.Errorf("expected reader filter input and focus toggle button")
		}
		if !strings.Contains(body, `Page de garde`) {
			t.Errorf("expected TOC to contain Page de garde entry")
		}
	})

	// 4b. Test HubPage & Domain CRUD endpoints (GET /knowledge/books, POST /knowledge/domains, DELETE)
	t.Run("HubPageAndDomainCRUD", func(t *testing.T) {
		if _, err := svc.CreateBookInDomain(ctx, "Harmonie Moderne", "Guide accords", &dom.ID); err != nil {
			t.Fatalf("create book in domain: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "/knowledge/books", nil)
		req.Header.Set("HX-Request", "true")

		w := httptest.NewRecorder()
		handler.HubPage(w, req)

		if w.Result().StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on HubPage, got %d", w.Result().StatusCode)
		}
		body := w.Body.String()
		if !strings.Contains(body, "Domaines de Connaissances") || !strings.Contains(body, "Musique &amp; Théorie") || !strings.Contains(body, "Harmonie Moderne") {
			t.Errorf("expected hub heading, domain card and book title in HubPage, got:\n%s", body)
		}

		// Create new domain via POST /knowledge/domains
		domForm := url.Values{
			"title":       {"Architecture"},
			"description": {"Patterns & DDD"},
			"color":       {"#0284c7"},
		}
		reqCreate := httptest.NewRequest(http.MethodPost, "/knowledge/domains", strings.NewReader(domForm.Encode()))
		reqCreate.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		wCreate := httptest.NewRecorder()
		handler.CreateDomain(wCreate, reqCreate)
		if wCreate.Result().StatusCode != http.StatusSeeOther {
			t.Fatalf("expected 303 on CreateDomain, got %d", wCreate.Result().StatusCode)
		}

		// Edit form for autonomous domain
		reqEdit := httptest.NewRequest(http.MethodGet, "/knowledge/domains/"+dom.ID+"/edit", nil)
		reqEdit.SetPathValue("id", dom.ID)
		wEdit := httptest.NewRecorder()
		handler.EditDomainForm(wEdit, reqEdit)
		if wEdit.Result().StatusCode != http.StatusOK || !strings.Contains(wEdit.Body.String(), "Modifier le Domaine") {
			t.Fatalf("expected domain edit form, got %d", wEdit.Result().StatusCode)
		}
	})

	// 5. Test TOCPage endpoint
	t.Run("TOCPage", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/knowledge/books/"+book.ID+"/toc", nil)
		req.SetPathValue("bookID", book.ID)
		req.Header.Set("HX-Request", "true")

		w := httptest.NewRecorder()
		handler.TOCPage(w, req)

		resp := w.Result()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
		}
		body := w.Body.String()
		if !strings.Contains(body, "Chapitre 1 : Les Gammes") {
			t.Errorf("expected body to contain chapter title, got:\n%s", body)
		}
	})

	// 6. Test CreateBook endpoint (domain_id obligatoire)
	t.Run("CreateBook", func(t *testing.T) {
		// Sans domain_id -> 400 Bad Request
		formNoDom := url.Values{
			"title":   {"Basse Sans Domaine"},
			"summary": {"Doit échouer"},
		}
		reqBad := httptest.NewRequest(http.MethodPost, "/knowledge/books", strings.NewReader(formNoDom.Encode()))
		reqBad.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		wBad := httptest.NewRecorder()
		handler.CreateBook(wBad, reqBad)
		if wBad.Result().StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request without domain_id, got %d", wBad.Result().StatusCode)
		}

		// Avec domain_id -> 303 See Other
		form := url.Values{
			"title":     {"Basse Électrique"},
			"summary":   {"Pratique de la basse"},
			"domain_id": {dom.ID},
		}
		req := httptest.NewRequest(http.MethodPost, "/knowledge/books", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		w := httptest.NewRecorder()
		handler.CreateBook(w, req)

		resp := w.Result()
		if resp.StatusCode != http.StatusSeeOther {
			t.Fatalf("expected 303 See Other, got %d", resp.StatusCode)
		}
		loc := resp.Header.Get("Location")
		if !strings.HasPrefix(loc, "/knowledge/books/") {
			t.Errorf("unexpected location: %s", loc)
		}
	})

	// 7. Test Reorder endpoint (PUT /knowledge/courses/{course_id}/reorder for chapters and pages)
	t.Run("ReorderChaptersAndPages", func(t *testing.T) {
		chap2, err := svc.CreateChapter(ctx, book.ID, "Chapitre 2 : Les Accords")
		if err != nil {
			t.Fatalf("create chapter 2: %v", err)
		}
		page2, err := svc.CreatePage(ctx, chap.ID, "Gamme Majeure", "# Gamme Majeure")
		if err != nil {
			t.Fatalf("create page 2: %v", err)
		}

		// Reorder chapters via PUT /knowledge/courses/{course_id}/reorder with item_ids[]
		chapForm := url.Values{
			"parent_id":  {book.ID},
			"item_ids[]": {chap2.ID, chap.ID},
		}
		reqChap := httptest.NewRequest(http.MethodPut, "/knowledge/courses/"+book.ID+"/reorder", strings.NewReader(chapForm.Encode()))
		reqChap.SetPathValue("course_id", book.ID)
		reqChap.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		reqChap.Header.Set("HX-Request", "true")

		wChap := httptest.NewRecorder()
		handler.Reorder(wChap, reqChap)
		if wChap.Result().StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on chapter reorder, got %d", wChap.Result().StatusCode)
		}
		bodyChap := wChap.Body.String()
		idxChap2 := strings.Index(bodyChap, "Chapitre 2 : Les Accords")
		idxChap1 := strings.Index(bodyChap, "Chapitre 1 : Les Gammes")
		if idxChap2 == -1 || idxChap1 == -1 || idxChap2 > idxChap1 {
			t.Errorf("expected Chapitre 2 before Chapitre 1 in reordered TOC, got:\n%s", bodyChap)
		}

		// Reorder pages inside chap1 via PUT /knowledge/courses/{course_id}/reorder with item_ids[]
		pageForm := url.Values{
			"parent_id":       {chap.ID},
			"item_ids[]":      {page2.ID, page.ID},
			"current_page_id": {page2.ID},
		}
		reqPage := httptest.NewRequest(http.MethodPut, "/knowledge/courses/"+book.ID+"/reorder", strings.NewReader(pageForm.Encode()))
		reqPage.SetPathValue("course_id", book.ID)
		reqPage.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		reqPage.Header.Set("HX-Request", "true")

		wPage := httptest.NewRecorder()
		handler.Reorder(wPage, reqPage)
		if wPage.Result().StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on page reorder, got %d", wPage.Result().StatusCode)
		}
		bodyPage := wPage.Body.String()
		idxPage2 := strings.Index(bodyPage, "Gamme Majeure")
		idxPage1 := strings.Index(bodyPage, "Gamme Pentatonique Avancée")
		if idxPage2 == -1 || idxPage1 == -1 || idxPage2 > idxPage1 {
			t.Errorf("expected Gamme Majeure before Gamme Pentatonique Avancée, got:\n%s", bodyPage)
		}
		if !strings.Contains(bodyPage, `id="reader-pagination"`) {
			t.Errorf("expected OOB reader-pagination update in response")
		}

		// Move page1 up via direction="up"
		moveForm := url.Values{
			"parent_id": {chap.ID},
			"item_id":   {page.ID},
			"direction": {"up"},
		}
		reqMove := httptest.NewRequest(http.MethodPut, "/knowledge/courses/"+book.ID+"/reorder", strings.NewReader(moveForm.Encode()))
		reqMove.SetPathValue("course_id", book.ID)
		reqMove.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		wMove := httptest.NewRecorder()
		handler.Reorder(wMove, reqMove)
		if wMove.Result().StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on page move up, got %d", wMove.Result().StatusCode)
		}
		bodyMove := wMove.Body.String()
		if strings.Index(bodyMove, "Gamme Pentatonique Avancée") > strings.Index(bodyMove, "Gamme Majeure") {
			t.Errorf("expected Gamme Pentatonique Avancée back before Gamme Majeure after move up")
		}
	})

	// 8. Test Domain Title Edit (GET /knowledge/domains/{id}/edit and PUT /knowledge/domains/{id})
	t.Run("DomainTitleEdit", func(t *testing.T) {
		reqEdit := httptest.NewRequest(http.MethodGet, "/knowledge/domains/"+book.ID+"/edit", nil)
		reqEdit.SetPathValue("id", book.ID)
		wEdit := httptest.NewRecorder()
		handler.EditDomainForm(wEdit, reqEdit)
		if wEdit.Result().StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on EditDomainForm, got %d", wEdit.Result().StatusCode)
		}
		if !strings.Contains(wEdit.Body.String(), "Guitare Moderne") {
			t.Errorf("expected edit form to contain current book title, got:\n%s", wEdit.Body.String())
		}

		putForm := url.Values{
			"title": {"Guitare & Improvisation"},
		}
		reqPut := httptest.NewRequest(http.MethodPut, "/knowledge/domains/"+book.ID, strings.NewReader(putForm.Encode()))
		reqPut.SetPathValue("id", book.ID)
		reqPut.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		reqPut.Header.Set("HX-Request", "true")
		wPut := httptest.NewRecorder()
		handler.UpdateDomain(wPut, reqPut)
		if wPut.Result().StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on UpdateDomain, got %d", wPut.Result().StatusCode)
		}
		if !strings.Contains(wPut.Body.String(), "Guitare &amp; Improvisation") && !strings.Contains(wPut.Body.String(), "Guitare & Improvisation") {
			t.Errorf("expected updated header to contain new title, got:\n%s", wPut.Body.String())
		}
	})

	// 9. Test Sub-Chapters Creation and Hierarchical TOC/Reorder
	t.Run("NestedSubChapters", func(t *testing.T) {
		subForm := url.Values{
			"title":   {"Modes Grecs"},
			"book_id": {book.ID},
		}
		reqSub1 := httptest.NewRequest(http.MethodPost, "/knowledge/chapters/"+chap.ID+"/subchapters", strings.NewReader(subForm.Encode()))
		reqSub1.SetPathValue("parentID", chap.ID)
		reqSub1.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		reqSub1.Header.Set("HX-Request", "true")
		wSub1 := httptest.NewRecorder()
		handler.CreateChapter(wSub1, reqSub1)
		if wSub1.Result().StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on CreateChapter (subchapter 1), got %d: %s", wSub1.Result().StatusCode, wSub1.Body.String())
		}

		subForm2 := url.Values{
			"title":   {"Gammes Altérées"},
			"book_id": {book.ID},
		}
		reqSub2 := httptest.NewRequest(http.MethodPost, "/knowledge/chapters/"+chap.ID+"/subchapters", strings.NewReader(subForm2.Encode()))
		reqSub2.SetPathValue("parentID", chap.ID)
		reqSub2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		reqSub2.Header.Set("HX-Request", "true")
		wSub2 := httptest.NewRecorder()
		handler.CreateChapter(wSub2, reqSub2)
		if wSub2.Result().StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on CreateChapter (subchapter 2), got %d", wSub2.Result().StatusCode)
		}

		tocBody := wSub2.Body.String()
		if !strings.Contains(tocBody, "Modes Grecs") || !strings.Contains(tocBody, "Gammes Altérées") {
			t.Errorf("expected TOC tree to contain both sub-chapters, got:\n%s", tocBody)
		}
	})

	// 10. Test Cross-Container Drag & Drop MoveTreeNode (PUT /knowledge/courses/{course_id}/tree/move)
	t.Run("MoveTreeNode", func(t *testing.T) {
		cA, err := svc.CreateChapter(ctx, book.ID, "Chapitre A")
		if err != nil {
			t.Fatalf("create cA: %v", err)
		}
		cB, err := svc.CreateChapter(ctx, book.ID, "Chapitre B")
		if err != nil {
			t.Fatalf("create cB: %v", err)
		}
		pA1, err := svc.CreatePage(ctx, cA.ID, "Page A1", "Contenu A1")
		if err != nil {
			t.Fatalf("create pA1: %v", err)
		}

		// Move cB inside cA (make cB a sub-chapter of cA) via form payload
		moveChapForm := url.Values{
			"moved_item_id":         {cB.ID},
			"item_type":             {"CHAPTER"},
			"new_parent_id":         {cA.ID},
			"ordered_sibling_ids[]": {cB.ID},
		}
		reqMoveChap := httptest.NewRequest(http.MethodPut, "/knowledge/courses/"+book.ID+"/tree/move", strings.NewReader(moveChapForm.Encode()))
		reqMoveChap.SetPathValue("course_id", book.ID)
		reqMoveChap.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		wMoveChap := httptest.NewRecorder()
		handler.MoveTreeNode(wMoveChap, reqMoveChap)
		if wMoveChap.Result().StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on MoveTreeNode chapter, got %d: %s", wMoveChap.Result().StatusCode, wMoveChap.Body.String())
		}
		if !strings.Contains(wMoveChap.Body.String(), `id="course-toc-tree"`) {
			t.Errorf("expected response to contain #course-toc-tree")
		}

		// Verify cycle prevention returns 400 Bad Request (moving cA into its child cB)
		cyclePayload := fmt.Sprintf(`{"moved_item_id":%q,"item_type":"CHAPTER","new_parent_id":%q,"ordered_sibling_ids":[%q]}`, cA.ID, cB.ID, cA.ID)
		reqCycle := httptest.NewRequest(http.MethodPut, "/knowledge/courses/"+book.ID+"/tree/move", strings.NewReader(cyclePayload))
		reqCycle.SetPathValue("course_id", book.ID)
		reqCycle.Header.Set("Content-Type", "application/json")
		wCycle := httptest.NewRecorder()
		handler.MoveTreeNode(wCycle, reqCycle)
		if wCycle.Result().StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request on cycle move, got %d", wCycle.Result().StatusCode)
		}

		// Move page pA1 from cA into cB via JSON payload
		movePagePayload := fmt.Sprintf(`{"moved_item_id":%q,"item_type":"PAGE","new_parent_id":%q,"ordered_sibling_ids":[%q]}`, pA1.ID, cB.ID, pA1.ID)
		reqMovePage := httptest.NewRequest(http.MethodPut, "/knowledge/courses/"+book.ID+"/tree/move", strings.NewReader(movePagePayload))
		reqMovePage.SetPathValue("course_id", book.ID)
		reqMovePage.Header.Set("Content-Type", "application/json")
		wMovePage := httptest.NewRecorder()
		handler.MoveTreeNode(wMovePage, reqMovePage)
		if wMovePage.Result().StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on MoveTreeNode page, got %d: %s", wMovePage.Result().StatusCode, wMovePage.Body.String())
		}
	})
}
