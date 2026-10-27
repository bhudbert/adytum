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
	contactsapp "adytum/internal/shared/contacts/application"
	contactsdomain "adytum/internal/shared/contacts/domain"
	"adytum/internal/view"
)

type pageData struct {
	Title       string
	Page        string
	TaskCount   int
	PersonCount int
	TimeBlocks  []agendadomain.TimeBlock
	TimeBlock   agendadomain.TimeBlock
	Persons     []contactsdomain.Person
	Projects    []projectsdomain.Project
}

type Handler struct {
	tasks      *projectsapp.TaskService
	persons    *contactsapp.PersonService
	projects   *projectsapp.ProjectService
	timeblocks *agendaapp.TimeBlockService
	renderer   *view.Renderer
}

func NewHandler(
	tasks *projectsapp.TaskService, 
	persons *contactsapp.PersonService, 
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
	var projects []projectsdomain.Project
	if h.projects != nil {
		projects, _ = h.projects.List(r.Context())
	}
	var persons []contactsdomain.Person
	if h.persons != nil {
		persons, _ = h.persons.List(r.Context())
	}

	var tb agendadomain.TimeBlock
	isAllDay := r.URL.Query().Get("is_all_day") == "true" || r.URL.Query().Get("allDay") == "true"
	tb.IsAllDay = isAllDay

	startStr := r.URL.Query().Get("start")
	if startStr != "" {
		if isAllDay {
			tb.StartTime = parseDateTimeOrDate(startStr, false)
			tb.EndTime = parseDateTimeOrDate(startStr, true)
		} else {
			st := parseDateTimeOrDate(startStr, false)
			st = agendaapp.RoundToQuarter(st)
			tb.StartTime = st
			endStr := r.URL.Query().Get("end")
			if endStr != "" {
				et := parseDateTimeOrDate(endStr, false)
				et = agendaapp.RoundToQuarter(et)
				if et.Before(st) || et.Equal(st) {
					et = st.Add(1 * time.Hour)
				}
				tb.EndTime = et
			} else {
				tb.EndTime = st.Add(1 * time.Hour)
			}
		}
	} else {
		now := agendaapp.RoundToQuarter(time.Now())
		tb.StartTime = now
		tb.EndTime = now.Add(1 * time.Hour)
	}

	data := pageData{
		Title:     "Adytum",
		Page:      "timeblocks-new",
		TimeBlock: tb,
		Projects:  projects,
		Persons:   persons,
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "timeblock-form", data); err != nil {
			slog.ErrorContext(r.Context(), "timeBlockNewPage: render fragment", "error", err)
			http.Error(w, "unable to render time block form", http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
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

	var projects []projectsdomain.Project
	if h.projects != nil {
		projects, _ = h.projects.List(r.Context())
	}
	var persons []contactsdomain.Person
	if h.persons != nil {
		persons, _ = h.persons.List(r.Context())
	}

	data := pageData{
		Title:     "Adytum",
		Page:      "timeblocks-edit",
		TimeBlock: *tb,
		Projects:  projects,
		Persons:   persons,
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "timeblock-edit-form", data); err != nil {
			slog.ErrorContext(r.Context(), "timeBlockEditPage: render fragment", "error", err)
			http.Error(w, "unable to render time block form", http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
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

	redirectURL := "/timeblocks"
	if referer := r.Header.Get("Referer"); strings.Contains(referer, "/agenda") {
		redirectURL = "/agenda"
	}

	if isHTMXRequest(r) {
		w.Header().Set("HX-Redirect", redirectURL)
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (h *Handler) UpdateTimeBlock(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid identifier", http.StatusBadRequest)
		return
	}

	existing, err := h.timeblocks.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not found") {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "updateTimeBlock: get", "id", id, "error", err)
		http.Error(w, "unable to load time block", http.StatusInternalServerError)
		return
	}

	if isJSONRequest(r) {
		type timeBlockJSONInput struct {
			Title       *string  `json:"title"`
			Description *string  `json:"description"`
			Start       *string  `json:"start"`
			End         *string  `json:"end"`
			StartTime   *string  `json:"start_time"`
			EndTime     *string  `json:"end_time"`
			AllDay      *bool    `json:"allDay"`
			IsAllDay    *bool    `json:"is_all_day"`
			IsCompleted *bool    `json:"is_completed"`
			ProjectID   *int64   `json:"project_id"`
			PersonIDs   *[]int64 `json:"person_ids"`
		}

		var payload timeBlockJSONInput
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "invalid json payload", http.StatusBadRequest)
			return
		}

		if payload.Title != nil {
			existing.Title = *payload.Title
		}
		if payload.Description != nil {
			existing.Description = *payload.Description
		}
		if payload.AllDay != nil {
			existing.IsAllDay = *payload.AllDay
		} else if payload.IsAllDay != nil {
			existing.IsAllDay = *payload.IsAllDay
		}
		if payload.IsCompleted != nil {
			existing.IsCompleted = *payload.IsCompleted
		}
		if payload.ProjectID != nil {
			existing.ProjectID = *payload.ProjectID
		}
		if payload.PersonIDs != nil {
			existing.PersonIDs = *payload.PersonIDs
		}

		startVal := ""
		if payload.Start != nil {
			startVal = *payload.Start
		} else if payload.StartTime != nil {
			startVal = *payload.StartTime
		}
		if startVal != "" {
			existing.StartTime = parseDateTimeOrDate(startVal, false)
		}

		endVal := ""
		if payload.End != nil {
			endVal = *payload.End
		} else if payload.EndTime != nil {
			endVal = *payload.EndTime
		}
		if endVal != "" {
			existing.EndTime = parseDateTimeOrDate(endVal, true)
		}

		if existing.EndTime.Before(existing.StartTime) || existing.EndTime.Equal(existing.StartTime) {
			existing.EndTime = existing.StartTime.Add(1 * time.Hour)
		}
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form payload", http.StatusBadRequest)
			return
		}
		existing.Title = r.FormValue("title")
		existing.Description = r.FormValue("description")
		existing.IsAllDay = r.FormValue("is_all_day") == "true" || r.FormValue("is_all_day") == "on" || r.FormValue("is_all_day") == "1"
		existing.IsCompleted = r.FormValue("is_completed") == "true" || r.FormValue("is_completed") == "on" || r.FormValue("is_completed") == "1"

		if existing.IsAllDay {
			dateStr := r.FormValue("all_day_date")
			if dateStr == "" {
				dateStr = r.FormValue("start_time")
			}
			existing.StartTime = parseDateTimeOrDate(dateStr, false)
			existing.EndTime = parseDateTimeOrDate(dateStr, true)
		} else {
			existing.StartTime = parseDateTimeOrDate(r.FormValue("start_time"), false)
			existing.EndTime = parseDateTimeOrDate(r.FormValue("end_time"), true)
		}

		if raw := r.FormValue("project_id"); raw != "" {
			if v, err := strconv.ParseInt(raw, 10, 64); err == nil {
				existing.ProjectID = v
			}
		}

		existing.PersonIDs = nil
		for _, pidStr := range r.Form["person_ids"] {
			if pid, err := strconv.ParseInt(pidStr, 10, 64); err == nil {
				existing.PersonIDs = append(existing.PersonIDs, pid)
			}
		}
	}

	if err := h.timeblocks.Update(r.Context(), existing); err != nil {
		slog.ErrorContext(r.Context(), "updateTimeBlock: update", "error", err)
		http.Error(w, "unable to update time block", http.StatusInternalServerError)
		return
	}

	if r.Method == http.MethodPut || isJSONRequest(r) {
		writeJSON(w, http.StatusOK, existing)
		return
	}
	redirectURL := "/timeblocks"
	if referer := r.Header.Get("Referer"); strings.Contains(referer, "/agenda") {
		redirectURL = "/agenda"
	}

	if isHTMXRequest(r) {
		w.Header().Set("HX-Redirect", redirectURL)
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

type moveTimeBlockRequest struct {
	Start  string `json:"start"`
	End    string `json:"end"`
	AllDay bool   `json:"allDay"`
}

func (h *Handler) MoveTimeBlockJSON(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid identifier", http.StatusBadRequest)
		return
	}

	var req moveTimeBlockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json payload", http.StatusBadRequest)
		return
	}

	tb, err := h.timeblocks.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not found") {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "MoveTimeBlockJSON: get", "id", id, "error", err)
		http.Error(w, "unable to load time block", http.StatusInternalServerError)
		return
	}

	tb.IsAllDay = req.AllDay
	if tb.IsAllDay {
		startDate := parseDateTimeOrDate(req.Start, false)
		tb.StartTime = time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, time.UTC)
		if req.End != "" && req.End != req.Start {
			endDate := parseDateTimeOrDate(req.End, false)
			if endDate.After(startDate) {
				endInclusive := endDate.AddDate(0, 0, -1)
				if endInclusive.Before(startDate) {
					endInclusive = startDate
				}
				tb.EndTime = time.Date(endInclusive.Year(), endInclusive.Month(), endInclusive.Day(), 23, 59, 59, 0, time.UTC)
			} else {
				tb.EndTime = time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 23, 59, 59, 0, time.UTC)
			}
		} else {
			tb.EndTime = time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 23, 59, 59, 0, time.UTC)
		}
	} else {
		tb.StartTime = parseDateTimeOrDate(req.Start, false)
		if req.End != "" {
			tb.EndTime = parseDateTimeOrDate(req.End, false)
		}
		if tb.EndTime.Before(tb.StartTime) || tb.EndTime.Equal(tb.StartTime) {
			tb.EndTime = tb.StartTime.Add(1 * time.Hour)
		}
	}

	if err := h.timeblocks.Update(r.Context(), tb); err != nil {
		slog.ErrorContext(r.Context(), "MoveTimeBlockJSON: update", "id", id, "error", err)
		http.Error(w, "unable to update time block", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"id":      tb.ID,
		"start":   tb.StartTime.Format("2006-01-02T15:04:05"),
		"end":     tb.EndTime.Format("2006-01-02T15:04:05"),
		"allDay":  tb.IsAllDay,
	})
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

	if isHTMXRequest(r) {
		if referer := r.Header.Get("Referer"); strings.Contains(referer, "/agenda") {
			w.Header().Set("HX-Redirect", "/agenda")
			w.WriteHeader(http.StatusOK)
			return
		}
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
