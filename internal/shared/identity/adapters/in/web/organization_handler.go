package web

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	contactsdomain "adytum/internal/shared/contacts/domain"
	"adytum/internal/shared/identity/application"
	"adytum/internal/shared/identity/domain"
	"adytum/internal/view"
)

type personMemberService interface {
	GetMembersByOrganization(ctx context.Context, orgID string, currentOnly bool) ([]contactsdomain.OrganizationMember, error)
	AddAffiliation(ctx context.Context, aff contactsdomain.PersonAffiliation, endPrevious bool) error
	List(ctx context.Context) ([]contactsdomain.Person, error)
}

type pageData struct {
	Title           string
	Page            string
	Organizations   []domain.Organization
	Organization    domain.Organization
	EligibleParents []domain.Organization
	Members         []contactsdomain.OrganizationMember
	Persons         []contactsdomain.Person
	ShowAllHistory  bool
	Error           string
}

type OrganizationHandler struct {
	service  *application.OrganizationService
	renderer *view.Renderer
	persons  personMemberService
}

func NewOrganizationHandler(service *application.OrganizationService, renderer *view.Renderer, persons personMemberService) *OrganizationHandler {
	return &OrganizationHandler{
		service:  service,
		renderer: renderer,
		persons:  persons,
	}
}

func (h *OrganizationHandler) OrganizationsPage(w http.ResponseWriter, r *http.Request) {
	orgs, err := h.service.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "organizationsPage: list", "error", err)
		http.Error(w, "unable to load organizations", http.StatusInternalServerError)
		return
	}

	if isJSONRequest(r) {
		writeJSON(w, http.StatusOK, orgs)
		return
	}

	if isHTMXRequest(r) && r.Header.Get("HX-Target") == "organization-list" {
		if err := h.renderer.Render(w, "organization-list", pageData{Organizations: orgs}); err != nil {
			slog.ErrorContext(r.Context(), "organizationsPage: render partial", "error", err)
			http.Error(w, "unable to render organizations list", http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", pageData{
		Title:         "Adytum - Organisations",
		Page:          "organizations",
		Organizations: orgs,
	}); err != nil {
		slog.ErrorContext(r.Context(), "organizationsPage: render", "error", err)
		http.Error(w, "unable to render organizations page", http.StatusInternalServerError)
	}
}

func (h *OrganizationHandler) OrganizationNewPage(w http.ResponseWriter, r *http.Request) {
	parents, err := h.service.ListParentsEligible(r.Context(), "")
	if err != nil {
		slog.WarnContext(r.Context(), "organizationNewPage: list eligible parents", "error", err)
	}

	if err := h.renderer.Render(w, "home", pageData{
		Title:           "Adytum - Nouvelle organisation",
		Page:            "organizations-new",
		EligibleParents: parents,
	}); err != nil {
		slog.ErrorContext(r.Context(), "organizationNewPage: render", "error", err)
		http.Error(w, "unable to render organization form", http.StatusInternalServerError)
	}
}

func (h *OrganizationHandler) OrganizationEditPage(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		http.Error(w, "missing organization id", http.StatusBadRequest)
		return
	}

	org, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrOrganizationNotFound) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "organizationEditPage: get by id", "error", err)
		http.Error(w, "unable to load organization", http.StatusInternalServerError)
		return
	}

	parents, err := h.service.ListParentsEligible(r.Context(), id)
	if err != nil {
		slog.WarnContext(r.Context(), "organizationEditPage: list eligible parents", "error", err)
	}

	if err := h.renderer.Render(w, "home", pageData{
		Title:           "Adytum - Modifier l'organisation",
		Page:            "organizations-edit",
		Organization:    org,
		EligibleParents: parents,
	}); err != nil {
		slog.ErrorContext(r.Context(), "organizationEditPage: render", "error", err)
		http.Error(w, "unable to render organization edit form", http.StatusInternalServerError)
	}
}

