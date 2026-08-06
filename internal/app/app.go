package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"adytum/internal/config"
	"adytum/internal/database"
	"adytum/internal/domain"
	"adytum/internal/services"
	"adytum/internal/view"
)

type pageData struct {
	Title string
	Page  string

	Tasks              []domain.Task
	Persons            []domain.Person
	Projects           []domain.Project
	MetadataTypes      []domain.MetadataType
	MetadataCategories []domain.MetadataCategory
	MetadataTags       []domain.MetadataTag
	Project            domain.Project
	ProjectTags        []domain.MetadataTag
	Task               domain.Task
	Person             domain.Person
	MetadataType       domain.MetadataType
	MetadataCategory   domain.MetadataCategory
	MetadataTag        domain.MetadataTag

	TaskCount   int
	PersonCount int
}

type handler struct {
	tasks              *services.TaskService
	persons            *services.PersonService
	projects           *services.ProjectService
	metadataTypes      *services.MetadataTypeService
	metadataCategories *services.MetadataCategoryService
	metadataTags       *services.MetadataTagService
	renderer           *view.Renderer
}

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	storeClient, err := database.NewClient(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("init database: %w", err)
	}
	defer storeClient.Close()

	taskService := services.NewTaskService(storeClient.Tasks)
	personService := services.NewPersonService(storeClient.Persons)
	projectService := services.NewProjectService(storeClient.Projects)
	metadataTypeService := services.NewMetadataTypeService(storeClient.MetadataTypes)
	metadataCategoryService := services.NewMetadataCategoryService(storeClient.MetadataCategories)
	metadataTagService := services.NewMetadataTagService(storeClient.MetadataTags)

	renderer, err := view.NewRenderer()
	if err != nil {
		return fmt.Errorf("init renderer: %w", err)
	}

	staticHandler, err := staticHandler()
	if err != nil {
		return fmt.Errorf("init static handler: %w", err)
	}

	h := &handler{
		tasks:              taskService,
		persons:            personService,
		projects:           projectService,
		metadataTypes:      metadataTypeService,
		metadataCategories: metadataCategoryService,
		metadataTags:       metadataTagService,
		renderer:           renderer,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", h.dashboardPage)
	mux.HandleFunc("GET /tasks", h.tasksPage)
	mux.HandleFunc("GET /tasks/new", h.taskNewPage)
	mux.HandleFunc("GET /tasks/{id}/edit", h.taskEditPage)
	mux.HandleFunc("POST /tasks", h.createTask)
	mux.HandleFunc("POST /tasks/{id}/update", h.updateTask)
	mux.HandleFunc("PUT /tasks/{id}", h.updateTask)
	mux.HandleFunc("DELETE /tasks/{id}", h.deleteTask)
	mux.HandleFunc("GET /persons", h.personsPage)
	mux.HandleFunc("GET /persons/new", h.personNewPage)
	mux.HandleFunc("GET /persons/{id}/edit", h.personEditPage)
	mux.HandleFunc("POST /persons", h.createPerson)
	mux.HandleFunc("POST /persons/{id}/update", h.updatePerson)
	mux.HandleFunc("PUT /persons/{id}", h.updatePerson)
	mux.HandleFunc("DELETE /persons/{id}", h.deletePerson)
	mux.HandleFunc("GET /projects", h.projectsPage)
	mux.HandleFunc("GET /projects/new", h.projectNewPage)
	mux.HandleFunc("GET /projects/{id}/edit", h.projectEditPage)
	mux.HandleFunc("POST /projects", h.createProject)
	mux.HandleFunc("POST /projects/{id}/update", h.updateProject)
	mux.HandleFunc("PUT /projects/{id}", h.updateProject)
	mux.HandleFunc("DELETE /projects/{id}", h.deleteProject)
	mux.HandleFunc("GET /projects/{id}", h.projectDetailPage)
	mux.HandleFunc("GET /projects/{id}/tasks", h.projectTasksPage)
	mux.HandleFunc("GET /metadata/types", h.metadataTypesPage)
	mux.HandleFunc("GET /metadata/types/new", h.metadataTypeNewPage)
	mux.HandleFunc("GET /metadata/types/{id}/edit", h.metadataTypeEditPage)
	mux.HandleFunc("POST /metadata/types", h.createMetadataType)
	mux.HandleFunc("POST /metadata/types/{id}/update", h.updateMetadataType)
	mux.HandleFunc("PUT /metadata/types/{id}", h.updateMetadataType)
	mux.HandleFunc("DELETE /metadata/types/{id}", h.deleteMetadataType)
	mux.HandleFunc("GET /metadata/categories", h.metadataCategoriesPage)
	mux.HandleFunc("GET /metadata/categories/new", h.metadataCategoryNewPage)
	mux.HandleFunc("GET /metadata/categories/{id}/edit", h.metadataCategoryEditPage)
	mux.HandleFunc("POST /metadata/categories", h.createMetadataCategory)
	mux.HandleFunc("POST /metadata/categories/{id}/update", h.updateMetadataCategory)
	mux.HandleFunc("PUT /metadata/categories/{id}", h.updateMetadataCategory)
	mux.HandleFunc("DELETE /metadata/categories/{id}", h.deleteMetadataCategory)
	mux.HandleFunc("GET /metadata/tags", h.metadataTagsPage)
	mux.HandleFunc("GET /metadata/tags/new", h.metadataTagNewPage)
	mux.HandleFunc("GET /metadata/tags/{id}/edit", h.metadataTagEditPage)
	mux.HandleFunc("POST /metadata/tags", h.createMetadataTag)
	mux.HandleFunc("POST /metadata/tags/{id}/update", h.updateMetadataTag)
	mux.HandleFunc("PUT /metadata/tags/{id}", h.updateMetadataTag)
	mux.HandleFunc("DELETE /metadata/tags/{id}", h.deleteMetadataTag)
	mux.Handle("GET /healthz", http.HandlerFunc(healthz))
	mux.Handle("GET /static/", staticHandler)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("listen and serve: %w", err)
		}
	}()

	slog.Info("server started", "addr", cfg.Addr)

	select {
	case <-ctx.Done():
	case err := <-errCh:
		if err != nil {
			return err
		}
	}

	slog.Info("shutting down server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown http server: %w", err)
	}

	return nil
}

