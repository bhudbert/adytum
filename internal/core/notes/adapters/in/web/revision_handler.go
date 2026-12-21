package web

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	knowledgeapp "adytum/internal/core/notes/application"
	knowledgedomain "adytum/internal/core/notes/domain"
	"adytum/internal/view"
)

type RevisionPageData struct {
	Title        string
	Page         string
	BookID       string
	BookTitle    string
	DomainName   string
	AllBooks     []any
	Subjects     []knowledgedomain.RevisionSubject
	Subject      knowledgedomain.RevisionSubject
	Cards        []knowledgedomain.RevisionCard
	Card         knowledgedomain.RevisionCard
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

type RevisionHandler struct {
	revisions *knowledgeapp.RevisionService
	renderer  *view.Renderer
}

func NewRevisionHandler(
	revisions *knowledgeapp.RevisionService,
	renderer *view.Renderer,
) *RevisionHandler {
	return &RevisionHandler{
		revisions: revisions,
		renderer:  renderer,
	}
}

// Hub affiche la grille de sélection des sujets
func (h *RevisionHandler) Hub(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	subjects, err := h.revisions.ListSubjects(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "revision hub: list subjects", "error", err)
		http.Error(w, "impossible de charger les sujets de révision", http.StatusInternalServerError)
		return
	}

	data := RevisionPageData{
		Title:    "Sujets de Révision | Adytum",
		Page:     "revision-hub",
		Subjects: subjects,
	}

	if r.Header.Get("HX-Request") == "true" && r.URL.Query().Get("partial") == "true" {
		_ = h.renderer.Render(w, "revision-hub", data)
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(ctx, "revision hub: render home", "error", err)
		http.Error(w, "erreur de rendu", http.StatusInternalServerError)
	}
}

// NewSubjectForm affiche le formulaire de création de sujet
func (h *RevisionHandler) NewSubjectForm(w http.ResponseWriter, r *http.Request) {
	data := RevisionPageData{
		Title: "Nouveau Sujet de Révision | Adytum",
		Page:  "subject-manage",
		Subject: knowledgedomain.RevisionSubject{
			Color: "#4f46e5",
		},
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(r.Context(), "revision new subject: render", "error", err)
		http.Error(w, "erreur de rendu", http.StatusInternalServerError)
	}
}

// CreateSubject traite la création d'un sujet
func (h *RevisionHandler) CreateSubject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if err := r.ParseForm(); err != nil {
		http.Error(w, "données invalides", http.StatusBadRequest)
		return
	}

	subj := knowledgedomain.RevisionSubject{
		Title:       strings.TrimSpace(r.FormValue("title")),
		Description: strings.TrimSpace(r.FormValue("description")),
		Color:       strings.TrimSpace(r.FormValue("color")),
	}

	_, err := h.revisions.CreateSubject(ctx, subj)
	if err != nil {
		slog.ErrorContext(ctx, "revision create subject", "error", err)
		data := RevisionPageData{
			Title:        "Nouveau Sujet de Révision | Adytum",
			Page:         "subject-manage",
			Subject:      subj,
			ErrorMessage: err.Error(),
		}
		_ = h.renderer.Render(w, "home", data)
		return
	}

	http.Redirect(w, r, "/knowledge/revisions", http.StatusSeeOther)
}

// EditSubjectForm affiche le formulaire d'édition de sujet
func (h *RevisionHandler) EditSubjectForm(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}

	subj, err := h.revisions.GetSubject(ctx, id)
	if err != nil {
		slog.ErrorContext(ctx, "revision edit subject: not found", "error", err)
		http.NotFound(w, r)
		return
	}

	data := RevisionPageData{
		Title:   "Modifier le Sujet | Adytum",
		Page:    "subject-manage",
		Subject: subj,
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(ctx, "revision edit subject: render", "error", err)
		http.Error(w, "erreur de rendu", http.StatusInternalServerError)
	}
}

// UpdateSubject traite la mise à jour d'un sujet
func (h *RevisionHandler) UpdateSubject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "données invalides", http.StatusBadRequest)
		return
	}

	subj := knowledgedomain.RevisionSubject{
		ID:          id,
		Title:       strings.TrimSpace(r.FormValue("title")),
		Description: strings.TrimSpace(r.FormValue("description")),
		Color:       strings.TrimSpace(r.FormValue("color")),
	}

	_, err = h.revisions.UpdateSubject(ctx, subj)
	if err != nil {
		slog.ErrorContext(ctx, "revision update subject", "error", err)
		data := RevisionPageData{
			Title:        "Modifier le Sujet | Adytum",
			Page:         "subject-manage",
			Subject:      subj,
			ErrorMessage: err.Error(),
		}
		_ = h.renderer.Render(w, "home", data)
		return
	}

	http.Redirect(w, r, "/knowledge/revisions", http.StatusSeeOther)
}

