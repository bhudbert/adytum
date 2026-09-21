package web

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	projectsapp "adytum/internal/core/projects/application"
	projectsdomain "adytum/internal/core/projects/domain"
	classificationapp "adytum/internal/shared/classification/application"
	classificationdomain "adytum/internal/shared/classification/domain"
	"adytum/internal/view"
)

type pageData struct {
	Title              string
	Page               string
	Tasks              []projectsdomain.Task
	Projects           []projectsdomain.Project
	SelectedProjectID  int64
	MetadataTypes      []classificationdomain.MetadataType
	MetadataCategories []classificationdomain.MetadataCategory
	Project            projectsdomain.Project
	ProjectTags        []classificationdomain.MetadataTag
	Task               projectsdomain.Task
}

type Handler struct {
	tasks              *projectsapp.TaskService
	projects           *projectsapp.ProjectService
	metadataTypes      *classificationapp.MetadataTypeService
	metadataCategories *classificationapp.MetadataCategoryService
	metadataTags       *classificationapp.MetadataTagService
	renderer           *view.Renderer
}

func NewHandler(
	tasks *projectsapp.TaskService,
	projects *projectsapp.ProjectService,
	metadataTypes *classificationapp.MetadataTypeService,
	metadataCategories *classificationapp.MetadataCategoryService,
	metadataTags *classificationapp.MetadataTagService,
	renderer *view.Renderer,
) *Handler {
	return &Handler{
		tasks:              tasks,
		projects:           projects,
		metadataTypes:      metadataTypes,
		metadataCategories: metadataCategories,
		metadataTags:       metadataTags,
		renderer:           renderer,
	}
}

func (h *Handler) TasksPage(w http.ResponseWriter, r *http.Request) {
	projectIDStr := strings.TrimSpace(r.URL.Query().Get("project_id"))
	var projectID int64
	if projectIDStr != "" && projectIDStr != "0" {
		projectID, _ = strconv.ParseInt(projectIDStr, 10, 64)
	}

	var tasks []projectsdomain.Task
	var err error
	if projectID > 0 {
		tasks, err = h.tasks.ListByProject(r.Context(), projectID)
	} else {
		tasks, err = h.tasks.List(r.Context())
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "tasksPage: list tasks", "error", err)
		http.Error(w, "unable to load tasks", http.StatusInternalServerError)
		return
	}

	projects, err := h.projects.List(r.Context())
	if err != nil {
		slog.WarnContext(r.Context(), "tasksPage: list projects", "error", err)
	}

	data := pageData{
		Title:             "Adytum",
		Page:              "tasks",
		Tasks:             tasks,
		Projects:          projects,
		SelectedProjectID: projectID,
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "task-list", data); err != nil {
			slog.ErrorContext(r.Context(), "tasksPage: render partial", "error", err)
			http.Error(w, "unable to render task list", http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(r.Context(), "tasksPage: render", "error", err)
		http.Error(w, "unable to render tasks page", http.StatusInternalServerError)
	}
}

func (h *Handler) TaskNewPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "tasks-new"}); err != nil {
		slog.ErrorContext(r.Context(), "taskNewPage: render", "error", err)
		http.Error(w, "unable to render task form", http.StatusInternalServerError)
	}
}

func (h *Handler) TaskEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid task identifier", http.StatusBadRequest)
		return
	}
	task, err := h.tasks.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load task", http.StatusInternalServerError)
		return
	}
	types, err := h.metadataTypes.ListForEntity(r.Context(), "task")
	if err != nil {
		http.Error(w, "unable to load metadata types", http.StatusInternalServerError)
		return
	}
	categories, err := h.metadataCategories.ListForEntity(r.Context(), "task")
	if err != nil {
		http.Error(w, "unable to load metadata categories", http.StatusInternalServerError)
		return
	}
	projects, err := h.projects.List(r.Context())
	if err != nil {
		http.Error(w, "unable to load projects", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "tasks-edit", Task: task, MetadataTypes: types, MetadataCategories: categories, Projects: projects}); err != nil {
		http.Error(w, "unable to render task form", http.StatusInternalServerError)
	}
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "createTask: parse form", "error", err)
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	_, err := h.tasks.Create(r.Context(), r.FormValue("title"))
	if err != nil {
		if errors.Is(err, projectsdomain.ErrInvalidTitle) {
			http.Error(w, "title is required", http.StatusUnprocessableEntity)
			return
		}
		slog.ErrorContext(r.Context(), "createTask: create", "error", err)
		http.Error(w, "unable to create task", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/tasks", http.StatusSeeOther)
}

func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid task identifier", http.StatusBadRequest)
		return
	}

	var input projectsdomain.Task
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
		if raw := r.FormValue("project_id"); raw != "" {
			if v, err := strconv.ParseInt(raw, 10, 64); err == nil {
				input.ProjectID = v
			}
		}
		if raw := r.FormValue("type_id"); raw != "" {
			if v, err := strconv.ParseInt(raw, 10, 64); err == nil {
				input.TypeID = v
			}
		}
		if raw := r.FormValue("category_id"); raw != "" {
			if v, err := strconv.ParseInt(raw, 10, 64); err == nil {
				input.CategoryID = v
			}
		}
	}

	updated, err := h.tasks.Update(r.Context(), input)
	if err != nil {
		if errors.Is(err, projectsdomain.ErrInvalidTitle) {
			http.Error(w, "title is required", http.StatusUnprocessableEntity)
			return
		}
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to update task", http.StatusInternalServerError)
		return
	}

	if r.Method == http.MethodPut || isJSONRequest(r) {
		writeJSON(w, http.StatusOK, updated)
		return
	}
	http.Redirect(w, r, "/tasks", http.StatusSeeOther)
}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		slog.WarnContext(r.Context(), "deleteTask: parse id", "raw", r.PathValue("id"), "error", err)
		http.Error(w, "invalid task identifier", http.StatusBadRequest)
		return
	}

	if err := h.tasks.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "deleteTask: delete", "id", id, "error", err)
		http.Error(w, "unable to delete task", http.StatusInternalServerError)
		return
	}

	h.renderTaskList(w, r)
}