func staticHandler() (http.Handler, error) {
	staticDir, err := view.StaticDir()
	if err != nil {
		return nil, err
	}

	fs := http.FileServer(http.Dir(filepath.Clean(staticDir)))
	return http.StripPrefix("/static/", fs), nil
}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}

func (h *handler) dashboardPage(w http.ResponseWriter, r *http.Request) {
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

func (h *handler) tasksPage(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.tasks.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "tasksPage: list tasks", "error", err)
		http.Error(w, "unable to load tasks", http.StatusInternalServerError)
		return
	}

	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "tasks", Tasks: tasks}); err != nil {
		slog.ErrorContext(r.Context(), "tasksPage: render", "error", err)
		http.Error(w, "unable to render tasks page", http.StatusInternalServerError)
	}
}

func (h *handler) taskNewPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "tasks-new"}); err != nil {
		slog.ErrorContext(r.Context(), "taskNewPage: render", "error", err)
		http.Error(w, "unable to render task form", http.StatusInternalServerError)
	}
}

func (h *handler) taskEditPage(w http.ResponseWriter, r *http.Request) {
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

func (h *handler) createTask(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "createTask: parse form", "error", err)
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	_, err := h.tasks.Create(r.Context(), r.FormValue("title"))
	if err != nil {
		if errors.Is(err, domain.ErrInvalidTitle) {
			http.Error(w, "title is required", http.StatusUnprocessableEntity)
			return
		}
		slog.ErrorContext(r.Context(), "createTask: create", "error", err)
		http.Error(w, "unable to create task", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/tasks", http.StatusSeeOther)
}

func (h *handler) updateTask(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid task identifier", http.StatusBadRequest)
		return
	}

	var input domain.Task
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
		if errors.Is(err, domain.ErrInvalidTitle) {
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

func (h *handler) deleteTask(w http.ResponseWriter, r *http.Request) {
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

func (h *handler) personsPage(w http.ResponseWriter, r *http.Request) {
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

func (h *handler) personNewPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "persons-new"}); err != nil {
		slog.ErrorContext(r.Context(), "personNewPage: render", "error", err)
		http.Error(w, "unable to render person form", http.StatusInternalServerError)
	}
}

func (h *handler) personEditPage(w http.ResponseWriter, r *http.Request) {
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

func (h *handler) createPerson(w http.ResponseWriter, r *http.Request) {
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

	_, err = h.persons.Create(r.Context(), domain.Person{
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
		if errors.Is(err, domain.ErrInvalidPersonInput) {
			http.Error(w, "person input is incomplete", http.StatusUnprocessableEntity)
			return
		}
		slog.ErrorContext(r.Context(), "createPerson: create", "error", err)
		http.Error(w, "unable to create person", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/persons", http.StatusSeeOther)
}

func (h *handler) updatePerson(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid person identifier", http.StatusBadRequest)
		return
	}

	var input domain.Person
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
		if errors.Is(err, domain.ErrInvalidPersonInput) {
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

func (h *handler) deletePerson(w http.ResponseWriter, r *http.Request) {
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

func (h *handler) renderTaskList(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.tasks.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "renderTaskList: list tasks", "error", err)
		http.Error(w, "unable to load tasks", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "task-list", pageData{Title: "Adytum", Page: "tasks", Tasks: tasks}); err != nil {
			slog.ErrorContext(r.Context(), "renderTaskList: render", "error", err)
			http.Error(w, "unable to render task list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/tasks", http.StatusSeeOther)
}

func (h *handler) renderPersonList(w http.ResponseWriter, r *http.Request) {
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

func parsePathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func (h *handler) projectsPage(w http.ResponseWriter, r *http.Request) {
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

func (h *handler) projectNewPage(w http.ResponseWriter, r *http.Request) {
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

func (h *handler) projectEditPage(w http.ResponseWriter, r *http.Request) {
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

func (h *handler) createProject(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "createProject: parse form", "error", err)
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	proj := domain.Project{
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
	}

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
		if errors.Is(err, domain.ErrInvalidProject) {
			http.Error(w, "project input is incomplete", http.StatusUnprocessableEntity)
			return
		}
		slog.ErrorContext(r.Context(), "createProject: create", "error", err)
		http.Error(w, "unable to create project", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/projects", http.StatusSeeOther)
}

func (h *handler) updateProject(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid project identifier", http.StatusBadRequest)
		return
	}

	input := domain.Project{ID: id}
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
		if errors.Is(err, domain.ErrInvalidProject) {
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

func (h *handler) deleteProject(w http.ResponseWriter, r *http.Request) {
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

func (h *handler) projectDetailPage(w http.ResponseWriter, r *http.Request) {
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

func (h *handler) projectTasksPage(w http.ResponseWriter, r *http.Request) {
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

func (h *handler) renderProjectList(w http.ResponseWriter, r *http.Request) {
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

func (h *handler) metadataTypesPage(w http.ResponseWriter, r *http.Request) {
	types, err := h.metadataTypes.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "metadataTypesPage: list metadata types", "error", err)
		http.Error(w, "unable to load metadata types", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-types", MetadataTypes: types}); err != nil {
		slog.ErrorContext(r.Context(), "metadataTypesPage: render", "error", err)
		http.Error(w, "unable to render metadata types page", http.StatusInternalServerError)
	}
}

func (h *handler) metadataTypeNewPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-types-new"}); err != nil {
		slog.ErrorContext(r.Context(), "metadataTypeNewPage: render", "error", err)
		http.Error(w, "unable to render metadata type form", http.StatusInternalServerError)
	}
}

func (h *handler) metadataTypeEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid metadata type identifier", http.StatusBadRequest)
		return
	}
	item, err := h.metadataTypes.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load metadata type", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-types-edit", MetadataType: item}); err != nil {
		http.Error(w, "unable to render metadata type form", http.StatusInternalServerError)
	}
}

func (h *handler) createMetadataType(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "createMetadataType: parse form", "error", err)
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	_, err := h.metadataTypes.Create(r.Context(), domain.MetadataType{
		Name:                  r.FormValue("name"),
		Description:           r.FormValue("description"),
		ApplicableEntityTypes: r.FormValue("applicable_entity_types"),
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "createMetadataType: create", "error", err)
		http.Error(w, "unable to create metadata type", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/metadata/types", http.StatusSeeOther)
}

func (h *handler) updateMetadataType(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid metadata type identifier", http.StatusBadRequest)
		return
	}
	input := domain.MetadataType{ID: id}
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
		input.ApplicableEntityTypes = r.FormValue("applicable_entity_types")
	}
	updated, err := h.metadataTypes.Update(r.Context(), input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to update metadata type", http.StatusInternalServerError)
		return
	}
	if r.Method == http.MethodPut || isJSONRequest(r) {
		writeJSON(w, http.StatusOK, updated)
		return
	}
	http.Redirect(w, r, "/metadata/types", http.StatusSeeOther)
}

func (h *handler) deleteMetadataType(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		slog.WarnContext(r.Context(), "deleteMetadataType: parse id", "raw", r.PathValue("id"), "error", err)
		http.Error(w, "invalid metadata type identifier", http.StatusBadRequest)
		return
	}

	if err := h.metadataTypes.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "deleteMetadataType: delete", "id", id, "error", err)
		http.Error(w, "unable to delete metadata type", http.StatusInternalServerError)
		return
	}

	h.renderMetadataTypeList(w, r)
}

func (h *handler) renderMetadataTypeList(w http.ResponseWriter, r *http.Request) {
	types, err := h.metadataTypes.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "renderMetadataTypeList: list", "error", err)
		http.Error(w, "unable to load metadata types", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "metadata-type-list", pageData{Title: "Adytum", Page: "metadata-types", MetadataTypes: types}); err != nil {
			slog.ErrorContext(r.Context(), "renderMetadataTypeList: render", "error", err)
			http.Error(w, "unable to render metadata type list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/metadata/types", http.StatusSeeOther)
}

func (h *handler) metadataCategoriesPage(w http.ResponseWriter, r *http.Request) {
	categories, err := h.metadataCategories.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "metadataCategoriesPage: list metadata categories", "error", err)
		http.Error(w, "unable to load metadata categories", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-categories", MetadataCategories: categories}); err != nil {
		slog.ErrorContext(r.Context(), "metadataCategoriesPage: render", "error", err)
		http.Error(w, "unable to render metadata categories page", http.StatusInternalServerError)
	}
}

func (h *handler) metadataCategoryNewPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-categories-new"}); err != nil {
		slog.ErrorContext(r.Context(), "metadataCategoryNewPage: render", "error", err)
		http.Error(w, "unable to render metadata category form", http.StatusInternalServerError)
	}
}

func (h *handler) metadataCategoryEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid metadata category identifier", http.StatusBadRequest)
		return
	}
	item, err := h.metadataCategories.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load metadata category", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-categories-edit", MetadataCategory: item}); err != nil {
		http.Error(w, "unable to render metadata category form", http.StatusInternalServerError)
	}
}

