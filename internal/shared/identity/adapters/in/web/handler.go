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

	identityapp "adytum/internal/shared/identity/application"
	identitydomain "adytum/internal/shared/identity/domain"
	"adytum/internal/view"
)

type pageData struct {
	Title   string
	Page    string
	Persons []identitydomain.Person
	Person  identitydomain.Person
}

type Handler struct {
	persons  *identityapp.PersonService
	renderer *view.Renderer
}

func NewHandler(persons *identityapp.PersonService, renderer *view.Renderer) *Handler {
	return &Handler{persons: persons, renderer: renderer}
}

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

	birthDate, err := time.Parse("2006-01-02", r.FormValue("birth_date"))
	if err != nil {
		slog.WarnContext(r.Context(), "createPerson: parse birth_date", "value", r.FormValue("birth_date"), "error", err)
		http.Error(w, "invalid birth date", http.StatusBadRequest)
		return
	}

	_, err = h.persons.Create(r.Context(), identitydomain.Person{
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
		Password:         r.FormValue("password"),
	})
	if err != nil {
		if errors.Is(err, identitydomain.ErrInvalidPersonInput) {
			http.Error(w, "person input is incomplete", http.StatusUnprocessableEntity)
			return
		}
		slog.ErrorContext(r.Context(), "createPerson: create", "error", err)
		http.Error(w, "unable to create person", http.StatusInternalServerError)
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

	var input identitydomain.Person
	input.ID = id

	if isJSONRequest(r) {
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "invalid json payload", http.StatusBadRequest)
			return
		}
		input.ID = id
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form payload", http.StatusBadRequest)
			return
		}
		birthDate, err := time.Parse("2006-01-02", r.FormValue("birth_date"))
		if err != nil {
			http.Error(w, "invalid birth date", http.StatusBadRequest)
			return
		}
		input.FirstName = r.FormValue("first_name")
		input.LastName = r.FormValue("last_name")
		input.NickName = r.FormValue("nick_name")
		input.BirthDate = birthDate
		input.Email = r.FormValue("email")
		input.Tel = r.FormValue("tel")
		input.AdressFirstLine = r.FormValue("adress_first_line")
		input.AdressSecondLine = r.FormValue("adress_second_line")
		input.ZipCode = r.FormValue("zip_code")
		input.City = r.FormValue("city")
		input.Country = r.FormValue("country")
		input.Password = r.FormValue("password")
	}

	updated, err := h.persons.Update(r.Context(), input)
	if err != nil {
		if errors.Is(err, identitydomain.ErrInvalidPersonInput) {
			http.Error(w, "person input is incomplete", http.StatusUnprocessableEntity)
			return
		}
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to update person", http.StatusInternalServerError)
		return
	}

	if r.Method == http.MethodPut || isJSONRequest(r) {
		writeJSON(w, http.StatusOK, updated)
		return
	}
	http.Redirect(w, r, "/persons", http.StatusSeeOther)
}

func (h *Handler) DeletePerson(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		slog.WarnContext(r.Context(), "deletePerson: parse id", "raw", r.PathValue("id"), "error", err)
		http.Error(w, "invalid person identifier", http.StatusBadRequest)
		return
	}

	if err := h.persons.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "deletePerson: delete", "id", id, "error", err)
		http.Error(w, "unable to delete person", http.StatusInternalServerError)
		return
	}

	h.renderPersonList(w, r)
}

func (h *Handler) renderPersonList(w http.ResponseWriter, r *http.Request) {
	persons, err := h.persons.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "renderPersonList: list persons", "error", err)
		http.Error(w, "unable to load persons", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "person-list", pageData{Title: "Adytum", Page: "persons", Persons: persons}); err != nil {
			slog.ErrorContext(r.Context(), "renderPersonList: render", "error", err)
			http.Error(w, "unable to render person list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/persons", http.StatusSeeOther)
}

func parsePathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func isJSONRequest(r *http.Request) bool {
	if strings.EqualFold(r.Header.Get("Content-Type"), "application/json") {
		return true
	}
	if strings.Contains(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		return true
	}
	return strings.Contains(strings.ToLower(r.Header.Get("Accept")), "application/json")
}

func isHTMXRequest(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
