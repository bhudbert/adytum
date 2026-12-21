package web

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	contactsapp "adytum/internal/shared/contacts/application"
	contactsdomain "adytum/internal/shared/contacts/domain"
	identitydomain "adytum/internal/shared/identity/domain"
	"adytum/internal/view"
)

type organizationService interface {
	List(ctx context.Context) ([]identitydomain.Organization, error)
}

type organizationSelectService interface {
	ListOrganizationsForSelect(ctx context.Context) ([]identitydomain.Organization, error)
}

type pageData struct {
	Title                  string
	Page                   string
	Persons                []contactsdomain.Person
	Person                 contactsdomain.Person
	Affiliations           []contactsdomain.PersonAffiliation
	Organizations          []identitydomain.Organization
	Organization           identitydomain.Organization
	SelectedOrganizationID string
	RenderOOB              bool
	Error                  string
}

type Handler struct {
	persons  *contactsapp.PersonService
	orgs     organizationService
	renderer *view.Renderer
}

func NewHandler(persons *contactsapp.PersonService, orgs organizationService, renderer *view.Renderer) *Handler {
	return &Handler{persons: persons, orgs: orgs, renderer: renderer}
}

func (h *Handler) listOrganizations(ctx context.Context) []identitydomain.Organization {
	if selector, ok := h.orgs.(organizationSelectService); ok {
		orgs, err := selector.ListOrganizationsForSelect(ctx)
		if err == nil {
			return orgs
		}
		slog.WarnContext(ctx, "listOrganizations: list organizations for select", "error", err)
	}
	if h.orgs != nil {
		orgs, err := h.orgs.List(ctx)
		if err == nil {
			return orgs
		}
		slog.WarnContext(ctx, "listOrganizations: list organizations", "error", err)
	}
	return nil
}

// --- Personnes ---

func (h *Handler) PersonsPage(w http.ResponseWriter, r *http.Request) {
	orgID := strings.TrimSpace(r.URL.Query().Get("organization_id"))
	var persons []contactsdomain.Person
	var err error
	if orgID != "" {
		persons, err = h.persons.ListByOrganization(r.Context(), orgID)
	} else {
		persons, err = h.persons.List(r.Context())
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "personsPage: list persons", "error", err)
		http.Error(w, "unable to load persons", http.StatusInternalServerError)
		return
	}

	orgs := h.listOrganizations(r.Context())

	data := pageData{
		Title:                  "Adytum",
		Page:                   "persons",
		Persons:                persons,
		Organizations:          orgs,
		SelectedOrganizationID: orgID,
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "person-list", data); err != nil {
			slog.ErrorContext(r.Context(), "personsPage: render partial", "error", err)
			http.Error(w, "unable to render person list", http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(r.Context(), "personsPage: render", "error", err)
		http.Error(w, "unable to render persons page", http.StatusInternalServerError)
	}
}

func (h *Handler) PersonNewPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "persons-new"}); err != nil {
		slog.ErrorContext(r.Context(), "personNewPage: render", "error", err)
		http.Error(w, "unable to render person form", http.StatusInternalServerError)
	}
}

func (h *Handler) PersonEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid person identifier", http.StatusBadRequest)
		return
	}
	person, err := h.persons.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load person", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "persons-edit", Person: person}); err != nil {
		http.Error(w, "unable to render person form", http.StatusInternalServerError)
	}
}

func (h *Handler) CreatePerson(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "createPerson: parse form", "error", err)
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	var birthDate time.Time
	if rawDate := strings.TrimSpace(r.FormValue("birth_date")); rawDate != "" {
		parsed, err := time.Parse("2006-01-02", rawDate)
		if err != nil {
			slog.WarnContext(r.Context(), "createPerson: parse birth_date", "value", rawDate, "error", err)
			http.Error(w, "invalid birth date", http.StatusBadRequest)
			return
		}
		birthDate = parsed
	}

	_, err := h.persons.Create(r.Context(), contactsdomain.Person{
		FirstName:        r.FormValue("first_name"),
		LastName:         r.FormValue("last_name"),
		NickName:         r.FormValue("nick_name"),
		BirthDate:        birthDate,
		Email:            r.FormValue("email"),
		Tel:              r.FormValue("tel"),
		AdressFirstLine:  r.FormValue("adress_first_line"),
		AdressSecondLine: r.FormValue("adress_second_line"),
		ZipCode:          r.FormValue("zip_code"),
		City:             r.FormValue("city"),
		Country:          r.FormValue("country"),
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "createPerson: create", "error", err)
		http.Error(w, "unable to create person", http.StatusUnprocessableEntity)
		return
	}

	http.Redirect(w, r, "/persons", http.StatusSeeOther)
}