func (h *handler) createMetadataCategory(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "createMetadataCategory: parse form", "error", err)
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	_, err := h.metadataCategories.Create(r.Context(), domain.MetadataCategory{
		Name:                  r.FormValue("name"),
		Description:           r.FormValue("description"),
		ApplicableEntityTypes: r.FormValue("applicable_entity_types"),
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "createMetadataCategory: create", "error", err)
		http.Error(w, "unable to create metadata category", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/metadata/categories", http.StatusSeeOther)
}

func (h *handler) updateMetadataCategory(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid metadata category identifier", http.StatusBadRequest)
		return
	}
	input := domain.MetadataCategory{ID: id}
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
		input.ApplicableEntityTypes = r.FormValue("applicable_entity_types")
	}
	updated, err := h.metadataCategories.Update(r.Context(), input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to update metadata category", http.StatusInternalServerError)
		return
	}
	if r.Method == http.MethodPut || isJSONRequest(r) {
		writeJSON(w, http.StatusOK, updated)
		return
	}
	http.Redirect(w, r, "/metadata/categories", http.StatusSeeOther)
}

func (h *handler) deleteMetadataCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		slog.WarnContext(r.Context(), "deleteMetadataCategory: parse id", "raw", r.PathValue("id"), "error", err)
		http.Error(w, "invalid metadata category identifier", http.StatusBadRequest)
		return
	}

	if err := h.metadataCategories.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "deleteMetadataCategory: delete", "id", id, "error", err)
		http.Error(w, "unable to delete metadata category", http.StatusInternalServerError)
		return
	}

	h.renderMetadataCategoryList(w, r)
}

