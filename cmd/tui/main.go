package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"adytum/internal/config"
	agendapostgres "adytum/internal/core/agenda/adapters/out/postgres"
	agendasqlite "adytum/internal/core/agenda/adapters/out/sqlite"
	agendaapp "adytum/internal/core/agenda/application"
	agendadomain "adytum/internal/core/agenda/domain"
	documentsaudio "adytum/internal/core/documents/adapters/out/audio"
	documentspostgres "adytum/internal/core/documents/adapters/out/postgres"
	documentssqlite "adytum/internal/core/documents/adapters/out/sqlite"
	documentsapp "adytum/internal/core/documents/application"
	documentsdomain "adytum/internal/core/documents/domain"
	knowledgepostgres "adytum/internal/core/knowledge/adapters/out/postgres"
	knowledgesqlite "adytum/internal/core/knowledge/adapters/out/sqlite"
	knowledgeapp "adytum/internal/core/knowledge/application"
	knowledgedomain "adytum/internal/core/knowledge/domain"
	practicalpostgres "adytum/internal/core/practical/adapters/out/postgres"
	practicalsqlite "adytum/internal/core/practical/adapters/out/sqlite"
	practicalapp "adytum/internal/core/practical/application"
	practicaldomain "adytum/internal/core/practical/domain"
	projectspostgres "adytum/internal/core/projects/adapters/out/postgres"
	projectssqlite "adytum/internal/core/projects/adapters/out/sqlite"
	projectsapp "adytum/internal/core/projects/application"
	projectsdomain "adytum/internal/core/projects/domain"
	classificationpostgres "adytum/internal/shared/classification/adapters/out/postgres"
	classificationsqlite "adytum/internal/shared/classification/adapters/out/sqlite"
	classificationapp "adytum/internal/shared/classification/application"
	classificationdomain "adytum/internal/shared/classification/domain"
	contactspostgres "adytum/internal/shared/contacts/adapters/out/postgres"
	contactssqlite "adytum/internal/shared/contacts/adapters/out/sqlite"
	contactsapp "adytum/internal/shared/contacts/application"
	contactsdomain "adytum/internal/shared/contacts/domain"
	synchttp "adytum/internal/core/sync/adapters/out/http_client"
	syncpostgres "adytum/internal/core/sync/adapters/out/postgres"
	syncsqlite "adytum/internal/core/sync/adapters/out/sqlite"
	syncapp "adytum/internal/core/sync/application"
	syncdomain "adytum/internal/core/sync/domain"
	"adytum/internal/shared/postgres"
	"adytum/internal/shared/sqlite"
	"time"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx := context.Background()

	var db *sql.DB
	var taskRepo projectsdomain.TaskRepository
	var personRepo contactsdomain.PersonRepository
	var orgRepo contactsdomain.OrganizationRepository
	var projectRepo projectsdomain.ProjectRepository
	var metadataTypeRepo classificationdomain.MetadataTypeRepository
	var metadataCategoryRepo classificationdomain.MetadataCategoryRepository
	var metadataTagRepo classificationdomain.MetadataTagRepository
	var categoryFieldRepo classificationdomain.FieldDefinitionRepository
	var timeBlockRepo agendadomain.TimeBlockRepository
	var knowledgeEntryRepo knowledgedomain.KnowledgeEntryRepository
	var knowledgeFieldDefRepo knowledgedomain.CategoryFieldDefinitionRepository
	var knowledgePropertyRepo knowledgedomain.EntryPropertyValueRepository
	var knowledgeLinkRepo knowledgedomain.KnowledgeLinkRepository
	var knowledgeCourseRepo knowledgedomain.CourseRepository
	var revisionSubjectRepo knowledgedomain.RevisionSubjectRepository
	var revisionCardRepo knowledgedomain.RevisionCardRepository
	var shoppingRepo practicaldomain.ShoppingRepository
	var syncLogRepo syncdomain.SyncLogRepository
	var syncStateRepo syncdomain.SyncStateRepository
	var syncDataRepo syncdomain.SyncDataRepository
	var documentRepo documentsdomain.DocumentRepository
	var audioRepo documentsdomain.AudioRepository
	var albumRepo documentsdomain.AlbumRepository
	var entryAudioRepo documentsdomain.EntryAudioRepository

	if cfg.DBDriver == "postgres" {
		var err error
		db, err = postgres.Open(ctx, cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("init postgres db: %v", err)
		}
		if err := runPostgresMigrations(ctx, db); err != nil {
			_ = db.Close()
			log.Fatalf("run postgres migrations: %v", err)
		}

		taskRepo = projectspostgres.NewTaskRepository(db)
		personRepo = contactspostgres.NewPersonRepository(db)
		orgRepo = contactspostgres.NewOrganizationRepository(db)
		projectRepo = projectspostgres.NewProjectRepository(db)
		metadataTypeRepo = classificationpostgres.NewMetadataTypeRepository(db)
		metadataCategoryRepo = classificationpostgres.NewMetadataCategoryRepository(db)
		metadataTagRepo = classificationpostgres.NewMetadataTagRepository(db)
		categoryFieldRepo = classificationpostgres.NewCategoryFieldRepository(db)
		timeBlockRepo = agendapostgres.NewTimeBlockRepository(db)
		knowledgeEntryRepo = knowledgepostgres.NewKnowledgeEntryRepository(db)
		knowledgeFieldDefRepo = knowledgepostgres.NewCategoryFieldDefinitionRepository(db)
		knowledgePropertyRepo = knowledgepostgres.NewEntryPropertyValueRepository(db)
		knowledgeLinkRepo = knowledgepostgres.NewKnowledgeLinkRepository(db)
		knowledgeCourseRepo = knowledgepostgres.NewCourseRepository(db)
		revisionSubjectRepo = knowledgepostgres.NewRevisionSubjectRepository(db)
		revisionCardRepo = knowledgepostgres.NewRevisionCardRepository(db)
		shoppingRepo = practicalpostgres.NewShoppingRepository(db)
		documentRepo = documentspostgres.NewDocumentRepository(db)
		audioRepo = documentspostgres.NewAudioRepository(db)
		albumRepo = documentspostgres.NewAlbumRepository(db)
		entryAudioRepo = documentspostgres.NewEntryAudioRepository(db)

		pgSyncRepo := syncpostgres.NewSyncRepository(db)
		syncLogRepo = pgSyncRepo
		syncStateRepo = pgSyncRepo
		syncDataRepo = pgSyncRepo
	} else {
		var err error
		db, err = sqlite.Open(ctx, cfg.DBPath)
		if err != nil {
			log.Fatalf("init sqlite db: %v", err)
		}
		if err := runSQLiteMigrations(ctx, db); err != nil {
			_ = db.Close()
			log.Fatalf("run sqlite migrations: %v", err)
		}

		taskRepo = projectssqlite.NewTaskRepository(db)
		personRepo = contactssqlite.NewPersonRepository(db)
		orgRepo = contactssqlite.NewOrganizationRepository(db)
		projectRepo = projectssqlite.NewProjectRepository(db)
		metadataTypeRepo = classificationsqlite.NewMetadataTypeRepository(db)
		metadataCategoryRepo = classificationsqlite.NewMetadataCategoryRepository(db)
		metadataTagRepo = classificationsqlite.NewMetadataTagRepository(db)
		categoryFieldRepo = classificationsqlite.NewCategoryFieldRepository(db)
		timeBlockRepo = agendasqlite.NewTimeBlockRepository(db)
		knowledgeEntryRepo = knowledgesqlite.NewKnowledgeEntryRepository(db)
		knowledgeFieldDefRepo = knowledgesqlite.NewCategoryFieldDefinitionRepository(db)
		knowledgePropertyRepo = knowledgesqlite.NewEntryPropertyValueRepository(db)
		knowledgeLinkRepo = knowledgesqlite.NewKnowledgeLinkRepository(db)
		knowledgeCourseRepo = knowledgesqlite.NewCourseRepository(db)
		revisionSubjectRepo = knowledgesqlite.NewRevisionSubjectRepository(db)
		revisionCardRepo = knowledgesqlite.NewRevisionCardRepository(db)
		shoppingRepo = practicalsqlite.NewShoppingRepository(db)
		documentRepo = documentssqlite.NewDocumentRepository(db)
		audioRepo = documentssqlite.NewAudioRepository(db)
		albumRepo = documentssqlite.NewAlbumRepository(db)
		entryAudioRepo = documentssqlite.NewEntryAudioRepository(db)

		sqliteSyncRepo := syncsqlite.NewSyncRepository(db)
		syncLogRepo = sqliteSyncRepo
		syncStateRepo = sqliteSyncRepo
		syncDataRepo = sqliteSyncRepo
	}
	defer db.Close()

	// Initialisation des services applicatifs
	personService := contactsapp.NewPersonService(personRepo)
	orgService := contactsapp.NewOrganizationService(orgRepo)
	metadataTypeService := classificationapp.NewMetadataTypeService(metadataTypeRepo)
	metadataTagService := classificationapp.NewMetadataTagService(metadataTagRepo)
	taskService := projectsapp.NewTaskService(taskRepo)
	projectService := projectsapp.NewProjectService(projectRepo)
	metadataCategoryService := classificationapp.NewMetadataCategoryService(metadataCategoryRepo)
	categoryFieldService := classificationapp.NewCategoryFieldService(categoryFieldRepo)
	timeBlockService := agendaapp.NewTimeBlockService(timeBlockRepo)
	knowledgeService := knowledgeapp.NewKnowledgeService(
		knowledgeEntryRepo,
		knowledgeFieldDefRepo,
		knowledgePropertyRepo,
		knowledgeLinkRepo,
		knowledgeCourseRepo,
	)
	revisionService := knowledgeapp.NewRevisionService(revisionSubjectRepo, revisionCardRepo)
	shoppingService := practicalapp.NewShoppingService(shoppingRepo)

	uploadDir := "./data/uploads"
	documentResizer := documentsdomain.NewDefaultImageResizer()
	documentService := documentsapp.NewDocumentService(documentRepo, documentResizer, uploadDir)
	tagExtractor := documentsaudio.NewTagExtractor()
	audioService := documentsapp.NewAudioService(documentRepo, audioRepo, albumRepo, personRepo, entryAudioRepo, documentResizer, tagExtractor, uploadDir)

	httpClient := synchttp.NewHTTPClient(cfg.SyncHubURL, cfg.SyncAPIKey, 30*time.Second)
	syncConfig := syncapp.SyncConfig{
		HubURL:          cfg.SyncHubURL,
		APIKey:          cfg.SyncAPIKey,
		Mode:            cfg.SyncMode,
		IntervalMinutes: cfg.SyncIntervalMinutes,
	}
	syncService := syncapp.NewSyncService(syncLogRepo, syncStateRepo, syncDataRepo, httpClient, syncConfig)

	// Modèle racine TUI avec menu à 2 niveaux (Organisation, Connaissances, Pratique, Paramètres, Documents)
	appModel := NewAppModel(
		timeBlockService,
		knowledgeService,
		revisionService,
		shoppingService,
		taskService,
		projectService,
		personService,
		orgService,
		metadataTypeService,
		metadataCategoryService,
		metadataTagService,
		categoryFieldService,
		syncService,
		documentService,
		audioService,
	)

	p := tea.NewProgram(
		appModel,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
		tea.WithInput(os.Stdin),
		tea.WithOutput(os.Stdout),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Erreur d'exécution de la TUI : %v\n", err)
		os.Exit(1)
	}
}

