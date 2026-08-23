package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"adytum/internal/config"
	agendaweb "adytum/internal/core/agenda/adapters/in/web"
	agendapostgres "adytum/internal/core/agenda/adapters/out/postgres"
	agendaapp "adytum/internal/core/agenda/application"
	projectsweb "adytum/internal/core/projects/adapters/in/web"
	projectspostgres "adytum/internal/core/projects/adapters/out/postgres"
	projectsapp "adytum/internal/core/projects/application"
	classificationweb "adytum/internal/shared/classification/adapters/in/web"
	classificationpostgres "adytum/internal/shared/classification/adapters/out/postgres"
	classificationapp "adytum/internal/shared/classification/application"
	identityweb "adytum/internal/shared/identity/adapters/in/web"
	identitypostgres "adytum/internal/shared/identity/adapters/out/postgres"
	identityapp "adytum/internal/shared/identity/application"
	"adytum/internal/shared/postgres"
	"adytum/internal/view"
	"database/sql"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("init database: %w", err)
	}
	defer db.Close()

	if err := runMigrations(ctx, db); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	taskRepo := projectspostgres.NewTaskRepository(db)
	personRepo := identitypostgres.NewPersonRepository(db)
	projectRepo := projectspostgres.NewProjectRepository(db)
	metadataTypeRepo := classificationpostgres.NewMetadataTypeRepository(db)
	metadataCategoryRepo := classificationpostgres.NewMetadataCategoryRepository(db)
	metadataTagRepo := classificationpostgres.NewMetadataTagRepository(db)

	taskService := projectsapp.NewTaskService(taskRepo)
	personService := identityapp.NewPersonService(personRepo)
	projectService := projectsapp.NewProjectService(projectRepo)
	metadataTypeService := classificationapp.NewMetadataTypeService(metadataTypeRepo)
	metadataCategoryService := classificationapp.NewMetadataCategoryService(metadataCategoryRepo)
	metadataTagService := classificationapp.NewMetadataTagService(metadataTagRepo)
	timeBlockService := agendaapp.NewTimeBlockService(agendapostgres.NewTimeBlockRepository(db))

	renderer, err := view.NewRenderer()
	if err != nil {
		return fmt.Errorf("init renderer: %w", err)
	}

	staticH, err := staticHandler()
	if err != nil {
		return fmt.Errorf("init static handler: %w", err)
	}

	mux := buildMux(
		renderer,
		staticH,
		taskService,
		personService,
		projectService,
		metadataTypeService,
		metadataCategoryService,
		metadataTagService,
		timeBlockService,
	)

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