func (h *handler) renderMetadataCategoryList(w http.ResponseWriter, r *http.Request) {
	categories, err := h.metadataCategories.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "renderMetadataCategoryList: list", "error", err)
		http.Error(w, "unable to load metadata categories", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "metadata-category-list", pageData{Title: "Adytum", Page: "metadata-categories", MetadataCategories: categories}); err != nil {
			slog.ErrorContext(r.Context(), "renderMetadataCategoryList: render", "error", err)
			http.Error(w, "unable to render metadata category list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/metadata/categories", http.StatusSeeOther)
}

func (h *handler) metadataTagsPage(w http.ResponseWriter, r *http.Request) {
	tags, err := h.metadataTags.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "metadataTagsPage: list metadata tags", "error", err)
		http.Error(w, "unable to load metadata tags", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-tags", MetadataTags: tags}); err != nil {
		slog.ErrorContext(r.Context(), "metadataTagsPage: render", "error", err)
		http.Error(w, "unable to render metadata tags page", http.StatusInternalServerError)
	}
}

func (h *handler) metadataTagNewPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-tags-new"}); err != nil {
		slog.ErrorContext(r.Context(), "metadataTagNewPage: render", "error", err)
		http.Error(w, "unable to render metadata tag form", http.StatusInternalServerError)
	}
}

