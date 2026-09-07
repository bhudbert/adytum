package web

import (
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
	"adytum/internal/view"
)

type pageData struct {
	Title         string
	Page          string
	Persons       []contactsdomain.Person
	Person        contactsdomain.Person
	Organizations []contactsdomain.Organization
	Organization  contactsdomain.Organization
}

type Handler struct {
	persons  *contactsapp.PersonService
	orgs     *contactsapp.OrganizationService
	renderer *view.Renderer
}

func NewHandler(persons *contactsapp.PersonService, orgs *contactsapp.OrganizationService, renderer *view.Renderer) *Handler {
	return &Handler{persons: persons, orgs: orgs, renderer: renderer}
}

// --- Personnes ---

func (h *Handler) PersonsPage(w http.ResponseWriter, r *http.Request) {
	persons, err := h.persons.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "personsPage: list persons", "error", err)
		http.Error(w, "unable to load persons", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "persons", Persons: persons}); err != nil {
		slog.ErrorContext(r.Context(), "personsPage: render", "error", err)
		http.Error(w, "unable to render persons page", http.StatusInternalServerError)
	}
}

func (h *Handler) PersonNewPage(w http.ResponseWriter, r *http.Request) {
	orgs, err := h.orgs.List(r.Context())
	if err != nil {
		slog.WarnContext(r.Context(), "personNewPage: list organizations", "error", err)
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "persons-new", Organizations: orgs}); err != nil {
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
	orgs, _ := h.orgs.List(r.Context())
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "persons-edit", Person: person, Organizations: orgs}); err != nil {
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

	var orgID int64
	if rawOrg := r.FormValue("organization_id"); rawOrg != "" {
		if parsed, err := strconv.ParseInt(rawOrg, 10, 64); err == nil {
			orgID = parsed
		}
	}

	_, err := h.persons.Create(r.Context(), contactsdomain.Person{
		OrganizationID:   orgID,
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

	var orgID int64
	if rawOrg := r.FormValue("organization_id"); rawOrg != "" {
		if parsed, err := strconv.ParseInt(rawOrg, 10, 64); err == nil {
			orgID = parsed
		}
	}

	_, err = h.persons.Update(r.Context(), contactsdomain.Person{
		ID:               id,
		OrganizationID:   orgID,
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
		persons, err := h.persons.List(r.Context())
		if err != nil {
			http.Error(w, "unable to reload persons", http.StatusInternalServerError)
			return
		}
		if err := h.renderer.Render(w, "person-list", pageData{Persons: persons}); err != nil {
			http.Error(w, "unable to render person list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/persons", http.StatusSeeOther)
}

// --- Organisations ---

func (h *Handler) OrganizationsPage(w http.ResponseWriter, r *http.Request) {
	orgs, err := h.orgs.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "organizationsPage: list", "error", err)
		http.Error(w, "unable to load organizations", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "organizations", Organizations: orgs}); err != nil {
		slog.ErrorContext(r.Context(), "organizationsPage: render", "error", err)
		http.Error(w, "unable to render organizations page", http.StatusInternalServerError)
	}
}

func (h *Handler) OrganizationNewPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "organizations-new"}); err != nil {
		slog.ErrorContext(r.Context(), "organizationNewPage: render", "error", err)
		http.Error(w, "unable to render organization form", http.StatusInternalServerError)
	}
}

func (h *Handler) OrganizationEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid organization identifier", http.StatusBadRequest)
		return
	}
	org, err := h.orgs.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, contactsdomain.ErrOrganizationNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load organization", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "organizations-edit", Organization: org}); err != nil {
		http.Error(w, "unable to render organization form", http.StatusInternalServerError)
	}
}

func (h *Handler) CreateOrganization(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "createOrganization: parse form", "error", err)
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	_, err := h.orgs.Create(r.Context(), contactsdomain.Organization{
		Name:              r.FormValue("name"),
		Kind:              r.FormValue("kind"),
		Email:             r.FormValue("email"),
		Phone:             r.FormValue("phone"),
		Website:           r.FormValue("website"),
		AddressFirstLine:  r.FormValue("address_first_line"),
		AddressSecondLine: r.FormValue("address_second_line"),
		ZipCode:           r.FormValue("zip_code"),
		City:              r.FormValue("city"),
		Country:           r.FormValue("country"),
		Description:       r.FormValue("description"),
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "createOrganization: create", "error", err)
		http.Error(w, "unable to create organization", http.StatusUnprocessableEntity)
		return
	}

	http.Redirect(w, r, "/organizations", http.StatusSeeOther)
}

func (h *Handler) UpdateOrganization(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid organization identifier", http.StatusBadRequest)
		return
	}

	if isJSONRequest(r) {
		var input contactsdomain.Organization
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "invalid JSON payload", http.StatusBadRequest)
			return
		}
		input.ID = id
		updated, err := h.orgs.Update(r.Context(), input)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) || errors.Is(err, contactsdomain.ErrOrganizationNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "unable to update organization", http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusOK, updated)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	_, err = h.orgs.Update(r.Context(), contactsdomain.Organization{
		ID:                id,
		Name:              r.FormValue("name"),
		Kind:              r.FormValue("kind"),
		Email:             r.FormValue("email"),
		Phone:             r.FormValue("phone"),
		Website:           r.FormValue("website"),
		AddressFirstLine:  r.FormValue("address_first_line"),
		AddressSecondLine: r.FormValue("address_second_line"),
		ZipCode:           r.FormValue("zip_code"),
		City:              r.FormValue("city"),
		Country:           r.FormValue("country"),
		Description:       r.FormValue("description"),
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, contactsdomain.ErrOrganizationNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to update organization", http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, "/organizations", http.StatusSeeOther)
}

func (h *Handler) DeleteOrganization(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid organization identifier", http.StatusBadRequest)
		return
	}

	if err := h.orgs.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, contactsdomain.ErrOrganizationNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to delete organization", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		orgs, err := h.orgs.List(r.Context())
		if err != nil {
			http.Error(w, "unable to reload organizations", http.StatusInternalServerError)
			return
		}
		if err := h.renderer.Render(w, "organization-list", pageData{Organizations: orgs}); err != nil {
			http.Error(w, "unable to render organization list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/organizations", http.StatusSeeOther)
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