func (h *OrganizationHandler) CreateOrganization(w http.ResponseWriter, r *http.Request) {
	var org domain.Organization

	if isJSONRequest(r) {
		if err := json.NewDecoder(r.Body).Decode(&org); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "unable to parse form", http.StatusBadRequest)
			return
		}
		org.Name = r.FormValue("name")
		typeVal := r.FormValue("type")
		if typeVal == "" {
			typeVal = r.FormValue("kind")
		}
		org.Type = domain.OrganizationType(typeVal)
		org.Description = r.FormValue("description")

		parentID := strings.TrimSpace(r.FormValue("parent_id"))
		if parentID != "" {
			org.ParentID = &parentID
		}
	}

	created, err := h.service.Create(r.Context(), org)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidOrganizationInput) || errors.Is(err, domain.ErrCannotBeOwnParent) {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		slog.ErrorContext(r.Context(), "createOrganization: create", "error", err)
		http.Error(w, "unable to create organization", http.StatusInternalServerError)
		return
	}

	if isJSONRequest(r) {
		writeJSON(w, http.StatusCreated, created)
		return
	}

	if isHTMXRequest(r) {
		w.Header().Set("HX-Redirect", "/identity/organizations")
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, "/identity/organizations", http.StatusSeeOther)
}

func (h *OrganizationHandler) UpdateOrganization(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		http.Error(w, "missing organization id", http.StatusBadRequest)
		return
	}

	var org domain.Organization
	if isJSONRequest(r) {
		if err := json.NewDecoder(r.Body).Decode(&org); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "unable to parse form", http.StatusBadRequest)
			return
		}
		org.Name = r.FormValue("name")
		typeVal := r.FormValue("type")
		if typeVal == "" {
			typeVal = r.FormValue("kind")
		}
		org.Type = domain.OrganizationType(typeVal)
		org.Description = r.FormValue("description")

		parentID := strings.TrimSpace(r.FormValue("parent_id"))
		if parentID != "" {
			org.ParentID = &parentID
		}
	}
	org.ID = id

	updated, err := h.service.Update(r.Context(), org)
	if err != nil {
		if errors.Is(err, domain.ErrOrganizationNotFound) {
			http.NotFound(w, r)
			return
		}
		if errors.Is(err, domain.ErrInvalidOrganizationInput) || errors.Is(err, domain.ErrCannotBeOwnParent) {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		slog.ErrorContext(r.Context(), "updateOrganization: update", "error", err)
		http.Error(w, "unable to update organization", http.StatusInternalServerError)
		return
	}

	if isJSONRequest(r) {
		writeJSON(w, http.StatusOK, updated)
		return
	}

	if isHTMXRequest(r) {
		w.Header().Set("HX-Redirect", "/identity/organizations")
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, "/identity/organizations", http.StatusSeeOther)
}

func (h *OrganizationHandler) DeleteOrganization(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		http.Error(w, "missing organization id", http.StatusBadRequest)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrOrganizationNotFound) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "deleteOrganization: delete", "error", err)
		http.Error(w, "unable to delete organization", http.StatusInternalServerError)
		return
	}

	if isJSONRequest(r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if isHTMXRequest(r) {
		orgs, err := h.service.List(r.Context())
		if err != nil {
			http.Error(w, "unable to reload organizations", http.StatusInternalServerError)
			return
		}
		if err := h.renderer.Render(w, "organization-list", pageData{Organizations: orgs}); err != nil {
			slog.ErrorContext(r.Context(), "deleteOrganization: render partial", "error", err)
			http.Error(w, "unable to render organizations list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/identity/organizations", http.StatusSeeOther)
}

func (h *OrganizationHandler) OrganizationBreadcrumb(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		id = strings.TrimSpace(r.URL.Query().Get("id"))
	}
	if id == "" {
		id = strings.TrimSpace(r.URL.Query().Get("organization_id"))
	}
	if id == "" {
		id = strings.TrimSpace(r.URL.Query().Get("parent_id"))
	}

	if id == "" || id == "none" || id == "null" {
		if isJSONRequest(r) {
			writeJSON(w, http.StatusOK, domain.OrgBreadcrumb{})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		return
	}

	bc, err := h.service.GetBreadcrumb(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrOrganizationNotFound) {
			if isJSONRequest(r) {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			return
		}
		slog.ErrorContext(r.Context(), "organizationBreadcrumb: get breadcrumb", "error", err, "id", id)
		http.Error(w, "unable to load organization breadcrumb", http.StatusInternalServerError)
		return
	}

	if isJSONRequest(r) {
		writeJSON(w, http.StatusOK, bc)
		return
	}

	if err := h.renderer.Render(w, "org-breadcrumb", bc); err != nil {
		slog.ErrorContext(r.Context(), "organizationBreadcrumb: render", "error", err)
		http.Error(w, "unable to render organization breadcrumb", http.StatusInternalServerError)
		return
	}
}

func (h *OrganizationHandler) OrganizationDetailPage(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		http.Error(w, "missing organization id", http.StatusBadRequest)
		return
	}

	org, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrOrganizationNotFound) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "organizationDetailPage: get by id", "error", err)
		http.Error(w, "unable to load organization", http.StatusInternalServerError)
		return
	}

	historyParam := r.URL.Query().Get("history") == "true" || r.URL.Query().Get("history") == "1"
	currentOnly := !historyParam

	var members []contactsdomain.OrganizationMember
	if h.persons != nil {
		members, err = h.persons.GetMembersByOrganization(r.Context(), id, currentOnly)
		if err != nil {
			slog.WarnContext(r.Context(), "organizationDetailPage: get members", "error", err)
		}
	}

	var persons []contactsdomain.Person
	if h.persons != nil {
		persons, err = h.persons.List(r.Context())
		if err != nil {
			slog.WarnContext(r.Context(), "organizationDetailPage: list persons", "error", err)
		}
	}

	if isJSONRequest(r) {
		writeJSON(w, http.StatusOK, struct {
			Organization domain.Organization                 `json:"organization"`
			Members      []contactsdomain.OrganizationMember `json:"members"`
		}{
			Organization: org,
			Members:      members,
		})
		return
	}

	data := pageData{
		Title:          "Adytum - " + org.Name,
		Page:           "organization-detail",
		Organization:   org,
		Members:        members,
		Persons:        persons,
		ShowAllHistory: historyParam,
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(r.Context(), "organizationDetailPage: render", "error", err)
		http.Error(w, "unable to render organization detail page", http.StatusInternalServerError)
	}
}

