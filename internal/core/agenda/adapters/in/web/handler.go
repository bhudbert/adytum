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

	agendaapp "adytum/internal/core/agenda/application"
	agendadomain "adytum/internal/core/agenda/domain"
	projectsapp "adytum/internal/core/projects/application"
	projectsdomain "adytum/internal/core/projects/domain"
	identityapp "adytum/internal/shared/identity/application"
	identitydomain "adytum/internal/shared/identity/domain"
	"adytum/internal/view"
)

type pageData struct {
	Title       string
	Page        string
	TaskCount   int
	PersonCount int
	TimeBlocks  []agendadomain.TimeBlock
	TimeBlock   agendadomain.TimeBlock
	Persons     []identitydomain.Person
	Projects    []projectsdomain.Project
}

type Handler struct {
	tasks      *projectsapp.TaskService
	persons    *identityapp.PersonService
	projects   *projectsapp.ProjectService
	timeblocks *agendaapp.TimeBlockService
	renderer   *view.Renderer
}

func NewHandler(
	tasks *projectsapp.TaskService, 
	persons *identityapp.PersonService, 
	projects *projectsapp.ProjectService, 
	timeblocks *agendaapp.TimeBlockService, 
	renderer *view.Renderer,
) *Handler {
	return &Handler{
		tasks:      tasks,
		persons:    persons,
		projects:   projects,
		timeblocks: timeblocks,
		renderer:   renderer,
	}
}

func (h *Handler) DashboardPage(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.tasks.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "dashboardPage: list tasks", "error", err)
		http.Error(w, "unable to load tasks", http.StatusInternalServerError)
		return
	}

	persons, err := h.persons.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "dashboardPage: list persons", "error", err)
		http.Error(w, "unable to load persons", http.StatusInternalServerError)
		return
	}

	if err := h.renderer.Render(w, "home", pageData{
		Title:       "Adytum",
		Page:        "dashboard",
		TaskCount:   len(tasks),
		PersonCount: len(persons),
	}); err != nil {
		slog.ErrorContext(r.Context(), "dashboardPage: render", "error", err)
		http.Error(w, "unable to render page", http.StatusInternalServerError)
	}
}

func (h *Handler) TimeBlocksPage(w http.ResponseWriter, r *http.Request) {
	timeblocks, err := h.timeblocks.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "timeBlocksPage: list", "error", err)
		http.Error(w, "unable to load time blocks", http.StatusInternalServerError)
		return
	}

	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "timeblocks", TimeBlocks: timeblocks}); err != nil {
		slog.ErrorContext(r.Context(), "timeBlocksPage: render", "error", err)
		http.Error(w, "unable to render time blocks page", http.StatusInternalServerError)
	}
}

func (h *Handler) AgendaPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, "home", pageData{Title: "Agenda - Calendrier", Page: "agenda-calendar"}); err != nil {
		slog.ErrorContext(r.Context(), "agendaPage: render", "error", err)
		http.Error(w, "unable to render agenda page", http.StatusInternalServerError)
	}
}

func (h *Handler) GetTimeBlocksJSON(w http.ResponseWriter, r *http.Request) {
	startStr := r.URL.Query().Get("start")
	endStr := r.URL.Query().Get("end")

	var tbs []agendadomain.TimeBlock
	var err error

	if startStr != "" && endStr != "" {
		start, _ := time.Parse(time.RFC3339, startStr)
		end, _ := time.Parse(time.RFC3339, endStr)
		tbs, err = h.timeblocks.ListByDateRange(r.Context(), start, end)
	} else {
		tbs, err = h.timeblocks.List(r.Context())
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "GetTimeBlocksJSON: list", "error", err)
		http.Error(w, "unable to load time blocks", http.StatusInternalServerError)
		return
	}

	// Format for FullCalendar
	type fcEvent struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Start string `json:"start"`
		End   string `json:"end"`
		Url   string `json:"url"`
	}
	events := make([]fcEvent, 0, len(tbs))
	for _, tb := range tbs {
		events = append(events, fcEvent{
			ID:    strconv.FormatInt(tb.ID, 10),
			Title: tb.Title,
			Start: tb.StartTime.Format(time.RFC3339),
			End:   tb.EndTime.Format(time.RFC3339),
			Url:   "/timeblocks/" + strconv.FormatInt(tb.ID, 10) + "/edit",
		})
	}

	writeJSON(w, http.StatusOK, events)
}

