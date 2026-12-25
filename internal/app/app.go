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
	agendasqlite "adytum/internal/core/agenda/adapters/out/sqlite"
	agendaapp "adytum/internal/core/agenda/application"
	agendadomain "adytum/internal/core/agenda/domain"
	documentsweb "adytum/internal/core/documents/adapters/in/web"
	documentsaudio "adytum/internal/core/documents/adapters/out/audio"
	documentspostgres "adytum/internal/core/documents/adapters/out/postgres"
	documentssqlite "adytum/internal/core/documents/adapters/out/sqlite"
	documentsapp "adytum/internal/core/documents/application"
	documentsdomain "adytum/internal/core/documents/domain"
	notesweb "adytum/internal/core/notes/adapters/in/web"
	notespostgres "adytum/internal/core/notes/adapters/out/postgres"
	notessqlite "adytum/internal/core/notes/adapters/out/sqlite"
	notesapp "adytum/internal/core/notes/application"
	notesdomain "adytum/internal/core/notes/domain"
	knowledgeweb "adytum/internal/core/knowledge/adapters/in/web"
	knowledgepostgres "adytum/internal/core/knowledge/adapters/out/postgres"
	knowledgesqlite "adytum/internal/core/knowledge/adapters/out/sqlite"
	knowledgeapp "adytum/internal/core/knowledge/application"
	knowledgedomain "adytum/internal/core/knowledge/domain"
	projectsweb "adytum/internal/core/projects/adapters/in/web"
	projectspostgres "adytum/internal/core/projects/adapters/out/postgres"
	projectssqlite "adytum/internal/core/projects/adapters/out/sqlite"
	projectsapp "adytum/internal/core/projects/application"
	projectsdomain "adytum/internal/core/projects/domain"
	classificationweb "adytum/internal/shared/classification/adapters/in/web"
	classificationpostgres "adytum/internal/shared/classification/adapters/out/postgres"
	classificationsqlite "adytum/internal/shared/classification/adapters/out/sqlite"
	classificationapp "adytum/internal/shared/classification/application"
	classificationdomain "adytum/internal/shared/classification/domain"
	contactsweb "adytum/internal/shared/contacts/adapters/in/web"
	contactspostgres "adytum/internal/shared/contacts/adapters/out/postgres"
	contactssqlite "adytum/internal/shared/contacts/adapters/out/sqlite"
	contactsapp "adytum/internal/shared/contacts/application"
	contactsdomain "adytum/internal/shared/contacts/domain"
	identityweb "adytum/internal/shared/identity/adapters/in/web"
	identitypostgres "adytum/internal/shared/identity/adapters/out/postgres"
	identitysqlite "adytum/internal/shared/identity/adapters/out/sqlite"
	identityapp "adytum/internal/shared/identity/application"
	identitydomain "adytum/internal/shared/identity/domain"
	syncapi "adytum/internal/core/sync/adapters/in/api"
	syncweb "adytum/internal/core/sync/adapters/in/web"
	synchttp "adytum/internal/core/sync/adapters/out/http_client"
	syncpostgres "adytum/internal/core/sync/adapters/out/postgres"
	syncsqlite "adytum/internal/core/sync/adapters/out/sqlite"
	syncapp "adytum/internal/core/sync/application"
	syncdomain "adytum/internal/core/sync/domain"
	practicalweb "adytum/internal/core/practical/adapters/in/web"
	practicalpostgres "adytum/internal/core/practical/adapters/out/postgres"
	practicalsqlite "adytum/internal/core/practical/adapters/out/sqlite"
	practicalapp "adytum/internal/core/practical/application"
	practicaldomain "adytum/internal/core/practical/domain"
	authweb "adytum/internal/shared/auth/adapters/in/web"
	authpostgres "adytum/internal/shared/auth/adapters/out/postgres"
	authsqlite "adytum/internal/shared/auth/adapters/out/sqlite"
	authapp "adytum/internal/shared/auth/application"
	authdomain "adytum/internal/shared/auth/domain"
	"adytum/internal/shared/postgres"
	"adytum/internal/shared/sqlite"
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

	var db *sql.DB
	var (
		taskRepo        projectsdomain.TaskRepository
		personRepo      contactsdomain.PersonRepository
		identityOrgRepo identitydomain.OrganizationRepository
		projectRepo     projectsdomain.ProjectRepository
	)
	var metadataTypeRepo classificationdomain.MetadataTypeRepository
	var metadataCategoryRepo classificationdomain.MetadataCategoryRepository
	var metadataTagRepo classificationdomain.MetadataTagRepository
	var categoryFieldRepo classificationdomain.FieldDefinitionRepository
	var timeBlockRepo agendadomain.TimeBlockRepository
	var noteEntryRepo notesdomain.KnowledgeEntryRepository
	var noteFieldDefRepo notesdomain.CategoryFieldDefinitionRepository
	var notePropertyRepo notesdomain.EntryPropertyValueRepository
	var noteLinkRepo notesdomain.KnowledgeLinkRepository
	var noteCourseRepo notesdomain.CourseRepository
	var revisionSubjectRepo notesdomain.RevisionSubjectRepository
	var revisionCardRepo notesdomain.RevisionCardRepository
	var knowledgeEntryRepo knowledgedomain.KnowledgeEntryRepository
	var knowledgeHierarchyRepo knowledgedomain.KnowledgeHierarchyRepository
	var knowledgeDomainRepo knowledgedomain.KnowledgeDomainRepository
	var shoppingRepo practicaldomain.ShoppingRepository
	var documentRepo documentsdomain.DocumentRepository
	var audioRepo documentsdomain.AudioRepository
	var albumRepo documentsdomain.AlbumRepository
	var entryAudioRepo documentsdomain.EntryAudioRepository
	var syncLogRepo syncdomain.SyncLogRepository
	var syncStateRepo syncdomain.SyncStateRepository
	var syncDataRepo syncdomain.SyncDataRepository
	var userRepo authdomain.UserRepository
	var deviceRepo authdomain.DeviceRepository
	var sessionRepo authdomain.SessionRepository

	if cfg.DBDriver == "postgres" {
		slog.Info("initializing PostgreSQL connection", "url", cfg.DatabaseURL)
		var err error
		db, err = postgres.Open(ctx, cfg.DatabaseURL)
		if err != nil {
			return fmt.Errorf("init postgres database: %w", err)
		}
		if err := runPostgresMigrations(ctx, db); err != nil {
			_ = db.Close()
			return fmt.Errorf("run postgres migrations: %w", err)
		}

		taskRepo = projectspostgres.NewTaskRepository(db)
		personRepo = contactspostgres.NewPersonRepository(db)
		identityOrgRepo = identitypostgres.NewOrganizationRepository(db)
		projectRepo = projectspostgres.NewProjectRepository(db)
		metadataTypeRepo = classificationpostgres.NewMetadataTypeRepository(db)
		metadataCategoryRepo = classificationpostgres.NewMetadataCategoryRepository(db)
		metadataTagRepo = classificationpostgres.NewMetadataTagRepository(db)
		categoryFieldRepo = classificationpostgres.NewCategoryFieldRepository(db)
		timeBlockRepo = agendapostgres.NewTimeBlockRepository(db)
		noteEntryRepo = notespostgres.NewKnowledgeEntryRepository(db)
		noteFieldDefRepo = notespostgres.NewCategoryFieldDefinitionRepository(db)
		notePropertyRepo = notespostgres.NewEntryPropertyValueRepository(db)
		noteLinkRepo = notespostgres.NewKnowledgeLinkRepository(db)
		noteCourseRepo = notespostgres.NewCourseRepository(db)
		revisionSubjectRepo = notespostgres.NewRevisionSubjectRepository(db)
		revisionCardRepo = notespostgres.NewRevisionCardRepository(db)
		knowledgeEntryRepo = knowledgepostgres.NewKnowledgeEntryRepository(db)
		knowledgeHierarchyRepo = knowledgepostgres.NewKnowledgeHierarchyRepository(db)
		knowledgeDomainRepo = knowledgepostgres.NewKnowledgeDomainRepository(db)
		shoppingRepo = practicalpostgres.NewShoppingRepository(db)
		documentRepo = documentspostgres.NewDocumentRepository(db)
		audioRepo = documentspostgres.NewAudioRepository(db)
		albumRepo = documentspostgres.NewAlbumRepository(db)
		entryAudioRepo = documentspostgres.NewEntryAudioRepository(db)

		pgSyncRepo := syncpostgres.NewSyncRepository(db)
		syncLogRepo = pgSyncRepo
		syncStateRepo = pgSyncRepo
		syncDataRepo = pgSyncRepo

		userRepo = authpostgres.NewUserRepository(db)
		deviceRepo = authpostgres.NewDeviceRepository(db)
		sessionRepo = authpostgres.NewSessionRepository(db)
	} else {
		slog.Info("initializing SQLite connection", "path", cfg.DBPath)
		var err error
		db, err = sqlite.Open(ctx, cfg.DBPath)
		if err != nil {
			return fmt.Errorf("init sqlite database: %w", err)
		}
		if err := runSQLiteMigrations(ctx, db); err != nil {
			_ = db.Close()
			return fmt.Errorf("run sqlite migrations: %w", err)
		}

		taskRepo = projectssqlite.NewTaskRepository(db)
		personRepo = contactssqlite.NewPersonRepository(db)
		identityOrgRepo = identitysqlite.NewOrganizationRepository(db)
		projectRepo = projectssqlite.NewProjectRepository(db)
		metadataTypeRepo = classificationsqlite.NewMetadataTypeRepository(db)
		metadataCategoryRepo = classificationsqlite.NewMetadataCategoryRepository(db)
		metadataTagRepo = classificationsqlite.NewMetadataTagRepository(db)
		categoryFieldRepo = classificationsqlite.NewCategoryFieldRepository(db)
		timeBlockRepo = agendasqlite.NewTimeBlockRepository(db)
		noteEntryRepo = notessqlite.NewKnowledgeEntryRepository(db)
		noteFieldDefRepo = notessqlite.NewCategoryFieldDefinitionRepository(db)
		notePropertyRepo = notessqlite.NewEntryPropertyValueRepository(db)
		noteLinkRepo = notessqlite.NewKnowledgeLinkRepository(db)
		noteCourseRepo = notessqlite.NewCourseRepository(db)
		revisionSubjectRepo = notessqlite.NewRevisionSubjectRepository(db)
		revisionCardRepo = notessqlite.NewRevisionCardRepository(db)
		knowledgeEntryRepo = knowledgesqlite.NewKnowledgeEntryRepository(db)
		knowledgeHierarchyRepo = knowledgesqlite.NewKnowledgeHierarchyRepository(db)
		knowledgeDomainRepo = knowledgesqlite.NewKnowledgeDomainRepository(db)
		shoppingRepo = practicalsqlite.NewShoppingRepository(db)
		documentRepo = documentssqlite.NewDocumentRepository(db)
		audioRepo = documentssqlite.NewAudioRepository(db)
		albumRepo = documentssqlite.NewAlbumRepository(db)
		entryAudioRepo = documentssqlite.NewEntryAudioRepository(db)

		sqliteSyncRepo := syncsqlite.NewSyncRepository(db)
		syncLogRepo = sqliteSyncRepo
		syncStateRepo = sqliteSyncRepo
		syncDataRepo = sqliteSyncRepo

		userRepo = authsqlite.NewUserRepository(db)
		deviceRepo = authsqlite.NewDeviceRepository(db)
		sessionRepo = authsqlite.NewSessionRepository(db)
	}
	defer db.Close()

	taskService := projectsapp.NewTaskService(taskRepo)
	personService := contactsapp.NewPersonService(personRepo)
	identityOrgService := identityapp.NewOrganizationService(identityOrgRepo)
	projectService := projectsapp.NewProjectService(projectRepo)
	metadataTypeService := classificationapp.NewMetadataTypeService(metadataTypeRepo)
	metadataCategoryService := classificationapp.NewMetadataCategoryService(metadataCategoryRepo)
	metadataTagService := classificationapp.NewMetadataTagService(metadataTagRepo)
	categoryFieldService := classificationapp.NewCategoryFieldService(categoryFieldRepo)
	timeBlockService := agendaapp.NewTimeBlockService(timeBlockRepo)
	notesService := notesapp.NewKnowledgeService(noteEntryRepo, noteFieldDefRepo, notePropertyRepo, noteLinkRepo, noteCourseRepo)
	revisionService := notesapp.NewRevisionService(revisionSubjectRepo, revisionCardRepo)
	knowledgeService := knowledgeapp.NewKnowledgeService(knowledgeEntryRepo, knowledgeHierarchyRepo).WithDomainRepository(knowledgeDomainRepo)
	shoppingService := practicalapp.NewShoppingService(shoppingRepo)
	documentResizer := documentsdomain.NewDefaultImageResizer()
	documentService := documentsapp.NewDocumentService(documentRepo, documentResizer, "./data/uploads")
	tagExtractor := documentsaudio.NewTagExtractor()
	audioService := documentsapp.NewAudioService(documentRepo, audioRepo, albumRepo, personRepo, entryAudioRepo, documentResizer, tagExtractor, "./data/uploads")

	httpClient := synchttp.NewHTTPClient(cfg.SyncHubURL, cfg.SyncAPIKey, 30*time.Second)
	syncConfig := syncapp.SyncConfig{
		HubURL:          cfg.SyncHubURL,
		APIKey:          cfg.SyncAPIKey,
		Mode:            cfg.SyncMode,
		IntervalMinutes: cfg.SyncIntervalMinutes,
	}
	syncService := syncapp.NewSyncService(syncLogRepo, syncStateRepo, syncDataRepo, httpClient, syncConfig)

	authService := authapp.NewAuthService(userRepo, deviceRepo, sessionRepo)

	// Bootstrap compte administrateur initial si configuré
	if cfg.AdminPassword != "" {
		if _, err := authService.BootstrapAdmin(ctx, cfg.AdminUsername, cfg.AdminPassword); err != nil {
			slog.Warn("failed to bootstrap admin user", "error", err)
		} else {
			slog.Info("admin account verified", "username", cfg.AdminUsername)
		}
	}

	// Bootstrap machine initiale autorisée si configurée
	if cfg.InitialDeviceKey != "" {
		if _, err := authService.BootstrapDevice(ctx, cfg.InitialDeviceKey, cfg.DeviceName); err != nil {
			slog.Warn("failed to bootstrap initial authorized device", "error", err)
		} else {
			slog.Info("initial authorized device verified", "name", cfg.DeviceName)
		}
	}

	// Démarrer la tâche de fond de synchronisation périodique si configurée
	if cfg.SyncIntervalMinutes > 0 && cfg.SyncHubURL != "" {
		go func() {
			ticker := time.NewTicker(time.Duration(cfg.SyncIntervalMinutes) * time.Minute)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					slog.Info("running periodic auto-sync")
					_, _ = syncService.ExecuteSync(ctx, syncdomain.SyncTypeAuto)
				}
			}
		}()
	}

	renderer, err := view.NewRenderer()
	if err != nil {
		return fmt.Errorf("init renderer: %w", err)
	}

	staticH, err := staticHandler()
	if err != nil {
		return fmt.Errorf("init static handler: %w", err)
	}

	handler := buildMux(
		renderer,
		staticH,
		taskService,
		personService,
		identityOrgService,
		projectService,
		metadataTypeService,
		metadataCategoryService,
		metadataTagService,
		categoryFieldService,
		timeBlockService,
		notesService,
		revisionService,
		knowledgeService,
		shoppingService,
		syncService,
		documentService,
		audioService,
		authService,
	)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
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
	personService *contactsapp.PersonService,
	identityOrgService *identityapp.OrganizationService,
	projectService *projectsapp.ProjectService,
	metadataTypeService *classificationapp.MetadataTypeService,
	metadataCategoryService *classificationapp.MetadataCategoryService,
	metadataTagService *classificationapp.MetadataTagService,
	categoryFieldService *classificationapp.CategoryFieldService,
	timeBlockService *agendaapp.TimeBlockService,
	notesService *notesapp.KnowledgeService,
	revisionService *notesapp.RevisionService,
	knowledgeService *knowledgeapp.KnowledgeService,
	shoppingService *practicalapp.ShoppingService,
	syncService *syncapp.SyncService,
	documentService *documentsapp.DocumentService,
	audioService *documentsapp.AudioService,
	authService *authapp.AuthService,
) http.Handler {
	agendaHandler := agendaweb.NewHandler(taskService, personService, projectService, timeBlockService, renderer)
	projectsHandler := projectsweb.NewHandler(taskService, projectService, metadataTypeService, metadataCategoryService, metadataTagService, renderer)
	contactsHandler := contactsweb.NewHandler(personService, identityOrgService, renderer)
	identityOrgHandler := identityweb.NewOrganizationHandler(identityOrgService, renderer, personService)
	classificationHandler := classificationweb.NewHandler(metadataTypeService, metadataCategoryService, metadataTagService, categoryFieldService, renderer)
	notesHandler := notesweb.NewHandler(notesService, metadataTypeService, metadataCategoryService, personService, projectService, taskService, audioService, renderer)
	revisionHandler := notesweb.NewRevisionHandler(revisionService, renderer)
	knowledgeHandler := knowledgeweb.NewHandler(knowledgeService, metadataCategoryService, metadataTypeService, metadataTagService, renderer).WithRevisions(revisionService)
	shoppingHandler := practicalweb.NewShoppingHandler(shoppingService, renderer)
	documentHandler := documentsweb.NewDocumentHandler(documentService, audioService, metadataCategoryService, personService, renderer)
	syncAPIHandler := syncapi.NewAPIHandler(syncService)
	syncWebHandler := syncweb.NewHandler(syncService, renderer)
	musicDemoHandler := notesweb.NewMusicDemoHandler(renderer)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", agendaHandler.DashboardPage)
	mux.HandleFunc("GET /search", newSearchHandler(
		renderer,
		knowledgeService,
		notesService,
		projectService,
		taskService,
		personService,
		identityOrgService,
		metadataCategoryService,
	))
	mux.HandleFunc("GET /timeblocks", agendaHandler.TimeBlocksPage)
	mux.HandleFunc("GET /agenda", agendaHandler.AgendaPage)
	mux.HandleFunc("GET /api/timeblocks", agendaHandler.GetTimeBlocksJSON)
	mux.HandleFunc("POST /api/timeblocks/{id}/move", agendaHandler.MoveTimeBlockJSON)
	mux.HandleFunc("PATCH /api/timeblocks/{id}", agendaHandler.MoveTimeBlockJSON)
	mux.HandleFunc("GET /timeblocks/new", agendaHandler.TimeBlockNewPage)
	mux.HandleFunc("GET /agenda/events/new", agendaHandler.TimeBlockNewPage)
	mux.HandleFunc("GET /timeblocks/{id}/edit", agendaHandler.TimeBlockEditPage)
	mux.HandleFunc("POST /timeblocks", agendaHandler.CreateTimeBlock)
	mux.HandleFunc("POST /agenda/events", agendaHandler.CreateTimeBlock)
	mux.HandleFunc("POST /timeblocks/{id}/update", agendaHandler.UpdateTimeBlock)
	mux.HandleFunc("POST /timeblocks/{id}/toggle-complete", agendaHandler.ToggleCompleteTimeBlock)
	mux.HandleFunc("PUT /timeblocks/{id}", agendaHandler.UpdateTimeBlock)
	mux.HandleFunc("DELETE /timeblocks/{id}", agendaHandler.DeleteTimeBlock)
	mux.HandleFunc("GET /tasks", projectsHandler.TasksPage)
	mux.HandleFunc("GET /tasks/new", projectsHandler.TaskNewPage)
	mux.HandleFunc("GET /tasks/{id}/edit", projectsHandler.TaskEditPage)
	mux.HandleFunc("POST /tasks", projectsHandler.CreateTask)
	mux.HandleFunc("POST /tasks/{id}/update", projectsHandler.UpdateTask)
	mux.HandleFunc("PUT /tasks/{id}", projectsHandler.UpdateTask)
	mux.HandleFunc("DELETE /tasks/{id}", projectsHandler.DeleteTask)
	mux.HandleFunc("GET /persons", contactsHandler.PersonsPage)
	mux.HandleFunc("GET /persons/new", contactsHandler.PersonNewPage)
	mux.HandleFunc("GET /persons/{id}", contactsHandler.PersonDetailPage)
	mux.HandleFunc("GET /persons/{id}/affiliations", contactsHandler.PersonAffiliationsFragment)
	mux.HandleFunc("POST /persons/{id}/affiliations", contactsHandler.AddPersonAffiliation)
	mux.HandleFunc("POST /persons/{id}/affiliations/{aff_id}/update", contactsHandler.UpdatePersonAffiliation)
	mux.HandleFunc("PUT /persons/{id}/affiliations/{aff_id}", contactsHandler.UpdatePersonAffiliation)
	mux.HandleFunc("DELETE /persons/{id}/affiliations/{aff_id}", contactsHandler.DeletePersonAffiliation)
	mux.HandleFunc("POST /persons/{id}/affiliations/{aff_id}/end", contactsHandler.EndPersonAffiliation)
	mux.HandleFunc("GET /persons/{id}/edit", contactsHandler.PersonEditPage)
	mux.HandleFunc("POST /persons", contactsHandler.CreatePerson)
	mux.HandleFunc("POST /persons/{id}/update", contactsHandler.UpdatePerson)
	mux.HandleFunc("PUT /persons/{id}", contactsHandler.UpdatePerson)
	mux.HandleFunc("DELETE /persons/{id}", contactsHandler.DeletePerson)

	// Identity / Organizations (hiérarchie & typage)
	mux.HandleFunc("GET /identity/organizations", identityOrgHandler.OrganizationsPage)
	mux.HandleFunc("GET /identity/organizations/new", identityOrgHandler.OrganizationNewPage)
	mux.HandleFunc("GET /identity/organizations/breadcrumb", identityOrgHandler.OrganizationBreadcrumb)
	mux.HandleFunc("GET /identity/organizations/{id}/breadcrumb", identityOrgHandler.OrganizationBreadcrumb)
	mux.HandleFunc("GET /identity/organizations/{id}", identityOrgHandler.OrganizationDetailPage)
	mux.HandleFunc("GET /identity/organizations/{id}/members", identityOrgHandler.OrganizationMembersFragment)
	mux.HandleFunc("POST /identity/organizations/{id}/members", identityOrgHandler.AddOrganizationMember)
	mux.HandleFunc("GET /identity/organizations/{id}/edit", identityOrgHandler.OrganizationEditPage)
	mux.HandleFunc("POST /identity/organizations", identityOrgHandler.CreateOrganization)
	mux.HandleFunc("POST /identity/organizations/{id}/update", identityOrgHandler.UpdateOrganization)
	mux.HandleFunc("PUT /identity/organizations/{id}", identityOrgHandler.UpdateOrganization)
	mux.HandleFunc("DELETE /identity/organizations/{id}", identityOrgHandler.DeleteOrganization)

	// Aliases rétrocompatibles pour /organizations
	mux.HandleFunc("GET /organizations", identityOrgHandler.OrganizationsPage)
	mux.HandleFunc("GET /organizations/new", identityOrgHandler.OrganizationNewPage)
	mux.HandleFunc("GET /organizations/breadcrumb", identityOrgHandler.OrganizationBreadcrumb)
	mux.HandleFunc("GET /organizations/{id}/breadcrumb", identityOrgHandler.OrganizationBreadcrumb)
	mux.HandleFunc("GET /organizations/{id}", identityOrgHandler.OrganizationDetailPage)
	mux.HandleFunc("GET /organizations/{id}/members", identityOrgHandler.OrganizationMembersFragment)
	mux.HandleFunc("POST /organizations/{id}/members", identityOrgHandler.AddOrganizationMember)
	mux.HandleFunc("GET /organizations/{id}/edit", identityOrgHandler.OrganizationEditPage)
	mux.HandleFunc("POST /organizations", identityOrgHandler.CreateOrganization)
	mux.HandleFunc("POST /organizations/{id}/update", identityOrgHandler.UpdateOrganization)
	mux.HandleFunc("PUT /organizations/{id}", identityOrgHandler.UpdateOrganization)
	mux.HandleFunc("DELETE /organizations/{id}", identityOrgHandler.DeleteOrganization)
	mux.HandleFunc("GET /projects", projectsHandler.ProjectsPage)
	mux.HandleFunc("GET /projects/new", projectsHandler.ProjectNewPage)
	mux.HandleFunc("GET /projects/{id}/edit", projectsHandler.ProjectEditPage)
	mux.HandleFunc("POST /projects", projectsHandler.CreateProject)
	mux.HandleFunc("POST /projects/{id}/update", projectsHandler.UpdateProject)
	mux.HandleFunc("PUT /projects/{id}", projectsHandler.UpdateProject)
	mux.HandleFunc("DELETE /projects/{id}", projectsHandler.DeleteProject)
	mux.HandleFunc("GET /projects/{id}", projectsHandler.ProjectDetailPage)
	mux.HandleFunc("GET /projects/{id}/tasks", projectsHandler.ProjectTasksPage)
	// Routes Notes (fiches simples, formulaires dynamiques, parcours pédagogiques)
	mux.HandleFunc("GET /notes", notesHandler.KnowledgePage)
	mux.HandleFunc("GET /notes/new", notesHandler.KnowledgeNewPage)
	mux.HandleFunc("GET /notes/fields-template", notesHandler.FieldsTemplate)
	mux.HandleFunc("POST /notes/preview-markdown", notesHandler.PreviewMarkdown)
	mux.HandleFunc("GET /notes/courses/{id}/toc", notesHandler.CourseTOCPage)
	mux.HandleFunc("POST /notes/courses/{id}/chapters", notesHandler.AddCourseChapter)
	mux.HandleFunc("DELETE /notes/courses/{id}/chapters/{chapterID}", notesHandler.RemoveCourseChapter)
	mux.HandleFunc("GET /notes/courses/{id}/read", notesHandler.CourseReaderPage)
	mux.HandleFunc("GET /notes/courses/{id}/read/{chapterID}", notesHandler.CourseReaderPage)
	mux.HandleFunc("GET /notes/revisions", revisionHandler.Hub)
	mux.HandleFunc("GET /notes/revisions/subjects/new", revisionHandler.NewSubjectForm)
	mux.HandleFunc("POST /notes/revisions/subjects", revisionHandler.CreateSubject)
	mux.HandleFunc("GET /notes/revisions/subjects/{id}/edit", revisionHandler.EditSubjectForm)
	mux.HandleFunc("POST /notes/revisions/subjects/{id}/update", revisionHandler.UpdateSubject)
	mux.HandleFunc("DELETE /notes/revisions/subjects/{id}", revisionHandler.DeleteSubject)
	mux.HandleFunc("GET /notes/revisions/subjects/{id}/cards", revisionHandler.ManageCards)
	mux.HandleFunc("POST /notes/revisions/subjects/{id}/cards", revisionHandler.CreateCard)
	mux.HandleFunc("GET /notes/revisions/cards/{id}/edit", revisionHandler.EditCardForm)
	mux.HandleFunc("POST /notes/revisions/cards/{id}/update", revisionHandler.UpdateCard)
	mux.HandleFunc("DELETE /notes/revisions/cards/{id}", revisionHandler.DeleteCard)
	mux.HandleFunc("GET /notes/revisions/play", revisionHandler.Play)
	mux.HandleFunc("GET /notes/revisions/step", revisionHandler.Step)
	mux.HandleFunc("GET /notes/{id}", notesHandler.KnowledgeDetailPage)
	mux.HandleFunc("GET /notes/{id}/edit", notesHandler.KnowledgeEditPage)
	mux.HandleFunc("POST /notes", notesHandler.CreateKnowledgeEntry)
	mux.HandleFunc("POST /notes/{id}/update", notesHandler.UpdateKnowledgeEntry)
	mux.HandleFunc("PUT /notes/{id}", notesHandler.UpdateKnowledgeEntry)
	mux.HandleFunc("DELETE /notes/{id}", notesHandler.DeleteKnowledgeEntry)
	mux.HandleFunc("POST /notes/{id}/delete", notesHandler.DeleteKnowledgeEntry)
	mux.HandleFunc("POST /notes/{id}/properties", notesHandler.AddProperty)
	mux.HandleFunc("DELETE /notes/{id}/properties/{propID}", notesHandler.DeleteProperty)
	mux.HandleFunc("POST /notes/{id}/links", notesHandler.AddLink)
	mux.HandleFunc("DELETE /notes/{id}/links/{linkID}", notesHandler.DeleteLink)
	mux.HandleFunc("POST /notes/{id}/audio", documentHandler.AttachAudioToKnowledge)
	mux.HandleFunc("DELETE /notes/{id}/audio/{attachment_id}", documentHandler.DeleteKnowledgeAudioAttachment)
	mux.HandleFunc("POST /notes/{id}/audio/{attachment_id}/delete", documentHandler.DeleteKnowledgeAudioAttachment)

	// Aliases rétrocompatibles pour /knowledge
	mux.HandleFunc("GET /knowledge", notesHandler.KnowledgePage)
	mux.HandleFunc("GET /knowledge/new", notesHandler.KnowledgeNewPage)
	mux.HandleFunc("GET /knowledge/fields-template", notesHandler.FieldsTemplate)
	mux.HandleFunc("POST /knowledge/preview-markdown", notesHandler.PreviewMarkdown)
	mux.HandleFunc("GET /knowledge/courses/{course_id}/toc", notesHandler.CourseTOCPage)
	mux.HandleFunc("POST /knowledge/courses/{course_id}/chapters", notesHandler.AddCourseChapter)
	mux.HandleFunc("DELETE /knowledge/courses/{course_id}/chapters/{chapterID}", notesHandler.RemoveCourseChapter)
	mux.HandleFunc("GET /knowledge/courses/{course_id}/read", notesHandler.CourseReaderPage)
	mux.HandleFunc("GET /knowledge/courses/{course_id}/read/{chapterID}", notesHandler.CourseReaderPage)
	mux.HandleFunc("PUT /knowledge/courses/{course_id}/reorder", knowledgeHandler.Reorder)
	mux.HandleFunc("POST /knowledge/courses/{course_id}/reorder", knowledgeHandler.Reorder)
	mux.HandleFunc("PUT /knowledge/courses/{course_id}/tree/move", knowledgeHandler.MoveTreeNode)
	mux.HandleFunc("POST /knowledge/courses/{course_id}/tree/move", knowledgeHandler.MoveTreeNode)
	mux.HandleFunc("GET /knowledge/revisions", revisionHandler.Hub)
	mux.HandleFunc("GET /knowledge/revisions/subjects/new", revisionHandler.NewSubjectForm)
	mux.HandleFunc("POST /knowledge/revisions/subjects", revisionHandler.CreateSubject)
	mux.HandleFunc("GET /knowledge/revisions/subjects/{id}/edit", revisionHandler.EditSubjectForm)
	mux.HandleFunc("POST /knowledge/revisions/subjects/{id}/update", revisionHandler.UpdateSubject)
	mux.HandleFunc("DELETE /knowledge/revisions/subjects/{id}", revisionHandler.DeleteSubject)
	mux.HandleFunc("GET /knowledge/revisions/subjects/{id}/cards", revisionHandler.ManageCards)
	mux.HandleFunc("POST /knowledge/revisions/subjects/{id}/cards", revisionHandler.CreateCard)
	mux.HandleFunc("GET /knowledge/revisions/cards/{id}/edit", revisionHandler.EditCardForm)
	mux.HandleFunc("POST /knowledge/revisions/cards/{id}/update", revisionHandler.UpdateCard)
	mux.HandleFunc("DELETE /knowledge/revisions/cards/{id}", revisionHandler.DeleteCard)
	mux.HandleFunc("GET /knowledge/revisions/play", revisionHandler.Play)
	mux.HandleFunc("GET /knowledge/revisions/step", revisionHandler.Step)
	mux.HandleFunc("GET /knowledge/{id}", notesHandler.KnowledgeDetailPage)
	mux.HandleFunc("GET /knowledge/{id}/edit", notesHandler.KnowledgeEditPage)
	mux.HandleFunc("POST /knowledge", notesHandler.CreateKnowledgeEntry)
	mux.HandleFunc("POST /knowledge/{id}/update", notesHandler.UpdateKnowledgeEntry)
	mux.HandleFunc("PUT /knowledge/{id}", notesHandler.UpdateKnowledgeEntry)
	mux.HandleFunc("DELETE /knowledge/{id}", notesHandler.DeleteKnowledgeEntry)
	mux.HandleFunc("POST /knowledge/{id}/delete", notesHandler.DeleteKnowledgeEntry)
	mux.HandleFunc("POST /knowledge/{id}/properties", notesHandler.AddProperty)
	mux.HandleFunc("DELETE /knowledge/{id}/properties/{propID}", notesHandler.DeleteProperty)
	mux.HandleFunc("POST /knowledge/{id}/links", notesHandler.AddLink)
	mux.HandleFunc("DELETE /knowledge/{id}/links/{linkID}", notesHandler.DeleteLink)

	// Nouveau module Connaissances Structurées (Domaines autonomes, manuels, chapitres et pages hiérarchiques)
	mux.HandleFunc("GET /knowledge/books", knowledgeHandler.HubPage)
	mux.HandleFunc("GET /knowledge/sidebar", knowledgeHandler.Sidebar)
	mux.HandleFunc("GET /knowledge/domains/new", knowledgeHandler.NewDomainForm)
	mux.HandleFunc("POST /knowledge/domains", knowledgeHandler.CreateDomain)
	mux.HandleFunc("POST /knowledge/domains/reorder", knowledgeHandler.ReorderDomains)
	mux.HandleFunc("GET /knowledge/domains/{id}/edit", knowledgeHandler.EditDomainForm)
	mux.HandleFunc("GET /knowledge/domains/{id}/header", knowledgeHandler.DomainHeader)
	mux.HandleFunc("PUT /knowledge/domains/{id}", knowledgeHandler.UpdateDomain)
	mux.HandleFunc("POST /knowledge/domains/{id}/update", knowledgeHandler.UpdateDomain)
	mux.HandleFunc("DELETE /knowledge/domains/{id}", knowledgeHandler.DeleteDomain)
	mux.HandleFunc("GET /knowledge/books/{bookID}/read", knowledgeHandler.ReaderPage)
	mux.HandleFunc("GET /knowledge/books/{bookID}/read/{pageID}", knowledgeHandler.ReaderPage)
	mux.HandleFunc("GET /knowledge/books/{bookID}/toc", knowledgeHandler.TOCPage)
	mux.HandleFunc("GET /knowledge/books/{bookID}/revisions", knowledgeHandler.BookRevisionsPage)
	mux.HandleFunc("POST /knowledge/books/{bookID}/revisions/cards", knowledgeHandler.CreateBookRevisionCard)
	mux.HandleFunc("GET /knowledge/books/{bookID}/revisions/cards/{id}/edit", knowledgeHandler.EditBookRevisionCardForm)
	mux.HandleFunc("POST /knowledge/books/{bookID}/revisions/cards/{id}/update", knowledgeHandler.UpdateBookRevisionCard)
	mux.HandleFunc("DELETE /knowledge/books/{bookID}/revisions/cards/{id}", knowledgeHandler.DeleteBookRevisionCard)
	mux.HandleFunc("GET /knowledge/books/{bookID}/revisions/play", knowledgeHandler.PlayBookRevisions)
	mux.HandleFunc("GET /knowledge/books/{bookID}/revisions/step", knowledgeHandler.StepBookRevisions)
	mux.HandleFunc("PUT /knowledge/books/{bookID}/reorder", knowledgeHandler.Reorder)
	mux.HandleFunc("POST /knowledge/books/{bookID}/reorder", knowledgeHandler.Reorder)
	mux.HandleFunc("POST /knowledge/books", knowledgeHandler.CreateBook)
	mux.HandleFunc("POST /knowledge/books/reorder", knowledgeHandler.ReorderBooks)
	mux.HandleFunc("POST /knowledge/books/{bookID}/chapters", knowledgeHandler.CreateChapter)
	mux.HandleFunc("POST /knowledge/chapters/{parentID}/subchapters", knowledgeHandler.CreateChapter)
	mux.HandleFunc("POST /knowledge/chapters/{parentID}/pages", knowledgeHandler.CreatePage)
	mux.HandleFunc("GET /knowledge/pages/{id}/edit", knowledgeHandler.EditPageForm)
	mux.HandleFunc("POST /knowledge/pages/{id}/update", knowledgeHandler.UpdatePage)
	mux.HandleFunc("DELETE /knowledge/entries/{id}", knowledgeHandler.DeleteEntry)
	mux.HandleFunc("POST /knowledge/entries/{id}/delete", knowledgeHandler.DeleteEntry)
	mux.HandleFunc("POST /metadata/categories/{id}/fields", notesHandler.CreateCategoryField)
	mux.HandleFunc("DELETE /metadata/categories/{id}/fields/{fieldID}", notesHandler.DeleteCategoryField)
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
	mux.HandleFunc("GET /admin/categories/{id}/fields", classificationHandler.CategoryFieldsAdmin)
	mux.HandleFunc("POST /admin/categories/{id}/fields", classificationHandler.CreateCategoryField)
	mux.HandleFunc("DELETE /admin/categories/{id}/fields/{field_id}", classificationHandler.DeleteCategoryField)
	mux.HandleFunc("POST /admin/categories/{id}/fields/reorder", classificationHandler.ReorderCategoryFields)
	mux.HandleFunc("PUT /admin/categories/{id}/fields/reorder", classificationHandler.ReorderCategoryFields)
	mux.HandleFunc("GET /categories/{id}/form-fields", classificationHandler.CategoryFormFields)
	mux.HandleFunc("GET /metadata/tags", classificationHandler.MetadataTagsPage)
	mux.HandleFunc("GET /metadata/tags/new", classificationHandler.MetadataTagNewPage)
	mux.HandleFunc("GET /metadata/tags/{id}/edit", classificationHandler.MetadataTagEditPage)
	mux.HandleFunc("POST /metadata/tags", classificationHandler.CreateMetadataTag)
	mux.HandleFunc("POST /metadata/tags/{id}/update", classificationHandler.UpdateMetadataTag)
	mux.HandleFunc("PUT /metadata/tags/{id}", classificationHandler.UpdateMetadataTag)
	mux.HandleFunc("DELETE /metadata/tags/{id}", classificationHandler.DeleteMetadataTag)
	mux.HandleFunc("GET /classification/categories/chain", classificationHandler.CategoryChain)
	mux.HandleFunc("GET /classification/types/chain", classificationHandler.TypeChain)
	mux.HandleFunc("GET /metadata/categories/chain", classificationHandler.CategoryChain)
	mux.HandleFunc("GET /metadata/types/chain", classificationHandler.TypeChain)
	mux.HandleFunc("GET /metadata/categories/eligible-parents", classificationHandler.CategoryEligibleParents)
	mux.HandleFunc("GET /metadata/types/eligible-parents", classificationHandler.TypeEligibleParents)

	// Routes Synchronisation Hub & Spoke
	mux.HandleFunc("POST /api/v1/sync", syncAPIHandler.SyncEndpoint)
	mux.HandleFunc("GET /api/v1/sync/status", syncAPIHandler.StatusEndpoint)
	mux.HandleFunc("GET /settings/sync", syncWebHandler.SettingsSyncPage)
	mux.HandleFunc("POST /settings/sync/run", syncWebHandler.RunSync)

	// Routes Pratique - Courses
	mux.HandleFunc("GET /practical/shopping", shoppingHandler.ActiveList)
	mux.HandleFunc("POST /practical/shopping/items", shoppingHandler.AddItem)
	mux.HandleFunc("POST /practical/shopping/items/{id}/toggle", shoppingHandler.ToggleItem)
	mux.HandleFunc("PUT /practical/shopping/items/{id}/toggle", shoppingHandler.ToggleItem)
	mux.HandleFunc("DELETE /practical/shopping/items/{id}", shoppingHandler.DeleteItem)
	mux.HandleFunc("POST /practical/shopping/items/{id}/delete", shoppingHandler.DeleteItem)
	mux.HandleFunc("POST /practical/shopping/complete", shoppingHandler.CompleteRun)
	mux.HandleFunc("GET /practical/shopping/history", shoppingHandler.HistoryList)
	mux.HandleFunc("GET /practical/shopping/history/{id}", shoppingHandler.HistoryDetail)

	// Routes Documents (PDF, Images, Galeries & Audio)
	mux.HandleFunc("GET /documents/pdf", documentHandler.PDFView)
	mux.HandleFunc("GET /documents/images", documentHandler.ImagesView)
	mux.HandleFunc("GET /documents/galleries", documentHandler.ImagesView)
	mux.HandleFunc("POST /documents/galleries", documentHandler.CreateGallery)
	mux.HandleFunc("POST /galleries", documentHandler.CreateGallery)
	mux.HandleFunc("GET /galleries/{id}", documentHandler.GalleryDetailView)
	mux.HandleFunc("POST /galleries/{id}/update", documentHandler.UpdateGallery)
	mux.HandleFunc("PUT /galleries/{id}", documentHandler.UpdateGallery)
	mux.HandleFunc("DELETE /galleries/{id}", documentHandler.DeleteGallery)
	mux.HandleFunc("POST /galleries/{id}/delete", documentHandler.DeleteGallery)
	mux.HandleFunc("POST /galleries/{id}/cover", documentHandler.SetCoverImage)
	mux.HandleFunc("GET /documents/{id}/raw", documentHandler.RawStream)
	mux.HandleFunc("POST /documents/upload", documentHandler.Upload)
	mux.HandleFunc("POST /documents/{id}/update", documentHandler.Update)
	mux.HandleFunc("PUT /documents/{id}", documentHandler.Update)
	mux.HandleFunc("DELETE /documents/{id}", documentHandler.Delete)
	mux.HandleFunc("POST /documents/{id}/delete", documentHandler.Delete)
	mux.HandleFunc("GET /documents/picker", documentHandler.PickerFragment)

	// Routes Audio
	mux.HandleFunc("GET /documents/audio", documentHandler.AudioView)
	mux.HandleFunc("POST /documents/audio/upload", documentHandler.UploadAudio)
	mux.HandleFunc("GET /documents/audio/{id}/stream", documentHandler.StreamAudio)
	mux.HandleFunc("POST /documents/audio/{id}/update", documentHandler.UpdateAudioTrack)
	mux.HandleFunc("PUT /documents/audio/{id}", documentHandler.UpdateAudioTrack)
	mux.HandleFunc("DELETE /documents/audio/{id}", documentHandler.DeleteAudioTrack)
	mux.HandleFunc("POST /documents/audio/{id}/delete", documentHandler.DeleteAudioTrack)
	mux.HandleFunc("POST /knowledge/{id}/audio", documentHandler.AttachAudioToKnowledge)
	mux.HandleFunc("DELETE /knowledge/{id}/audio/{attachment_id}", documentHandler.DeleteKnowledgeAudioAttachment)
	mux.HandleFunc("POST /knowledge/{id}/audio/{attachment_id}/delete", documentHandler.DeleteKnowledgeAudioAttachment)

	// Routes Albums Musicaux
	mux.HandleFunc("POST /documents/albums/create", documentHandler.CreateAlbum)
	mux.HandleFunc("DELETE /documents/albums/{id}", documentHandler.DeleteAlbum)
	mux.HandleFunc("POST /documents/albums/{id}/delete", documentHandler.DeleteAlbum)

	// Routes Démo Connaissances - Navigation Musique (Niveau 2)
	mux.HandleFunc("GET /nav/secondary/music", musicDemoHandler.SecondaryNav)
	mux.HandleFunc("GET /demo/music", musicDemoHandler.MusicIndex)
	mux.HandleFunc("GET /demo/music/{topic}", musicDemoHandler.TopicDetail)

	// Routes Authentification & Machines
	if authService != nil {
		authHandler := authweb.NewAuthHandler(authService, renderer)
		mux.HandleFunc("GET /login", authHandler.LoginPage)
		mux.HandleFunc("POST /login", authHandler.LoginSubmit)
		mux.HandleFunc("POST /logout", authHandler.Logout)
		mux.HandleFunc("POST /auth/device-enroll", authHandler.EnrollDevice)
	}

	mux.HandleFunc("GET /healthz", healthz)
	mux.Handle("GET /static/", staticH)

	if authService != nil {
		authMw := authweb.NewAuthMiddleware(authService, renderer)
		return authMw.Middleware(mux)
	}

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

func runPostgresMigrations(ctx context.Context, db *sql.DB) error {
	// 1. Classification transversale (types, catégories, champs, tags)
	if err := classificationpostgres.EnsureMetadataTypeSchema(ctx, db); err != nil {
		return err
	}
	if err := classificationpostgres.EnsureMetadataCategorySchema(ctx, db); err != nil {
		return err
	}
	if err := classificationpostgres.EnsureCategoryFieldDefinitionSchema(ctx, db); err != nil {
		return err
	}
	if err := classificationpostgres.EnsureMetadataTagSchema(ctx, db); err != nil {
		return err
	}

	// 2. Identité & Organisations (requis avant les Personnes)
	if err := identitypostgres.EnsureOrganizationSchema(ctx, db); err != nil {
		return err
	}

	// 3. Contacts / Personnes (dépend d'organisations)
	if err := contactspostgres.EnsurePersonSchema(ctx, db); err != nil {
		return err
	}

	// 4. Projets & Tâches (dépend de types et catégories)
	if err := projectspostgres.EnsureProjectSchema(ctx, db); err != nil {
		return err
	}
	if err := projectspostgres.EnsureTaskSchema(ctx, db); err != nil {
		return err
	}

	// 5. Agenda / Blocs de temps (dépend de projets et personnes)
	if err := agendapostgres.EnsureTimeBlockSchema(ctx, db); err != nil {
		return err
	}

	// 6. Notes & Connaissances (dépend de catégories et types)
	if err := notespostgres.EnsureNotesSchema(ctx, db); err != nil {
		return err
	}
	if err := knowledgepostgres.EnsureKnowledgeSchema(ctx, db); err != nil {
		return err
	}

	// 7. Pratique / Shopping
	if err := practicalpostgres.EnsureShoppingSchema(ctx, db); err != nil {
		return err
	}

	// 8. Documents, Médias & Attachements audio (dépend de documents, personnes, notes)
	if err := documentspostgres.EnsureDocumentSchema(ctx, db); err != nil {
		return err
	}
	if err := documentspostgres.EnsureAudioSchema(ctx, db); err != nil {
		return err
	}
	if err := documentspostgres.EnsureEntryAudioSchema(ctx, db); err != nil {
		return err
	}

	// 9. Sécurité & Authentification
	if err := authpostgres.EnsureAuthSchema(ctx, db); err != nil {
		return err
	}

	// 10. Moteur de synchronisation
	if err := syncpostgres.EnsureSyncSchema(ctx, db); err != nil {
		return err
	}
	return nil
}

func runSQLiteMigrations(ctx context.Context, db *sql.DB) error {
	// 1. Classification transversale (types, catégories, champs, tags)
	if err := classificationsqlite.EnsureMetadataTypeSchema(ctx, db); err != nil {
		return err
	}
	if err := classificationsqlite.EnsureMetadataCategorySchema(ctx, db); err != nil {
		return err
	}
	if err := classificationsqlite.EnsureCategoryFieldDefinitionSchema(ctx, db); err != nil {
		return err
	}
	if err := classificationsqlite.EnsureMetadataTagSchema(ctx, db); err != nil {
		return err
	}

	// 2. Identité & Organisations (requis avant les Personnes)
	if err := identitysqlite.EnsureOrganizationSchema(ctx, db); err != nil {
		return err
	}

	// 3. Contacts / Personnes (dépend d'organisations)
	if err := contactssqlite.EnsurePersonSchema(ctx, db); err != nil {
		return err
	}

	// 4. Projets & Tâches (dépend de types et catégories)
	if err := projectssqlite.EnsureProjectSchema(ctx, db); err != nil {
		return err
	}
	if err := projectssqlite.EnsureTaskSchema(ctx, db); err != nil {
		return err
	}

	// 5. Agenda / Blocs de temps (dépend de projets et personnes)
	if err := agendasqlite.EnsureTimeBlockSchema(ctx, db); err != nil {
		return err
	}

	// 6. Notes & Connaissances (dépend de catégories et types)
	if err := notessqlite.EnsureNotesSchema(ctx, db); err != nil {
		return err
	}
	if err := knowledgesqlite.EnsureKnowledgeSchema(ctx, db); err != nil {
		return err
	}

	// 7. Pratique / Shopping
	if err := practicalsqlite.EnsureShoppingSchema(ctx, db); err != nil {
		return err
	}

	// 8. Documents, Médias & Attachements audio (dépend de documents, personnes, notes)
	if err := documentssqlite.EnsureDocumentSchema(ctx, db); err != nil {
		return err
	}
	if err := documentssqlite.EnsureAudioSchema(ctx, db); err != nil {
		return err
	}
	if err := documentssqlite.EnsureEntryAudioSchema(ctx, db); err != nil {
		return err
	}

	// 9. Sécurité & Authentification
	if err := authsqlite.EnsureAuthSchema(ctx, db); err != nil {
		return err
	}

	// 10. Moteur de synchronisation
	if err := syncsqlite.EnsureSyncSchema(ctx, db); err != nil {
		return err
	}
	return nil
}