func (h *handler) metadataTagEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid metadata tag identifier", http.StatusBadRequest)
		return
	}
	item, err := h.metadataTags.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load metadata tag", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-tags-edit", MetadataTag: item}); err != nil {
		http.Error(w, "unable to render metadata tag form", http.StatusInternalServerError)
	}
}

func (h *handler) createMetadataTag(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "createMetadataTag: parse form", "error", err)
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	_, err := h.metadataTags.Create(r.Context(), domain.MetadataTag{
		Name:                  r.FormValue("name"),
		Description:           r.FormValue("description"),
		ApplicableEntityTypes: r.FormValue("applicable_entity_types"),
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "createMetadataTag: create", "error", err)
		http.Error(w, "unable to create metadata tag", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/metadata/tags", http.StatusSeeOther)
}

func (h *handler) updateMetadataTag(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid metadata tag identifier", http.StatusBadRequest)
		return
	}
	input := domain.MetadataTag{ID: id}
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
		input.ApplicableEntityTypes = r.FormValue("applicable_entity_types")
	}
	updated, err := h.metadataTags.Update(r.Context(), input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to update metadata tag", http.StatusInternalServerError)
		return
	}
	if r.Method == http.MethodPut || isJSONRequest(r) {
		writeJSON(w, http.StatusOK, updated)
		return
	}
	http.Redirect(w, r, "/metadata/tags", http.StatusSeeOther)
}

func (h *handler) deleteMetadataTag(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		slog.WarnContext(r.Context(), "deleteMetadataTag: parse id", "raw", r.PathValue("id"), "error", err)
		http.Error(w, "invalid metadata tag identifier", http.StatusBadRequest)
		return
	}

	if err := h.metadataTags.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "deleteMetadataTag: delete", "id", id, "error", err)
		http.Error(w, "unable to delete metadata tag", http.StatusInternalServerError)
		return
	}

	h.renderMetadataTagList(w, r)
}

func (h *handler) renderMetadataTagList(w http.ResponseWriter, r *http.Request) {
	tags, err := h.metadataTags.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "renderMetadataTagList: list", "error", err)
		http.Error(w, "unable to load metadata tags", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "metadata-tag-list", pageData{Title: "Adytum", Page: "metadata-tags", MetadataTags: tags}); err != nil {
			slog.ErrorContext(r.Context(), "renderMetadataTagList: render", "error", err)
			http.Error(w, "unable to render metadata tag list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/metadata/tags", http.StatusSeeOther)
}