func runPostgresMigrations(ctx context.Context, db *sql.DB) error {
	if err := agendapostgres.EnsureTimeBlockSchema(ctx, db); err != nil {
		return err
	}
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
	if err := projectspostgres.EnsureProjectSchema(ctx, db); err != nil {
		return err
	}
	if err := projectspostgres.EnsureTaskSchema(ctx, db); err != nil {
		return err
	}
	if err := contactspostgres.EnsurePersonSchema(ctx, db); err != nil {
		return err
	}
	if err := knowledgepostgres.EnsureKnowledgeSchema(ctx, db); err != nil {
		return err
	}
	if err := syncpostgres.EnsureSyncSchema(ctx, db); err != nil {
		return err
	}
	if err := practicalpostgres.EnsureShoppingSchema(ctx, db); err != nil {
		return err
	}
	if err := documentspostgres.EnsureDocumentSchema(ctx, db); err != nil {
		return err
	}
	if err := documentspostgres.EnsureAudioSchema(ctx, db); err != nil {
		return err
	}
	if err := documentspostgres.EnsureEntryAudioSchema(ctx, db); err != nil {
		return err
	}
	return nil
}

func runSQLiteMigrations(ctx context.Context, db *sql.DB) error {
	if err := agendasqlite.EnsureTimeBlockSchema(ctx, db); err != nil {
		return err
	}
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
	if err := projectssqlite.EnsureProjectSchema(ctx, db); err != nil {
		return err
	}
	if err := projectssqlite.EnsureTaskSchema(ctx, db); err != nil {
		return err
	}
	if err := contactssqlite.EnsurePersonSchema(ctx, db); err != nil {
		return err
	}
	if err := knowledgesqlite.EnsureKnowledgeSchema(ctx, db); err != nil {
		return err
	}
	if err := syncsqlite.EnsureSyncSchema(ctx, db); err != nil {
		return err
	}
	if err := practicalsqlite.EnsureShoppingSchema(ctx, db); err != nil {
		return err
	}
	if err := documentssqlite.EnsureDocumentSchema(ctx, db); err != nil {
		return err
	}
	if err := documentssqlite.EnsureAudioSchema(ctx, db); err != nil {
		return err
	}
	if err := documentssqlite.EnsureEntryAudioSchema(ctx, db); err != nil {
		return err
	}
	return nil
}
