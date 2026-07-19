package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
	Tasks []domain.Task
}

type handler struct {
	tasks    *services.TaskService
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
		return err
	}
	defer storeClient.Close()

	taskService := services.NewTaskService(storeClient.Tasks)

	renderer, err := view.NewRenderer()
	if err != nil {
		return err
	}

	staticHandler, err := staticHandler()
	if err != nil {
		return err
	}

	h := &handler{tasks: taskService, renderer: renderer}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", h.home)
	mux.HandleFunc("POST /tasks", h.createTask)
	mux.HandleFunc("DELETE /tasks/{id}", h.deleteTask)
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
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
	case err := <-errCh:
		if err != nil {
			return err
		}
	}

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

func (h *handler) home(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.tasks.List(r.Context())
	if err != nil {
		http.Error(w, "unable to load tasks", http.StatusInternalServerError)
		return
	}

	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Tasks: tasks}); err != nil {
		http.Error(w, "unable to render page", http.StatusInternalServerError)
	}
}

func (h *handler) createTask(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	_, err := h.tasks.Create(r.Context(), r.FormValue("title"))
	if err != nil {
		if errors.Is(err, domain.ErrInvalidTitle) {
			http.Error(w, "title is required", http.StatusUnprocessableEntity)
			return
		}
		http.Error(w, "unable to create task", http.StatusInternalServerError)
		return
	}

	h.renderTaskList(w, r)
}

func (h *handler) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid task identifier", http.StatusBadRequest)
		return
	}

	if err := h.tasks.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to delete task", http.StatusInternalServerError)
		return
	}

	h.renderTaskList(w, r)
}

func (h *handler) renderTaskList(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.tasks.List(r.Context())
	if err != nil {
		http.Error(w, "unable to load tasks", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "task-list", pageData{Title: "Adytum", Tasks: tasks}); err != nil {
			http.Error(w, "unable to render task list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func isHTMXRequest(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}
