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
		start := parseDateTimeOrDate(startStr, false)
		end := parseDateTimeOrDate(endStr, true)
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
		ID        string `json:"id"`
		Title     string `json:"title"`
		Start     string `json:"start"`
		End       string `json:"end"`
		AllDay    bool   `json:"allDay"`
		Url       string `json:"url"`
		Color     string `json:"color,omitempty"`
		TextColor string `json:"textColor,omitempty"`
	}
	events := make([]fcEvent, 0, len(tbs))
	for _, tb := range tbs {
		color := "#3b82f6" // bleu standard
		if tb.IsCompleted {
			color = "#059669" // vert émeraude pour pointé / réalisé
		}
		title := tb.Title
		if tb.IsCompleted {
			title = "✓ " + title
		}

		// Pour FullCalendar, envoyer la date locale au format ISO sans fuseau horaire (YYYY-MM-DDTHH:mm:ss)
		// afin d'éviter tout décalage intempestif de fuseau horaire par le navigateur.
		startStr := tb.StartTime.Format("2006-01-02T15:04:05")
		endStr := tb.EndTime.Format("2006-01-02T15:04:05")
		if tb.IsAllDay {
			startStr = tb.StartTime.Format("2006-01-02")
			// FullCalendar allDay end is exclusive so if start==end, end can be same or next day
			endStr = tb.EndTime.Format("2006-01-02")
		}

		events = append(events, fcEvent{
			ID:     strconv.FormatInt(tb.ID, 10),
			Title:  title,
			Start:  startStr,
			End:    endStr,
			AllDay: tb.IsAllDay,
			Url:    "/timeblocks/" + strconv.FormatInt(tb.ID, 10) + "/edit",
			Color:  color,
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

func parseDateTimeOrDate(val string, defaultEndOfDay bool) time.Time {
	val = strings.TrimSpace(val)
	if val == "" {
		return time.Now()
	}
	if t, err := time.Parse("2006-01-02T15:04", val); err == nil {
		return t
	}
	if t, err := time.Parse("2006-01-02", val); err == nil {
		if defaultEndOfDay {
			return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, time.UTC)
		}
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	}
	if t, err := time.Parse(time.RFC3339, val); err == nil {
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
	}
	if t, err := time.Parse("2006-01-02T15:04:05", val); err == nil {
		return t
	}
	if t, err := time.Parse("2006-01-02 15:04:05", val); err == nil {
		return t
	}
	return time.Now()
}

func (h *Handler) CreateTimeBlock(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	isAllDay := r.FormValue("is_all_day") == "true" || r.FormValue("is_all_day") == "on" || r.FormValue("is_all_day") == "1"
	isCompleted := r.FormValue("is_completed") == "true" || r.FormValue("is_completed") == "on" || r.FormValue("is_completed") == "1"

	tb := &agendadomain.TimeBlock{
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
		IsAllDay:    isAllDay,
		IsCompleted: isCompleted,
	}

	if isAllDay {
		dateStr := r.FormValue("all_day_date")
		if dateStr == "" {
			dateStr = r.FormValue("start_time")
		}
		tb.StartTime = parseDateTimeOrDate(dateStr, false)
		tb.EndTime = parseDateTimeOrDate(dateStr, true)
	} else {
		tb.StartTime = parseDateTimeOrDate(r.FormValue("start_time"), false)
		tb.EndTime = parseDateTimeOrDate(r.FormValue("end_time"), true)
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
		input.IsAllDay = r.FormValue("is_all_day") == "true" || r.FormValue("is_all_day") == "on" || r.FormValue("is_all_day") == "1"
		input.IsCompleted = r.FormValue("is_completed") == "true" || r.FormValue("is_completed") == "on" || r.FormValue("is_completed") == "1"

		if input.IsAllDay {
			dateStr := r.FormValue("all_day_date")
			if dateStr == "" {
				dateStr = r.FormValue("start_time")
			}
			input.StartTime = parseDateTimeOrDate(dateStr, false)
			input.EndTime = parseDateTimeOrDate(dateStr, true)
		} else {
			input.StartTime = parseDateTimeOrDate(r.FormValue("start_time"), false)
			input.EndTime = parseDateTimeOrDate(r.FormValue("end_time"), true)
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

func (h *Handler) ToggleCompleteTimeBlock(w http.ResponseWriter, r *http.Request) {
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

	tb.IsCompleted = !tb.IsCompleted
	if err := h.timeblocks.Update(r.Context(), tb); err != nil {
		slog.ErrorContext(r.Context(), "toggleCompleteTimeBlock: update", "id", id, "error", err)
		http.Error(w, "unable to toggle completed status", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		h.renderTimeBlockList(w, r)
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