func (h *Handler) UpdatePerson(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid person identifier", http.StatusBadRequest)
		return
	}

	if isJSONRequest(r) {
		var input contactsdomain.Person
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "invalid JSON payload", http.StatusBadRequest)
			return
		}
		input.ID = id
		updated, err := h.persons.Update(r.Context(), input)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "unable to update person", http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusOK, updated)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	var birthDate time.Time
	if rawDate := strings.TrimSpace(r.FormValue("birth_date")); rawDate != "" {
		parsed, err := time.Parse("2006-01-02", rawDate)
		if err != nil {
			http.Error(w, "invalid birth date", http.StatusBadRequest)
			return
		}
		birthDate = parsed
	}

	existing, err := h.persons.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load person", http.StatusInternalServerError)
		return
	}

	_, err = h.persons.Update(r.Context(), contactsdomain.Person{
		ID:               id,
		OrganizationID:   existing.OrganizationID,
		FirstName:        r.FormValue("first_name"),
		LastName:         r.FormValue("last_name"),
		NickName:         r.FormValue("nick_name"),
		BirthDate:        birthDate,
		Email:            r.FormValue("email"),
		Tel:              r.FormValue("tel"),
		AdressFirstLine:  r.FormValue("adress_first_line"),
		AdressSecondLine: r.FormValue("adress_second_line"),
		ZipCode:          r.FormValue("zip_code"),
		City:             r.FormValue("city"),
		Country:          r.FormValue("country"),
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to update person", http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/persons", http.StatusSeeOther)
}

func (h *Handler) DeletePerson(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid person identifier", http.StatusBadRequest)
		return
	}

	if err := h.persons.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to delete person", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		orgID := strings.TrimSpace(r.URL.Query().Get("organization_id"))
		if orgID == "" {
			orgID = strings.TrimSpace(r.FormValue("organization_id"))
		}
		var persons []contactsdomain.Person
		var err error
		if orgID != "" {
			persons, err = h.persons.ListByOrganization(r.Context(), orgID)
		} else {
			persons, err = h.persons.List(r.Context())
		}
		if err != nil {
			http.Error(w, "unable to reload persons", http.StatusInternalServerError)
			return
		}
		orgs := h.listOrganizations(r.Context())
		if err := h.renderer.Render(w, "person-list", pageData{Persons: persons, Organizations: orgs, SelectedOrganizationID: orgID}); err != nil {
			http.Error(w, "unable to render person list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/persons", http.StatusSeeOther)
}

func (h *Handler) PersonDetailPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid person identifier", http.StatusBadRequest)
		return
	}

	person, err := h.persons.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "personDetailPage: find person", "error", err)
		http.Error(w, "unable to load person", http.StatusInternalServerError)
		return
	}

	affiliations, err := h.persons.GetAffiliationsByPerson(r.Context(), id)
	if err != nil {
		slog.WarnContext(r.Context(), "personDetailPage: get affiliations", "error", err)
	}

	orgs := h.listOrganizations(r.Context())

	if isJSONRequest(r) {
		writeJSON(w, http.StatusOK, struct {
			Person       contactsdomain.Person               `json:"person"`
			Affiliations []contactsdomain.PersonAffiliation `json:"affiliations"`
		}{
			Person:       person,
			Affiliations: affiliations,
		})
		return
	}

	data := pageData{
		Title:         "Adytum - " + person.FirstName + " " + person.LastName,
		Page:          "person-detail",
		Person:        person,
		Affiliations:  affiliations,
		Organizations: orgs,
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(r.Context(), "personDetailPage: render", "error", err)
		http.Error(w, "unable to render person detail page", http.StatusInternalServerError)
	}
}

func (h *Handler) PersonAffiliationsFragment(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid person identifier", http.StatusBadRequest)
		return
	}

	person, err := h.persons.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load person", http.StatusInternalServerError)
		return
	}

	affiliations, err := h.persons.GetAffiliationsByPerson(r.Context(), id)
	if err != nil {
		slog.WarnContext(r.Context(), "personAffiliationsFragment: get affiliations", "error", err)
	}

	orgs := h.listOrganizations(r.Context())

	data := pageData{
		Person:        person,
		Affiliations:  affiliations,
		Organizations: orgs,
		RenderOOB:     true,
	}

	if err := h.renderer.Render(w, "person-affiliations-fragment", data); err != nil {
		slog.ErrorContext(r.Context(), "personAffiliationsFragment: render", "error", err)
		http.Error(w, "unable to render affiliations fragment", http.StatusInternalServerError)
	}
}