// DeleteSubject supprime un sujet et ses fiches
func (h *RevisionHandler) DeleteSubject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}

	if err := h.revisions.DeleteSubject(ctx, id); err != nil {
		slog.ErrorContext(ctx, "revision delete subject", "error", err)
		http.Error(w, "impossible de supprimer", http.StatusInternalServerError)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		subjects, _ := h.revisions.ListSubjects(ctx)
		data := RevisionPageData{
			Subjects: subjects,
		}
		_ = h.renderer.Render(w, "revision-hub", data)
		return
	}

	http.Redirect(w, r, "/knowledge/revisions", http.StatusSeeOther)
}

// ManageCards affiche les fiches d'un sujet avec le formulaire d'ajout
func (h *RevisionHandler) ManageCards(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	subjectID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}

	subj, err := h.revisions.GetSubject(ctx, subjectID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	cards, err := h.revisions.ListCardsBySubject(ctx, subjectID)
	if err != nil {
		slog.ErrorContext(ctx, "revision manage cards: list", "error", err)
		http.Error(w, "impossible de charger les fiches", http.StatusInternalServerError)
		return
	}

	data := RevisionPageData{
		Title:   "Fiches : " + subj.Title + " | Adytum",
		Page:    "card-manage",
		Subject: subj,
		Cards:   cards,
		Card: knowledgedomain.RevisionCard{
			SubjectID: subjectID,
			Format:    knowledgedomain.CardFormatTwoSteps,
		},
	}

	if r.Header.Get("HX-Request") == "true" && r.URL.Query().Get("partial") == "true" {
		_ = h.renderer.Render(w, "card-manage", data)
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(ctx, "revision manage cards: render", "error", err)
		http.Error(w, "erreur de rendu", http.StatusInternalServerError)
	}
}

// CreateCard traite l'ajout d'une carte à un sujet
func (h *RevisionHandler) CreateCard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	subjectID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "données invalides", http.StatusBadRequest)
		return
	}

	formatStr := r.FormValue("format")
	if formatStr != string(knowledgedomain.CardFormatThreeSteps) {
		formatStr = string(knowledgedomain.CardFormatTwoSteps)
	}

	card := knowledgedomain.RevisionCard{
		SubjectID:    subjectID,
		Title:        strings.TrimSpace(r.FormValue("title")),
		Format:       knowledgedomain.CardFormat(formatStr),
		Step1Content: strings.TrimSpace(r.FormValue("step1_content")),
		Step2Content: strings.TrimSpace(r.FormValue("step2_content")),
	}

	_, err = h.revisions.CreateCard(ctx, card)
	if err != nil {
		slog.ErrorContext(ctx, "revision create card", "error", err)
		subj, _ := h.revisions.GetSubject(ctx, subjectID)
		cards, _ := h.revisions.ListCardsBySubject(ctx, subjectID)
		data := RevisionPageData{
			Title:        "Fiches : " + subj.Title + " | Adytum",
			Page:         "card-manage",
			Subject:      subj,
			Cards:        cards,
			Card:         card,
			ErrorMessage: err.Error(),
		}
		_ = h.renderer.Render(w, "home", data)
		return
	}

	http.Redirect(w, r, "/knowledge/revisions/subjects/"+strconv.FormatInt(subjectID, 10)+"/cards", http.StatusSeeOther)
}

// EditCardForm affiche le formulaire d'édition d'une carte
func (h *RevisionHandler) EditCardForm(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cardID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}

	card, err := h.revisions.GetCard(ctx, cardID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	subj, err := h.revisions.GetSubject(ctx, card.SubjectID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	cards, _ := h.revisions.ListCardsBySubject(ctx, card.SubjectID)

	data := RevisionPageData{
		Title:   "Modifier Fiche : " + card.Title + " | Adytum",
		Page:    "card-manage",
		Subject: subj,
		Cards:   cards,
		Card:    card,
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(ctx, "revision edit card: render", "error", err)
		http.Error(w, "erreur de rendu", http.StatusInternalServerError)
	}
}

// UpdateCard traite la mise à jour d'une carte
func (h *RevisionHandler) UpdateCard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cardID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "données invalides", http.StatusBadRequest)
		return
	}

	existingCard, err := h.revisions.GetCard(ctx, cardID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	formatStr := r.FormValue("format")
	if formatStr != string(knowledgedomain.CardFormatThreeSteps) {
		formatStr = string(knowledgedomain.CardFormatTwoSteps)
	}

	card := knowledgedomain.RevisionCard{
		ID:           cardID,
		SubjectID:    existingCard.SubjectID,
		Title:        strings.TrimSpace(r.FormValue("title")),
		Format:       knowledgedomain.CardFormat(formatStr),
		Step1Content: strings.TrimSpace(r.FormValue("step1_content")),
		Step2Content: strings.TrimSpace(r.FormValue("step2_content")),
	}

	_, err = h.revisions.UpdateCard(ctx, card)
	if err != nil {
		slog.ErrorContext(ctx, "revision update card", "error", err)
		subj, _ := h.revisions.GetSubject(ctx, existingCard.SubjectID)
		cards, _ := h.revisions.ListCardsBySubject(ctx, existingCard.SubjectID)
		data := RevisionPageData{
			Title:        "Modifier Fiche | Adytum",
			Page:         "card-manage",
			Subject:      subj,
			Cards:        cards,
			Card:         card,
			ErrorMessage: err.Error(),
		}
		_ = h.renderer.Render(w, "home", data)
		return
	}

	http.Redirect(w, r, "/knowledge/revisions/subjects/"+strconv.FormatInt(existingCard.SubjectID, 10)+"/cards", http.StatusSeeOther)
}