func (h *Handler) TimeBlockNewPage(w http.ResponseWriter, r *http.Request) {
	projects, _ := h.projects.List(r.Context())
	persons, _ := h.persons.List(r.Context())

	if err := h.renderer.Render(w, "home", pageData{
		Title:    "Adytum",
		Page:     "timeblocks-new",
		Projects: projects,
		Persons:  persons,
	}); err != nil {
		slog.ErrorContext(r.Context(), "timeBlockNewPage: render", "error", err)
		http.Error(w, "unable to render time block form", http.StatusInternalServerError)
	}
}

func (h *Handler) TimeBlockEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid identifier", http.StatusBadRequest)
		return
	}
	tb, err := h.timeblocks.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not found") {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load time block", http.StatusInternalServerError)
		return
	}

	projects, _ := h.projects.List(r.Context())
	persons, _ := h.persons.List(r.Context())

	if err := h.renderer.Render(w, "home", pageData{
		Title:      "Adytum",
		Page:       "timeblocks-edit",
		TimeBlock:  *tb,
		Projects:   projects,
		Persons:    persons,
	}); err != nil {
		http.Error(w, "unable to render time block form", http.StatusInternalServerError)
	}
}

func (h *Handler) CreateTimeBlock(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	tb := &agendadomain.TimeBlock{
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
	}

	layout := "2006-01-02T15:04"
	if t, err := time.Parse(layout, r.FormValue("start_time")); err == nil {
		tb.StartTime = t
	}
	if t, err := time.Parse(layout, r.FormValue("end_time")); err == nil {
		tb.EndTime = t
	}
	if raw := r.FormValue("project_id"); raw != "" {
		if v, err := strconv.ParseInt(raw, 10, 64); err == nil {
			tb.ProjectID = v
		}
	}

	for _, pidStr := range r.Form["person_ids"] {
		if pid, err := strconv.ParseInt(pidStr, 10, 64); err == nil {
			tb.PersonIDs = append(tb.PersonIDs, pid)
		}
	}

	if err := h.timeblocks.Create(r.Context(), tb); err != nil {
		slog.ErrorContext(r.Context(), "createTimeBlock: create", "error", err)
		http.Error(w, "unable to create time block", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/timeblocks", http.StatusSeeOther)
}

func (h *Handler) UpdateTimeBlock(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid identifier", http.StatusBadRequest)
		return
	}

	var input agendadomain.TimeBlock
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
		input.Title = r.FormValue("title")
		input.Description = r.FormValue("description")

		layout := "2006-01-02T15:04"
		if t, err := time.Parse(layout, r.FormValue("start_time")); err == nil {
			input.StartTime = t
		}
		if t, err := time.Parse(layout, r.FormValue("end_time")); err == nil {
			input.EndTime = t
		}
		if raw := r.FormValue("project_id"); raw != "" {
			if v, err := strconv.ParseInt(raw, 10, 64); err == nil {
				input.ProjectID = v
			}
		}

		for _, pidStr := range r.Form["person_ids"] {
			if pid, err := strconv.ParseInt(pidStr, 10, 64); err == nil {
				input.PersonIDs = append(input.PersonIDs, pid)
			}
		}
	}

	if err := h.timeblocks.Update(r.Context(), &input); err != nil {
		slog.ErrorContext(r.Context(), "updateTimeBlock: update", "error", err)
		http.Error(w, "unable to update time block", http.StatusInternalServerError)
		return
	}

	if r.Method == http.MethodPut || isJSONRequest(r) {
		writeJSON(w, http.StatusOK, input)
		return
	}
	http.Redirect(w, r, "/timeblocks", http.StatusSeeOther)
}

func (h *Handler) DeleteTimeBlock(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid identifier", http.StatusBadRequest)
		return
	}

	if err := h.timeblocks.Delete(r.Context(), id); err != nil {
		slog.ErrorContext(r.Context(), "deleteTimeBlock: delete", "id", id, "error", err)
		http.Error(w, "unable to delete time block", http.StatusInternalServerError)
		return
	}

	h.renderTimeBlockList(w, r)
}

func (h *Handler) renderTimeBlockList(w http.ResponseWriter, r *http.Request) {
	tbs, err := h.timeblocks.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "renderTimeBlockList: list", "error", err)
		http.Error(w, "unable to load time blocks", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "timeblock-list", pageData{Title: "Adytum", Page: "timeblocks", TimeBlocks: tbs}); err != nil {
			slog.ErrorContext(r.Context(), "renderTimeBlockList: render", "error", err)
			http.Error(w, "unable to render time block list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/timeblocks", http.StatusSeeOther)
}

func parsePathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func isHTMXRequest(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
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

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