func (h *OrganizationHandler) OrganizationMembersFragment(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		http.Error(w, "missing organization id", http.StatusBadRequest)
		return
	}

	org, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrOrganizationNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load organization", http.StatusInternalServerError)
		return
	}

	historyParam := r.URL.Query().Get("history") == "true" || r.URL.Query().Get("history") == "1"
	currentOnly := !historyParam

	var members []contactsdomain.OrganizationMember
	if h.persons != nil {
		members, err = h.persons.GetMembersByOrganization(r.Context(), id, currentOnly)
		if err != nil {
			slog.WarnContext(r.Context(), "organizationMembersFragment: get members", "error", err)
		}
	}

	data := pageData{
		Organization:   org,
		Members:        members,
		ShowAllHistory: historyParam,
	}

	if err := h.renderer.Render(w, "org-members-fragment", data); err != nil {
		slog.ErrorContext(r.Context(), "organizationMembersFragment: render", "error", err)
		http.Error(w, "unable to render members fragment", http.StatusInternalServerError)
	}
}

func (h *OrganizationHandler) AddOrganizationMember(w http.ResponseWriter, r *http.Request) {
	orgID := strings.TrimSpace(r.PathValue("id"))
	if orgID == "" {
		http.Error(w, "missing organization id", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}

	personIDStr := strings.TrimSpace(r.FormValue("person_id"))
	personID, err := strconv.ParseInt(personIDStr, 10, 64)
	if err != nil || personID <= 0 {
		http.Error(w, "valid person is required", http.StatusBadRequest)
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
		PersonID:       personID,
		OrganizationID: orgID,
		RoleOrTitle:    roleOrTitle,
		ContextNotes:   contextNotes,
		StartDate:      startDate,
		EndDate:        endDate,
		IsCurrent:      isCurrent,
	}

	if h.persons != nil {
		if err := h.persons.AddAffiliation(r.Context(), aff, endPrevious); err != nil {
			slog.ErrorContext(r.Context(), "addOrganizationMember: add affiliation", "error", err)
			http.Error(w, "unable to add member", http.StatusInternalServerError)
			return
		}
	}

	if isHTMXRequest(r) {
		h.OrganizationMembersFragment(w, r)
		return
	}

	http.Redirect(w, r, "/organizations/"+orgID, http.StatusSeeOther)
}

func isHTMXRequest(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func isJSONRequest(r *http.Request) bool {
	accept := r.Header.Get("Accept")
	contentType := r.Header.Get("Content-Type")
	return strings.Contains(accept, "application/json") || strings.Contains(contentType, "application/json")
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
