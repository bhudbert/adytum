package web

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"adytum/internal/shared/identity/application"
	"adytum/internal/shared/identity/domain"
	"adytum/internal/view"
)

type pageData struct {
	Title           string
	Page            string
	Organizations   []domain.Organization
	Organization    domain.Organization
	EligibleParents []domain.Organization
	Error           string
}

type OrganizationHandler struct {
	service  *application.OrganizationService
	renderer *view.Renderer
}

func NewOrganizationHandler(service *application.OrganizationService, renderer *view.Renderer) *OrganizationHandler {
	return &OrganizationHandler{
		service:  service,
		renderer: renderer,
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