func buildMux(
	renderer *view.Renderer,
	staticH http.Handler,
	taskService *projectsapp.TaskService,
	personService *identityapp.PersonService,
	projectService *projectsapp.ProjectService,
	metadataTypeService *classificationapp.MetadataTypeService,
	metadataCategoryService *classificationapp.MetadataCategoryService,
	metadataTagService *classificationapp.MetadataTagService,
	timeBlockService *agendaapp.TimeBlockService,
) *http.ServeMux {
	agendaHandler := agendaweb.NewHandler(taskService, personService, projectService, timeBlockService, renderer)
	projectsHandler := projectsweb.NewHandler(taskService, projectService, metadataTypeService, metadataCategoryService, metadataTagService, renderer)
	identityHandler := identityweb.NewHandler(personService, renderer)
	classificationHandler := classificationweb.NewHandler(metadataTypeService, metadataCategoryService, metadataTagService, renderer)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", agendaHandler.DashboardPage)
	mux.HandleFunc("GET /timeblocks", agendaHandler.TimeBlocksPage)
	mux.HandleFunc("GET /agenda", agendaHandler.AgendaPage)
	mux.HandleFunc("GET /api/timeblocks", agendaHandler.GetTimeBlocksJSON)
	mux.HandleFunc("GET /timeblocks/new", agendaHandler.TimeBlockNewPage)
	mux.HandleFunc("GET /timeblocks/{id}/edit", agendaHandler.TimeBlockEditPage)
	mux.HandleFunc("POST /timeblocks", agendaHandler.CreateTimeBlock)
	mux.HandleFunc("POST /timeblocks/{id}/update", agendaHandler.UpdateTimeBlock)
	mux.HandleFunc("PUT /timeblocks/{id}", agendaHandler.UpdateTimeBlock)
	mux.HandleFunc("DELETE /timeblocks/{id}", agendaHandler.DeleteTimeBlock)
	mux.HandleFunc("GET /tasks", projectsHandler.TasksPage)
	mux.HandleFunc("GET /tasks/new", projectsHandler.TaskNewPage)
	mux.HandleFunc("GET /tasks/{id}/edit", projectsHandler.TaskEditPage)
	mux.HandleFunc("POST /tasks", projectsHandler.CreateTask)
	mux.HandleFunc("POST /tasks/{id}/update", projectsHandler.UpdateTask)
	mux.HandleFunc("PUT /tasks/{id}", projectsHandler.UpdateTask)
	mux.HandleFunc("DELETE /tasks/{id}", projectsHandler.DeleteTask)
	mux.HandleFunc("GET /persons", identityHandler.PersonsPage)
	mux.HandleFunc("GET /persons/new", identityHandler.PersonNewPage)
	mux.HandleFunc("GET /persons/{id}/edit", identityHandler.PersonEditPage)
	mux.HandleFunc("POST /persons", identityHandler.CreatePerson)
	mux.HandleFunc("POST /persons/{id}/update", identityHandler.UpdatePerson)
	mux.HandleFunc("PUT /persons/{id}", identityHandler.UpdatePerson)
	mux.HandleFunc("DELETE /persons/{id}", identityHandler.DeletePerson)
	mux.HandleFunc("GET /projects", projectsHandler.ProjectsPage)
	mux.HandleFunc("GET /projects/new", projectsHandler.ProjectNewPage)
	mux.HandleFunc("GET /projects/{id}/edit", projectsHandler.ProjectEditPage)
	mux.HandleFunc("POST /projects", projectsHandler.CreateProject)
	mux.HandleFunc("POST /projects/{id}/update", projectsHandler.UpdateProject)
	mux.HandleFunc("PUT /projects/{id}", projectsHandler.UpdateProject)
	mux.HandleFunc("DELETE /projects/{id}", projectsHandler.DeleteProject)
	mux.HandleFunc("GET /projects/{id}", projectsHandler.ProjectDetailPage)
	mux.HandleFunc("GET /projects/{id}/tasks", projectsHandler.ProjectTasksPage)
	mux.HandleFunc("GET /metadata/types", classificationHandler.MetadataTypesPage)
	mux.HandleFunc("GET /metadata/types/new", classificationHandler.MetadataTypeNewPage)
	mux.HandleFunc("GET /metadata/types/{id}/edit", classificationHandler.MetadataTypeEditPage)
	mux.HandleFunc("POST /metadata/types", classificationHandler.CreateMetadataType)
	mux.HandleFunc("POST /metadata/types/{id}/update", classificationHandler.UpdateMetadataType)
	mux.HandleFunc("PUT /metadata/types/{id}", classificationHandler.UpdateMetadataType)
	mux.HandleFunc("DELETE /metadata/types/{id}", classificationHandler.DeleteMetadataType)
	mux.HandleFunc("GET /metadata/categories", classificationHandler.MetadataCategoriesPage)
	mux.HandleFunc("GET /metadata/categories/new", classificationHandler.MetadataCategoryNewPage)
	mux.HandleFunc("GET /metadata/categories/{id}/edit", classificationHandler.MetadataCategoryEditPage)
	mux.HandleFunc("POST /metadata/categories", classificationHandler.CreateMetadataCategory)
	mux.HandleFunc("POST /metadata/categories/{id}/update", classificationHandler.UpdateMetadataCategory)
	mux.HandleFunc("PUT /metadata/categories/{id}", classificationHandler.UpdateMetadataCategory)
	mux.HandleFunc("DELETE /metadata/categories/{id}", classificationHandler.DeleteMetadataCategory)
	mux.HandleFunc("GET /metadata/tags", classificationHandler.MetadataTagsPage)
	mux.HandleFunc("GET /metadata/tags/new", classificationHandler.MetadataTagNewPage)
	mux.HandleFunc("GET /metadata/tags/{id}/edit", classificationHandler.MetadataTagEditPage)
	mux.HandleFunc("POST /metadata/tags", classificationHandler.CreateMetadataTag)
	mux.HandleFunc("POST /metadata/tags/{id}/update", classificationHandler.UpdateMetadataTag)
	mux.HandleFunc("PUT /metadata/tags/{id}", classificationHandler.UpdateMetadataTag)
	mux.HandleFunc("DELETE /metadata/tags/{id}", classificationHandler.DeleteMetadataTag)
	mux.HandleFunc("GET /healthz", healthz)
	mux.Handle("GET /static/", staticH)

	return mux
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

func runMigrations(ctx context.Context, db *sql.DB) error {
	if err := agendapostgres.EnsureTimeBlockSchema(ctx, db); err != nil {
		return err
	}
	if err := classificationpostgres.EnsureMetadataTypeSchema(ctx, db); err != nil {
		return err
	}
	if err := classificationpostgres.EnsureMetadataCategorySchema(ctx, db); err != nil {
		return err
	}
	if err := classificationpostgres.EnsureMetadataTagSchema(ctx, db); err != nil {
		return err
	}
	if err := projectspostgres.EnsureProjectSchema(ctx, db); err != nil {
		return err
	}
	if err := projectspostgres.EnsureTaskSchema(ctx, db); err != nil {
		return err
	}
	if err := identitypostgres.EnsurePersonSchema(ctx, db); err != nil {
		return err
	}
	return nil
}
