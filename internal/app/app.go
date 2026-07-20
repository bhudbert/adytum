package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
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

	Tasks []domain.Task
	Users []domain.User

	TaskCount int
	UserCount int
}

type handler struct {
	tasks    *services.TaskService
	users    *services.UserService
	renderer *view.Renderer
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
	userService := services.NewUserService(storeClient.Users)

	renderer, err := view.NewRenderer()
	if err != nil {
		return fmt.Errorf("init renderer: %w", err)
	}

	staticHandler, err := staticHandler()
	if err != nil {
		return fmt.Errorf("init static handler: %w", err)
	}

	h := &handler{tasks: taskService, users: userService, renderer: renderer}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", h.dashboardPage)
	mux.HandleFunc("GET /tasks", h.tasksPage)
	mux.HandleFunc("GET /tasks/new", h.taskNewPage)
	mux.HandleFunc("POST /tasks", h.createTask)
	mux.HandleFunc("DELETE /tasks/{id}", h.deleteTask)
	mux.HandleFunc("GET /users", h.usersPage)
	mux.HandleFunc("GET /users/new", h.userNewPage)
	mux.HandleFunc("POST /users", h.createUser)
	mux.HandleFunc("DELETE /users/{id}", h.deleteUser)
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

	users, err := h.users.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "dashboardPage: list users", "error", err)
		http.Error(w, "unable to load users", http.StatusInternalServerError)
		return
	}

	if err := h.renderer.Render(w, "home", pageData{
		Title:     "Adytum",
		Page:      "dashboard",
		TaskCount: len(tasks),
		UserCount: len(users),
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

func (h *handler) usersPage(w http.ResponseWriter, r *http.Request) {
	users, err := h.users.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "usersPage: list users", "error", err)
		http.Error(w, "unable to load users", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "users", Users: users}); err != nil {
		slog.ErrorContext(r.Context(), "usersPage: render", "error", err)
		http.Error(w, "unable to render users page", http.StatusInternalServerError)
	}
}

func (h *handler) userNewPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "users-new"}); err != nil {
		slog.ErrorContext(r.Context(), "userNewPage: render", "error", err)
		http.Error(w, "unable to render user form", http.StatusInternalServerError)
	}
}

func (h *handler) createUser(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "createUser: parse form", "error", err)
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	birthDate, err := time.Parse("2006-01-02", r.FormValue("birth_date"))
	if err != nil {
		slog.WarnContext(r.Context(), "createUser: parse birth_date", "value", r.FormValue("birth_date"), "error", err)
		http.Error(w, "invalid birth date", http.StatusBadRequest)
		return
	}

	_, err = h.users.Create(r.Context(), domain.User{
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
		if errors.Is(err, domain.ErrInvalidUserInput) {
			http.Error(w, "user input is incomplete", http.StatusUnprocessableEntity)
			return
		}
		slog.ErrorContext(r.Context(), "createUser: create", "error", err)
		http.Error(w, "unable to create user", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/users", http.StatusSeeOther)
}

func (h *handler) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		slog.WarnContext(r.Context(), "deleteUser: parse id", "raw", r.PathValue("id"), "error", err)
		http.Error(w, "invalid user identifier", http.StatusBadRequest)
		return
	}

	if err := h.users.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "deleteUser: delete", "id", id, "error", err)
		http.Error(w, "unable to delete user", http.StatusInternalServerError)
		return
	}

	h.renderUserList(w, r)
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

func (h *handler) renderUserList(w http.ResponseWriter, r *http.Request) {
	users, err := h.users.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "renderUserList: list users", "error", err)
		http.Error(w, "unable to load users", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "user-list", pageData{Title: "Adytum", Page: "users", Users: users}); err != nil {
			slog.ErrorContext(r.Context(), "renderUserList: render", "error", err)
			http.Error(w, "unable to render user list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/users", http.StatusSeeOther)
}

func isHTMXRequest(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}