func (h *Handler) ProjectsPage(w http.ResponseWriter, r *http.Request) {
	projects, err := h.projects.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "projectsPage: list projects", "error", err)
		http.Error(w, "unable to load projects", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "projects", Projects: projects}); err != nil {
		slog.ErrorContext(r.Context(), "projectsPage: render", "error", err)
		http.Error(w, "unable to render projects page", http.StatusInternalServerError)
	}
}

func (h *Handler) ProjectNewPage(w http.ResponseWriter, r *http.Request) {
	types, err := h.metadataTypes.ListForEntity(r.Context(), "project")
	if err != nil {
		slog.ErrorContext(r.Context(), "projectNewPage: list metadata types", "error", err)
		http.Error(w, "unable to load metadata types", http.StatusInternalServerError)
		return
	}
	categories, err := h.metadataCategories.ListForEntity(r.Context(), "project")
	if err != nil {
		slog.ErrorContext(r.Context(), "projectNewPage: list metadata categories", "error", err)
		http.Error(w, "unable to load metadata categories", http.StatusInternalServerError)
		return
	}

	if err := h.renderer.Render(w, "home", pageData{
		Title:              "Adytum",
		Page:               "projects-new",
		MetadataTypes:      types,
		MetadataCategories: categories,
	}); err != nil {
		slog.ErrorContext(r.Context(), "projectNewPage: render", "error", err)
		http.Error(w, "unable to render project form", http.StatusInternalServerError)
	}
}

func (h *Handler) ProjectEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid project identifier", http.StatusBadRequest)
		return
	}
	project, err := h.projects.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load project", http.StatusInternalServerError)
		return
	}
	types, err := h.metadataTypes.ListForEntity(r.Context(), "project")
	if err != nil {
		http.Error(w, "unable to load metadata types", http.StatusInternalServerError)
		return
	}
	categories, err := h.metadataCategories.ListForEntity(r.Context(), "project")
	if err != nil {
		http.Error(w, "unable to load metadata categories", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "projects-edit", Project: project, MetadataTypes: types, MetadataCategories: categories}); err != nil {
		http.Error(w, "unable to render project form", http.StatusInternalServerError)
	}
}

func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "createProject: parse form", "error", err)
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	proj := projectsdomain.Project{Name: r.FormValue("name"), Description: r.FormValue("description")}
	if r.FormValue("type_id") != "" {
		if typeID, err := strconv.ParseInt(r.FormValue("type_id"), 10, 64); err == nil {
			proj.TypeID = typeID
		}
	}
	if r.FormValue("category_id") != "" {
		if catID, err := strconv.ParseInt(r.FormValue("category_id"), 10, 64); err == nil {
			proj.CategoryID = catID
		}
	}

	_, err := h.projects.Create(r.Context(), proj)
	if err != nil {
		if errors.Is(err, projectsdomain.ErrInvalidProject) {
			http.Error(w, "project input is incomplete", http.StatusUnprocessableEntity)
			return
		}
		slog.ErrorContext(r.Context(), "createProject: create", "error", err)
		http.Error(w, "unable to create project", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/projects", http.StatusSeeOther)
}

func (h *Handler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid project identifier", http.StatusBadRequest)
		return
	}

	input := projectsdomain.Project{ID: id}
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
		input.Name = r.FormValue("name")
		input.Description = r.FormValue("description")
		if raw := r.FormValue("type_id"); raw != "" {
			if v, err := strconv.ParseInt(raw, 10, 64); err == nil {
				input.TypeID = v
			}
		}
		if raw := r.FormValue("category_id"); raw != "" {
			if v, err := strconv.ParseInt(raw, 10, 64); err == nil {
				input.CategoryID = v
			}
		}
	}

	updated, err := h.projects.Update(r.Context(), input)
	if err != nil {
		if errors.Is(err, projectsdomain.ErrInvalidProject) {
			http.Error(w, "project input is incomplete", http.StatusUnprocessableEntity)
			return
		}
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to update project", http.StatusInternalServerError)
		return
	}

	if r.Method == http.MethodPut || isJSONRequest(r) {
		writeJSON(w, http.StatusOK, updated)
		return
	}
	http.Redirect(w, r, "/projects", http.StatusSeeOther)
}

