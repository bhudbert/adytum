package web

import (
	"net/http"
	"strconv"
	"strings"

	knowledgedomain "adytum/internal/core/knowledge/domain"
	notesdomain "adytum/internal/core/notes/domain"
)

type BookRevisionPageData struct {
	Title        string
	Page         string
	BookID       string
	BookTitle    string
	DomainName   string
	Book         knowledgedomain.KnowledgeEntry
	AllBooks     []knowledgedomain.KnowledgeEntry
	Subject      notesdomain.RevisionSubject // populated with Book title/color for shared template compatibility
	Cards        []notesdomain.RevisionCard
	Card         notesdomain.RevisionCard
	ErrorMessage string

	// Lecteur interactif
	DeckIndex     int
	TotalCards    int
	CurrentStep   int
	IsFinished    bool
	NextDeckIndex int
	NextStep      int
	ProgressPct   int
}

func (h *Handler) bookToDisplaySubject(book knowledgedomain.KnowledgeEntry) notesdomain.RevisionSubject {
	color := book.DomainColor
	if color == "" {
		color = "#4f46e5"
	}
	return notesdomain.RevisionSubject{
		Title: book.Title,
		Color: color,
	}
}

func (h *Handler) countBookCards(r *http.Request, bookID string) int {
	if h.revisions == nil || bookID == "" {
		return 0
	}
	c, _ := h.revisions.CountCardsByBook(r.Context(), bookID)
	return c
}