// DeleteCard supprime une fiche
func (h *RevisionHandler) DeleteCard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cardID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "id invalide", http.StatusBadRequest)
		return
	}

	card, err := h.revisions.GetCard(ctx, cardID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if err := h.revisions.DeleteCard(ctx, cardID); err != nil {
		slog.ErrorContext(ctx, "revision delete card", "error", err)
		http.Error(w, "impossible de supprimer", http.StatusInternalServerError)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		subj, _ := h.revisions.GetSubject(ctx, card.SubjectID)
		cards, _ := h.revisions.ListCardsBySubject(ctx, card.SubjectID)
		data := RevisionPageData{
			Subject: subj,
			Cards:   cards,
		}
		_ = h.renderer.Render(w, "card-manage", data)
		return
	}

	http.Redirect(w, r, "/knowledge/revisions/subjects/"+strconv.FormatInt(card.SubjectID, 10)+"/cards", http.StatusSeeOther)
}

// Play lance la session de révision sur le sujet sélectionné
func (h *RevisionHandler) Play(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	subjectID, err := strconv.ParseInt(r.URL.Query().Get("subject_id"), 10, 64)
	if err != nil || subjectID <= 0 {
		// Pas de sujet spécifié -> Rediriger vers le Hub
		http.Redirect(w, r, "/knowledge/revisions", http.StatusSeeOther)
		return
	}

	subj, deck, err := h.revisions.GetRevisionDeckBySubject(ctx, subjectID)
	if err != nil {
		slog.ErrorContext(ctx, "revision play: get deck", "error", err)
		http.Error(w, "sujet de révision introuvable", http.StatusNotFound)
		return
	}

	total := len(deck)
	data := RevisionPageData{
		Title:       "Révision : " + subj.Title + " | Adytum",
		Page:        "revision-player",
		Subject:     subj,
		Cards:       deck,
		TotalCards:  total,
		DeckIndex:   0,
		CurrentStep: 0,
	}

	if total > 0 {
		data.Card = deck[0]
		data.NextDeckIndex = 0
		data.NextStep = 1
		data.ProgressPct = 0
	} else {
		data.IsFinished = true
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(ctx, "revision play: render", "error", err)
		http.Error(w, "erreur de rendu", http.StatusInternalServerError)
	}
}

// Step gère la transition interactive pas à pas
func (h *RevisionHandler) Step(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	subjectID, err := strconv.ParseInt(r.URL.Query().Get("subject_id"), 10, 64)
	if err != nil || subjectID <= 0 {
		http.Error(w, "sujet manquant", http.StatusBadRequest)
		return
	}

	deckIndex, _ := strconv.Atoi(r.URL.Query().Get("deck_index"))
	step, _ := strconv.Atoi(r.URL.Query().Get("step"))

	subj, deck, err := h.revisions.GetRevisionDeckBySubject(ctx, subjectID)
	if err != nil || len(deck) == 0 {
		http.Error(w, "paquet indisponible", http.StatusInternalServerError)
		return
	}

	total := len(deck)
	data := RevisionPageData{
		Subject:    subj,
		TotalCards: total,
	}

	if deckIndex >= total {
		// Session terminée
		data.IsFinished = true
		data.ProgressPct = 100
		if err := h.renderer.Render(w, "card-step", data); err != nil {
			slog.ErrorContext(ctx, "revision step: render finished", "error", err)
		}
		return
	}

	card := deck[deckIndex]
	data.Card = card
	data.DeckIndex = deckIndex
	data.CurrentStep = step

	if total > 0 {
		data.ProgressPct = int(float64(deckIndex) / float64(total) * 100)
	}

	switch step {
	case 0:
		data.NextDeckIndex = deckIndex
		data.NextStep = 1
	case 1:
		if card.Format == knowledgedomain.CardFormatThreeSteps {
			data.NextDeckIndex = deckIndex
			data.NextStep = 2
		} else {
			data.NextDeckIndex = deckIndex + 1
			data.NextStep = 0
		}
	case 2:
		data.NextDeckIndex = deckIndex + 1
		data.NextStep = 0
	default:
		data.NextDeckIndex = deckIndex + 1
		data.NextStep = 0
	}

	if err := h.renderer.Render(w, "card-step", data); err != nil {
		slog.ErrorContext(ctx, "revision step: render", "error", err)
		http.Error(w, "erreur de rendu", http.StatusInternalServerError)
	}
}