func (h *Handler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		slog.WarnContext(r.Context(), "deleteProject: parse id", "raw", r.PathValue("id"), "error", err)
		http.Error(w, "invalid project identifier", http.StatusBadRequest)
		return
	}

	if err := h.projects.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "deleteProject: delete", "id", id, "error", err)
		http.Error(w, "unable to delete project", http.StatusInternalServerError)
		return
	}

	h.renderProjectList(w, r)
}

func (h *Handler) ProjectDetailPage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		slog.WarnContext(r.Context(), "projectDetailPage: parse id", "raw", r.PathValue("id"), "error", err)
		http.Error(w, "invalid project identifier", http.StatusBadRequest)
		return
	}

	project, err := h.projects.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "projectDetailPage: find", "id", id, "error", err)
		http.Error(w, "unable to load project", http.StatusInternalServerError)
		return
	}

	tasks, err := h.tasks.ListByProject(r.Context(), id)
	if err != nil {
		slog.ErrorContext(r.Context(), "projectDetailPage: list tasks", "error", err)
		http.Error(w, "unable to load project tasks", http.StatusInternalServerError)
		return
	}

	tags, err := h.metadataTags.FindEntityTags(r.Context(), "project", id)
	if err != nil {
		slog.ErrorContext(r.Context(), "projectDetailPage: find tags", "error", err)
		http.Error(w, "unable to load project tags", http.StatusInternalServerError)
		return
	}

	if err := h.renderer.Render(w, "home", pageData{Title: project.Name, Page: "project-detail", Tasks: tasks, Project: project, ProjectTags: tags}); err != nil {
		slog.ErrorContext(r.Context(), "projectDetailPage: render", "error", err)
		http.Error(w, "unable to render project detail", http.StatusInternalServerError)
	}
}

func (h *Handler) ProjectTasksPage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		slog.WarnContext(r.Context(), "projectTasksPage: parse id", "raw", r.PathValue("id"), "error", err)
		http.Error(w, "invalid project identifier", http.StatusBadRequest)
		return
	}

	tasks, err := h.tasks.ListByProject(r.Context(), id)
	if err != nil {
		slog.ErrorContext(r.Context(), "projectTasksPage: list tasks", "error", err)
		http.Error(w, "unable to load project tasks", http.StatusInternalServerError)
		return
	}

	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "project-tasks", Tasks: tasks}); err != nil {
		slog.ErrorContext(r.Context(), "projectTasksPage: render", "error", err)
		http.Error(w, "unable to render project tasks", http.StatusInternalServerError)
	}
}

func (h *Handler) renderTaskList(w http.ResponseWriter, r *http.Request) {
	projectIDStr := strings.TrimSpace(r.URL.Query().Get("project_id"))
	if projectIDStr == "" {
		projectIDStr = strings.TrimSpace(r.FormValue("project_id"))
	}
	var projectID int64
	if projectIDStr != "" && projectIDStr != "0" {
		projectID, _ = strconv.ParseInt(projectIDStr, 10, 64)
	}

	var tasks []projectsdomain.Task
	var err error
	if projectID > 0 {
		tasks, err = h.tasks.ListByProject(r.Context(), projectID)
	} else {
		tasks, err = h.tasks.List(r.Context())
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "renderTaskList: list tasks", "error", err)
		http.Error(w, "unable to load tasks", http.StatusInternalServerError)
		return
	}

	projects, _ := h.projects.List(r.Context())

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "task-list", pageData{Title: "Adytum", Page: "tasks", Tasks: tasks, Projects: projects, SelectedProjectID: projectID}); err != nil {
			slog.ErrorContext(r.Context(), "renderTaskList: render", "error", err)
			http.Error(w, "unable to render task list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/tasks", http.StatusSeeOther)
}

func (h *Handler) renderProjectList(w http.ResponseWriter, r *http.Request) {
	projects, err := h.projects.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "renderProjectList: list projects", "error", err)
		http.Error(w, "unable to load projects", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "project-list", pageData{Title: "Adytum", Page: "projects", Projects: projects}); err != nil {
			slog.ErrorContext(r.Context(), "renderProjectList: render", "error", err)
			http.Error(w, "unable to render project list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/projects", http.StatusSeeOther)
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