// BookRevisionsPage renders the flashcard manager for a specific manual (GET /knowledge/books/{bookID}/revisions).
func (h *Handler) BookRevisionsPage(w http.ResponseWriter, r *http.Request) {
	if h.revisions == nil {
		http.Error(w, "revision service unavailable", http.StatusServiceUnavailable)
		return
	}
	ctx := r.Context()
	bookID := strings.TrimSpace(r.PathValue("bookID"))
	book, err := h.knowledge.GetEntry(ctx, bookID)
	if err != nil {
		http.Error(w, "manuel introuvable", http.StatusNotFound)
		return
	}

	cards, err := h.revisions.ListCardsByBook(ctx, bookID)
	if err != nil {
		http.Error(w, "erreur chargement fiches: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := BookRevisionPageData{
		Title:      "Fiches de révision - " + book.Title,
		Page:       "knowledge-book-revisions",
		BookID:     book.ID,
		BookTitle:  book.Title,
		DomainName: book.DomainName,
		Book:       *book,
		Subject: h.bookToDisplaySubject(*book),
		Cards:   cards,
		Card:    notesdomain.RevisionCard{BookID: &book.ID, Format: notesdomain.CardFormatTwoSteps},
	}

	if r.Header.Get("HX-Request") == "true" {
		if err := h.renderer.Render(w, "card-manage", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if err := h.renderer.Render(w, "home", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// CreateBookRevisionCard handles POST /knowledge/books/{bookID}/revisions/cards.
func (h *Handler) CreateBookRevisionCard(w http.ResponseWriter, r *http.Request) {
	if h.revisions == nil {
		http.Error(w, "revision service unavailable", http.StatusServiceUnavailable)
		return
	}
	ctx := r.Context()
	bookID := strings.TrimSpace(r.PathValue("bookID"))
	book, err := h.knowledge.GetEntry(ctx, bookID)
	if err != nil {
		http.Error(w, "manuel introuvable", http.StatusNotFound)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "formulaire invalide", http.StatusBadRequest)
		return
	}

	format := notesdomain.CardFormat(strings.TrimSpace(r.FormValue("format")))
	if format == "" {
		format = notesdomain.CardFormatTwoSteps
	}
	card := notesdomain.RevisionCard{
		BookID:       &book.ID,
		Title:        strings.TrimSpace(r.FormValue("title")),
		Format:       format,
		Step1Content: strings.TrimSpace(r.FormValue("step1_content")),
		Step2Content: strings.TrimSpace(r.FormValue("step2_content")),
	}

	if _, err := h.revisions.CreateCard(ctx, card); err != nil {
		cards, _ := h.revisions.ListCardsByBook(ctx, bookID)
		data := BookRevisionPageData{
			Title:        "Fiches de révision - " + book.Title,
			Page:         "knowledge-book-revisions",
			BookID:       book.ID,
			BookTitle:    book.Title,
			DomainName:   book.DomainName,
			Book:         *book,
			Subject:      h.bookToDisplaySubject(*book),
			Cards:        cards,
			Card:         card,
			ErrorMessage: err.Error(),
		}
		w.WriteHeader(http.StatusBadRequest)
		_ = h.renderer.Render(w, "home", data)
		return
	}

	http.Redirect(w, r, "/knowledge/books/"+bookID+"/revisions", http.StatusSeeOther)
}

// EditBookRevisionCardForm handles GET /knowledge/books/{bookID}/revisions/cards/{id}/edit.
func (h *Handler) EditBookRevisionCardForm(w http.ResponseWriter, r *http.Request) {
	if h.revisions == nil {
		http.Error(w, "revision service unavailable", http.StatusServiceUnavailable)
		return
	}
	ctx := r.Context()
	bookID := strings.TrimSpace(r.PathValue("bookID"))
	cardID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || cardID <= 0 {
		http.Error(w, "identifiant fiche invalide", http.StatusBadRequest)
		return
	}
	book, err := h.knowledge.GetEntry(ctx, bookID)
	if err != nil {
		http.Error(w, "manuel introuvable", http.StatusNotFound)
		return
	}
	card, err := h.revisions.GetCard(ctx, cardID)
	if err != nil {
		http.Error(w, "fiche introuvable", http.StatusNotFound)
		return
	}
	cards, _ := h.revisions.ListCardsByBook(ctx, bookID)
	allBooks, _ := h.knowledge.ListAllBooks(ctx)

	data := BookRevisionPageData{
		Title:      "Modifier fiche - " + book.Title,
		Page:       "knowledge-book-revisions",
		BookID:     book.ID,
		BookTitle:  book.Title,
		DomainName: book.DomainName,
		Book:       *book,
		AllBooks:   allBooks,
		Subject:    h.bookToDisplaySubject(*book),
		Cards:      cards,
		Card:       card,
	}
	if err := h.renderer.Render(w, "home", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// UpdateBookRevisionCard handles POST /knowledge/books/{bookID}/revisions/cards/{id}/update.
func (h *Handler) UpdateBookRevisionCard(w http.ResponseWriter, r *http.Request) {
	if h.revisions == nil {
		http.Error(w, "revision service unavailable", http.StatusServiceUnavailable)
		return
	}
	ctx := r.Context()
	bookID := strings.TrimSpace(r.PathValue("bookID"))
	cardID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || cardID <= 0 {
		http.Error(w, "identifiant fiche invalide", http.StatusBadRequest)
		return
	}
	book, err := h.knowledge.GetEntry(ctx, bookID)
	if err != nil {
		http.Error(w, "manuel introuvable", http.StatusNotFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "formulaire invalide", http.StatusBadRequest)
		return
	}

	targetBookID := strings.TrimSpace(r.FormValue("target_book_id"))
	if targetBookID == "" {
		targetBookID = book.ID
	} else if targetBookID != book.ID {
		if _, err := h.knowledge.GetEntry(ctx, targetBookID); err != nil {
			targetBookID = book.ID
		}
	}

	format := notesdomain.CardFormat(strings.TrimSpace(r.FormValue("format")))
	if format == "" {
		format = notesdomain.CardFormatTwoSteps
	}
	card := notesdomain.RevisionCard{
		ID:           cardID,
		BookID:       &targetBookID,
		Title:        strings.TrimSpace(r.FormValue("title")),
		Format:       format,
		Step1Content: strings.TrimSpace(r.FormValue("step1_content")),
		Step2Content: strings.TrimSpace(r.FormValue("step2_content")),
	}
	if _, err := h.revisions.UpdateCard(ctx, card); err != nil {
		cards, _ := h.revisions.ListCardsByBook(ctx, bookID)
		allBooks, _ := h.knowledge.ListAllBooks(ctx)
		data := BookRevisionPageData{
			Title:        "Modifier fiche - " + book.Title,
			Page:         "knowledge-book-revisions",
			BookID:       book.ID,
			BookTitle:    book.Title,
			DomainName:   book.DomainName,
			Book:         *book,
			AllBooks:     allBooks,
			Subject:      h.bookToDisplaySubject(*book),
			Cards:        cards,
			Card:         card,
			ErrorMessage: err.Error(),
		}
		w.WriteHeader(http.StatusBadRequest)
		_ = h.renderer.Render(w, "home", data)
		return
	}

	http.Redirect(w, r, "/knowledge/books/"+targetBookID+"/revisions", http.StatusSeeOther)
}

// DeleteBookRevisionCard handles DELETE /knowledge/books/{bookID}/revisions/cards/{id}.
func (h *Handler) DeleteBookRevisionCard(w http.ResponseWriter, r *http.Request) {
	if h.revisions == nil {
		http.Error(w, "revision service unavailable", http.StatusServiceUnavailable)
		return
	}
	ctx := r.Context()
	bookID := strings.TrimSpace(r.PathValue("bookID"))
	cardID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || cardID <= 0 {
		http.Error(w, "identifiant fiche invalide", http.StatusBadRequest)
		return
	}
	if err := h.revisions.DeleteCard(ctx, cardID); err != nil {
		http.Error(w, "erreur suppression fiche", http.StatusNotFound)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		h.BookRevisionsPage(w, r)
		return
	}
	http.Redirect(w, r, "/knowledge/books/"+bookID+"/revisions", http.StatusSeeOther)
}

// PlayBookRevisions starts an interactive study session for a book (GET /knowledge/books/{bookID}/revisions/play).
func (h *Handler) PlayBookRevisions(w http.ResponseWriter, r *http.Request) {
	if h.revisions == nil {
		http.Error(w, "revision service unavailable", http.StatusServiceUnavailable)
		return
	}
	ctx := r.Context()
	bookID := strings.TrimSpace(r.PathValue("bookID"))
	book, err := h.knowledge.GetEntry(ctx, bookID)
	if err != nil {
		http.Error(w, "manuel introuvable", http.StatusNotFound)
		return
	}

	cards, err := h.revisions.GetRevisionDeckByBook(ctx, bookID)
	if err != nil || len(cards) == 0 {
		http.Redirect(w, r, "/knowledge/books/"+bookID+"/revisions", http.StatusSeeOther)
		return
	}

	data := buildBookStepData(*book, h.bookToDisplaySubject(*book), cards, 0, 0)
	data.Title = "Révision : " + book.Title
	data.Page = "knowledge-book-revisions-play"

	if err := h.renderer.Render(w, "home", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// StepBookRevisions advances the study session via HTMX (GET /knowledge/books/{bookID}/revisions/step).
func (h *Handler) StepBookRevisions(w http.ResponseWriter, r *http.Request) {
	if h.revisions == nil {
		http.Error(w, "revision service unavailable", http.StatusServiceUnavailable)
		return
	}
	ctx := r.Context()
	bookID := strings.TrimSpace(r.PathValue("bookID"))
	book, err := h.knowledge.GetEntry(ctx, bookID)
	if err != nil {
		http.Error(w, "manuel introuvable", http.StatusNotFound)
		return
	}

	cards, err := h.revisions.GetRevisionDeckByBook(ctx, bookID)
	if err != nil || len(cards) == 0 {
		http.Error(w, "aucune fiche disponible", http.StatusNotFound)
		return
	}

	deckIdx, _ := strconv.Atoi(r.URL.Query().Get("deck_index"))
	step, _ := strconv.Atoi(r.URL.Query().Get("step"))
	if deckIdx < 0 {
		deckIdx = 0
	}
	if step < 0 {
		step = 0
	}

	data := buildBookStepData(*book, h.bookToDisplaySubject(*book), cards, deckIdx, step)
	if err := h.renderer.Render(w, "card-step", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func buildBookStepData(book knowledgedomain.KnowledgeEntry, subj notesdomain.RevisionSubject, cards []notesdomain.RevisionCard, deckIdx, step int) BookRevisionPageData {
	total := len(cards)
	data := BookRevisionPageData{
		BookID:      book.ID,
		BookTitle:   book.Title,
		DomainName:  book.DomainName,
		Book:        book,
		Subject:     subj,
		TotalCards:  total,
		DeckIndex:   deckIdx,
		CurrentStep: step,
	}

	if deckIdx >= total {
		data.IsFinished = true
		data.ProgressPct = 100
		return data
	}

	card := cards[deckIdx]
	data.Card = card
	maxStep := 1
	if card.Format == notesdomain.CardFormatThreeSteps {
		maxStep = 2
	}

	if step < maxStep {
		data.NextDeckIndex = deckIdx
		data.NextStep = step + 1
	} else {
		data.NextDeckIndex = deckIdx + 1
		data.NextStep = 0
	}

	if total > 0 {
		data.ProgressPct = (deckIdx * 100) / total
		if data.ProgressPct == 0 && step > 0 {
			data.ProgressPct = 5
		}
	}
	return data
}