func (h *Handler) AddPersonAffiliation(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid person identifier", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}

	orgID := strings.TrimSpace(r.FormValue("organization_id"))
	if orgID == "" {
		http.Error(w, "organization is required", http.StatusBadRequest)
		return
	}

	roleOrTitle := strings.TrimSpace(r.FormValue("role_or_title"))
	contextNotes := strings.TrimSpace(r.FormValue("context_notes"))
	isCurrent := r.FormValue("is_current") == "true" || r.FormValue("is_current") == "on" || r.FormValue("is_current") == "1"
	endPrevious := r.FormValue("end_previous") == "true" || r.FormValue("end_previous") == "on" || r.FormValue("end_previous") == "1"

	var startDate *time.Time
	if rawStart := strings.TrimSpace(r.FormValue("start_date")); rawStart != "" {
		if t, err := time.Parse("2006-01-02", rawStart); err == nil {
			startDate = &t
		}
	}
	if startDate == nil && isCurrent {
		now := time.Now()
		startDate = &now
	}

	var endDate *time.Time
	if rawEnd := strings.TrimSpace(r.FormValue("end_date")); rawEnd != "" {
		if t, err := time.Parse("2006-01-02", rawEnd); err == nil {
			endDate = &t
		}
	}

	aff := contactsdomain.PersonAffiliation{
		PersonID:       id,
		OrganizationID: orgID,
		RoleOrTitle:    roleOrTitle,
		ContextNotes:   contextNotes,
		StartDate:      startDate,
		EndDate:        endDate,
		IsCurrent:      isCurrent,
	}

	if err := h.persons.AddAffiliation(r.Context(), aff, endPrevious); err != nil {
		slog.ErrorContext(r.Context(), "addPersonAffiliation: add affiliation", "error", err)
		http.Error(w, "unable to add affiliation", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		h.PersonAffiliationsFragment(w, r)
		return
	}

	http.Redirect(w, r, "/persons/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (h *Handler) UpdatePersonAffiliation(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid person identifier", http.StatusBadRequest)
		return
	}

	affID := strings.TrimSpace(r.PathValue("aff_id"))
	if affID == "" {
		http.Error(w, "invalid affiliation identifier", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}

	orgID := strings.TrimSpace(r.FormValue("organization_id"))
	if orgID == "" {
		http.Error(w, "organization is required", http.StatusBadRequest)
		return
	}

	roleOrTitle := strings.TrimSpace(r.FormValue("role_or_title"))
	contextNotes := strings.TrimSpace(r.FormValue("context_notes"))
	isCurrent := r.FormValue("is_current") == "true" || r.FormValue("is_current") == "on" || r.FormValue("is_current") == "1"
	endPrevious := r.FormValue("end_previous") == "true" || r.FormValue("end_previous") == "on" || r.FormValue("end_previous") == "1"

	var startDate *time.Time
	if rawStart := strings.TrimSpace(r.FormValue("start_date")); rawStart != "" {
		if t, err := time.Parse("2006-01-02", rawStart); err == nil {
			startDate = &t
		}
	}

	var endDate *time.Time
	if rawEnd := strings.TrimSpace(r.FormValue("end_date")); rawEnd != "" {
		if t, err := time.Parse("2006-01-02", rawEnd); err == nil {
			endDate = &t
		}
	}

	aff := contactsdomain.PersonAffiliation{
		ID:             affID,
		PersonID:       id,
		OrganizationID: orgID,
		RoleOrTitle:    roleOrTitle,
		ContextNotes:   contextNotes,
		StartDate:      startDate,
		EndDate:        endDate,
		IsCurrent:      isCurrent,
	}

	if err := h.persons.UpdateAffiliation(r.Context(), aff, endPrevious); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "updatePersonAffiliation: update affiliation", "error", err)
		http.Error(w, "unable to update affiliation", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		h.PersonAffiliationsFragment(w, r)
		return
	}

	http.Redirect(w, r, "/persons/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (h *Handler) DeletePersonAffiliation(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid person identifier", http.StatusBadRequest)
		return
	}

	affID := strings.TrimSpace(r.PathValue("aff_id"))
	if affID == "" {
		http.Error(w, "invalid affiliation identifier", http.StatusBadRequest)
		return
	}

	if err := h.persons.DeleteAffiliation(r.Context(), id, affID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "deletePersonAffiliation: delete affiliation", "error", err)
		http.Error(w, "unable to delete affiliation", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		h.PersonAffiliationsFragment(w, r)
		return
	}

	http.Redirect(w, r, "/persons/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (h *Handler) EndPersonAffiliation(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid person identifier", http.StatusBadRequest)
		return
	}

	if err := h.persons.EndCurrentAffiliation(r.Context(), id, time.Now()); err != nil {
		slog.ErrorContext(r.Context(), "endPersonAffiliation: end affiliation", "error", err)
		http.Error(w, "unable to end affiliation", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		h.PersonAffiliationsFragment(w, r)
		return
	}

	http.Redirect(w, r, "/persons/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

// --- Helpers internes ---

func parsePathID(r *http.Request) (int64, error) {
	raw := r.PathValue("id")
	if raw == "" {
		return 0, errors.New("missing path id")
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid path id")
	}
	return id, nil
}

func isHTMXRequest(r *http.Request) bool {
	return strings.EqualFold(r.Header.Get("HX-Request"), "true")
}

func isJSONRequest(r *http.Request) bool {
	contentType := r.Header.Get("Content-Type")
	accept := r.Header.Get("Accept")
	return strings.Contains(contentType, "application/json") || strings.Contains(accept, "application/json")
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
