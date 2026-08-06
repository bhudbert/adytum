package web

import (
	"log/slog"
	"net/http"

	projectsapp "adytum/internal/core/projects/application"
	identityapp "adytum/internal/shared/identity/application"
	"adytum/internal/view"
)

type pageData struct {
	Title       string
	Page        string
	TaskCount   int
	PersonCount int
}

type Handler struct {
	tasks    *projectsapp.TaskService
	persons  *identityapp.PersonService
	renderer *view.Renderer
}

func NewHandler(tasks *projectsapp.TaskService, persons *identityapp.PersonService, renderer *view.Renderer) *Handler {
	return &Handler{tasks: tasks, persons: persons, renderer: renderer}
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
