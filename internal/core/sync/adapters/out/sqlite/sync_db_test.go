package sqlite_test

import (
	"context"
	"testing"
	"time"

	agendadomain "adytum/internal/core/agenda/domain"
	documentsdomain "adytum/internal/core/documents/domain"
	knowledgedomain "adytum/internal/core/knowledge/domain"
	notesdomain "adytum/internal/core/notes/domain"
	practicaldomain "adytum/internal/core/practical/domain"
	projectsdomain "adytum/internal/core/projects/domain"
	syncsqlite "adytum/internal/core/sync/adapters/out/sqlite"
	"adytum/internal/core/sync/domain"
	contactsdomain "adytum/internal/shared/contacts/domain"
	"adytum/internal/shared/sqlite"
)

func TestSyncRepository_SQLite_LogsAndState(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure all schemas: %v", err)
	}

	repo := syncsqlite.NewSyncRepository(db)

	// 1. Test Sync State
	lastTime, err := repo.GetLastSyncedAt(ctx)
	if err != nil {
		t.Fatalf("get initial last synced: %v", err)
	}
	if !lastTime.IsZero() {
		t.Errorf("expected zero time initially, got: %v", lastTime)
	}

	now := time.Now().UTC().Truncate(time.Second)
	if err := repo.SetLastSyncedAt(ctx, now); err != nil {
		t.Fatalf("set last synced at: %v", err)
	}

	retrievedTime, err := repo.GetLastSyncedAt(ctx)
	if err != nil {
		t.Fatalf("get updated last synced: %v", err)
	}
	if retrievedTime.Unix() != now.Unix() {
		t.Errorf("expected %v, got %v", now, retrievedTime)
	}

	// 2. Test Sync Logs
	log1 := domain.NewSyncLog(domain.SyncTypeManual, domain.SyncDirectionFull)
	log1.SyncedAt = time.Now().UTC().Add(-1 * time.Minute)
	log1.MarkSuccess(10, 5, 120*time.Millisecond)

	if err := repo.Create(ctx, log1); err != nil {
		t.Fatalf("create sync log 1: %v", err)
	}

	log2 := domain.NewSyncLog(domain.SyncTypeAuto, domain.SyncDirectionPull)
	log2.SyncedAt = time.Now().UTC()
	log2.MarkFailed(nil, 50*time.Millisecond)

	if err := repo.Create(ctx, log2); err != nil {
		t.Fatalf("create sync log 2: %v", err)
	}

	logs, err := repo.List(ctx, 10)
	if err != nil {
		t.Fatalf("list sync logs: %v", err)
	}
	if len(logs) != 2 {
		t.Fatalf("expected 2 logs, got %d", len(logs))
	}

	latest, err := repo.GetLatest(ctx)
	if err != nil || latest == nil {
		t.Fatalf("get latest log failed: %v", err)
	}
	if latest.ID != log2.ID {
		t.Errorf("expected latest log ID %s, got %s", log2.ID, latest.ID)
	}
}

func TestSyncRepository_SQLite_LWW_Operations(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure all schemas: %v", err)
	}

	repo := syncsqlite.NewSyncRepository(db)

	t1 := time.Now().UTC().Add(-10 * time.Minute).Truncate(time.Second)
	t2 := time.Now().UTC().Add(-5 * time.Minute).Truncate(time.Second)
	t3 := time.Now().UTC().Truncate(time.Second)

	// Ingestion initiale d'entités avec timestamp t1
	initialPayload := &domain.SyncPayload{
		Timestamp: t1,
		Organizations: []contactsdomain.Organization{
			{
				ID:        1,
				Name:      "Adytum Corp",
				Kind:      contactsdomain.OrganizationKindCompany,
				CreatedAt: t1,
				UpdatedAt: t1,
			},
		},
		Persons: []contactsdomain.Person{
			{
				ID:             1,
				OrganizationID: "1",
				FirstName:      "Alice",
				LastName:       "Dupont",
				NickName:       "al",
				Email:          "alice@example.com",
				CreatedAt:      t1,
				UpdatedAt:      t1,
			},
		},
		Projects: []projectsdomain.Project{
			{
				ID:          1,
				Name:        "Projet Alpha",
				Description: "Version 1",
				CreatedAt:   t1,
				UpdatedAt:   t1,
			},
		},
		Tasks: []projectsdomain.Task{
			{
				ID:        1,
				Title:     "Tâche 1",
				ProjectID: 1,
				CreatedAt: t1,
				UpdatedAt: t1,
			},
		},
		TimeBlocks: []agendadomain.TimeBlock{
			{
				ID:          1,
				Title:       "Réunion A",
				Description: "Initiale",
				StartTime:   t1,
				EndTime:     t1.Add(time.Hour),
				CreatedAt:   t1,
				UpdatedAt:   t1,
			},
		},
	}

	applied, err := repo.ApplyIncomingChanges(ctx, initialPayload)
	if err != nil {
		t.Fatalf("initial apply failed: %v", err)
	}
	if applied != 5 {
		t.Errorf("expected 5 applied items, got: %d", applied)
	}

	// 1. Test LWW avec une mise à jour plus récente (t3 > t1) -> DOIT ÊTRE APPLIQUÉE
	newerPayload := &domain.SyncPayload{
		Timestamp: t3,
		Projects: []projectsdomain.Project{
			{
				ID:          1,
				Name:        "Projet Alpha Mis à Jour",
				Description: "Version 2 plus récente",
				CreatedAt:   t1,
				UpdatedAt:   t3,
			},
		},
	}

	appliedNewer, err := repo.ApplyIncomingChanges(ctx, newerPayload)
	if err != nil {
		t.Fatalf("newer apply failed: %v", err)
	}
	if appliedNewer != 1 {
		t.Errorf("expected 1 applied item for newer update, got: %d", appliedNewer)
	}

	// 2. Test LWW avec une mise à jour plus ancienne (t2 < t3) -> DOIT ÊTRE IGNORÉE
	stalePayload := &domain.SyncPayload{
		Timestamp: t2,
		Projects: []projectsdomain.Project{
			{
				ID:          1,
				Name:        "Projet Alpha Périmé",
				Description: "Version écrasée par erreur",
				CreatedAt:   t1,
				UpdatedAt:   t2,
			},
		},
	}

	appliedStale, err := repo.ApplyIncomingChanges(ctx, stalePayload)
	if err != nil {
		t.Fatalf("stale apply failed: %v", err)
	}
	if appliedStale != 0 {
		t.Errorf("expected 0 applied items for stale payload (LWW rule), got: %d", appliedStale)
	}

	// 3. Test ExportChangesSince
	exported, err := repo.ExportChangesSince(ctx, t2)
	if err != nil {
		t.Fatalf("export changes failed: %v", err)
	}
	// Projet 1 a updatedAt = t3 > t2 -> doit être dans l'export
	if len(exported.Projects) != 1 || exported.Projects[0].Name != "Projet Alpha Mis à Jour" {
		t.Errorf("expected exported project with updated name, got: %+v", exported.Projects)
	}
}

func TestSyncRepository_SQLite_Shopping_Sync(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure all schemas: %v", err)
	}

	repo := syncsqlite.NewSyncRepository(db)

	t1 := time.Now().UTC().Add(-10 * time.Minute).Truncate(time.Second)
	t2 := time.Now().UTC().Add(-5 * time.Minute).Truncate(time.Second)
	t3 := time.Now().UTC().Truncate(time.Second)

	// 1. Ingestion initiale de courses avec timestamp t1
	initialPayload := &domain.SyncPayload{
		Timestamp: t1,
		ShoppingItems: []practicaldomain.ShoppingItem{
			{
				ID:              1,
				Name:            "Pommes",
				DefaultCategory: "Fruits",
				CreatedAt:       t1,
				UpdatedAt:       t1,
			},
		},
		ShoppingRuns: []practicaldomain.ShoppingRun{
			{
				ID:        1,
				Status:    practicaldomain.StatusPending,
				CreatedAt: t1,
				UpdatedAt: t1,
			},
		},
		ShoppingRunItems: []practicaldomain.ShoppingRunItem{
			{
				ID:        1,
				RunID:     1,
				ItemID:    1,
				ItemName:  "Pommes",
				Category:  "Fruits",
				Quantity:  2,
				Notes:     "Bio",
				IsChecked: false,
				CreatedAt: t1,
				UpdatedAt: t1,
			},
		},
	}

	applied, err := repo.ApplyIncomingChanges(ctx, initialPayload)
	if err != nil {
		t.Fatalf("initial shopping apply failed: %v", err)
	}
	if applied != 3 {
		t.Errorf("expected 3 applied shopping items, got: %d", applied)
	}

	// 2. Test LWW avec mise à jour plus récente (t3 > t1) -> article coché
	newerPayload := &domain.SyncPayload{
		Timestamp: t3,
		ShoppingRunItems: []practicaldomain.ShoppingRunItem{
			{
				ID:        1,
				RunID:     1,
				ItemID:    1,
				ItemName:  "Pommes",
				Category:  "Fruits",
				Quantity:  2,
				Notes:     "Bio",
				IsChecked: true,
				CreatedAt: t1,
				UpdatedAt: t3,
			},
		},
	}

	appliedNewer, err := repo.ApplyIncomingChanges(ctx, newerPayload)
	if err != nil {
		t.Fatalf("newer shopping apply failed: %v", err)
	}
	if appliedNewer != 1 {
		t.Errorf("expected 1 applied shopping item for newer update, got: %d", appliedNewer)
	}

	// 3. Test LWW avec mise à jour plus ancienne (t2 < t3) -> doit être ignorée
	stalePayload := &domain.SyncPayload{
		Timestamp: t2,
		ShoppingRunItems: []practicaldomain.ShoppingRunItem{
			{
				ID:        1,
				RunID:     1,
				ItemID:    1,
				ItemName:  "Pommes",
				Category:  "Fruits",
				Quantity:  2,
				Notes:     "Bio",
				IsChecked: false,
				CreatedAt: t1,
				UpdatedAt: t2,
			},
		},
	}

	appliedStale, err := repo.ApplyIncomingChanges(ctx, stalePayload)
	if err != nil {
		t.Fatalf("stale shopping apply failed: %v", err)
	}
	if appliedStale != 0 {
		t.Errorf("expected 0 applied items for stale shopping payload (LWW rule), got: %d", appliedStale)
	}

	// 4. Test ExportChangesSince(ctx, t2)
	exported, err := repo.ExportChangesSince(ctx, t2)
	if err != nil {
		t.Fatalf("export shopping changes failed: %v", err)
	}
	if len(exported.ShoppingRunItems) != 1 {
		t.Fatalf("expected 1 exported shopping run item, got: %d", len(exported.ShoppingRunItems))
	}
	if !exported.ShoppingRunItems[0].IsChecked {
		t.Errorf("expected exported item to have IsChecked = true, got: false")
	}
}

func TestSyncRepository_SQLite_Documents_LWW(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure all schemas: %v", err)
	}

	repo := syncsqlite.NewSyncRepository(db)

	baseTime := time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)
	t1 := baseTime
	t2 := baseTime.Add(1 * time.Hour)
	t3 := baseTime.Add(2 * time.Hour)

	// 1. Ingestion initiale
	initialPayload := &domain.SyncPayload{
		Timestamp: t1,
		Documents: []documentsdomain.Document{
			{
				ID:               "sync-doc-1",
				Title:            "Plan d'architecture",
				OriginalFilename: "arch.pdf",
				FileType:         documentsdomain.FileTypePDF,
				MimeType:         "application/pdf",
				FilePath:         "/uploads/arch.pdf",
				FileSize:         1024,
				CreatedAt:        t1,
				UpdatedAt:        t1,
			},
		},
	}

	applied, err := repo.ApplyIncomingChanges(ctx, initialPayload)
	if err != nil {
		t.Fatalf("initial documents apply failed: %v", err)
	}
	if applied != 1 {
		t.Errorf("expected 1 applied document, got %d", applied)
	}

	// 2. Test LWW avec mise à jour plus récente (t3 > t1)
	newerPayload := &domain.SyncPayload{
		Timestamp: t3,
		Documents: []documentsdomain.Document{
			{
				ID:               "sync-doc-1",
				Title:            "Plan d'architecture V2",
				OriginalFilename: "arch.pdf",
				FileType:         documentsdomain.FileTypePDF,
				MimeType:         "application/pdf",
				FilePath:         "/uploads/arch.pdf",
				FileSize:         2048,
				CreatedAt:        t1,
				UpdatedAt:        t3,
			},
		},
	}

	appliedNewer, err := repo.ApplyIncomingChanges(ctx, newerPayload)
	if err != nil {
		t.Fatalf("newer document apply failed: %v", err)
	}
	if appliedNewer != 1 {
		t.Errorf("expected 1 applied document, got %d", appliedNewer)
	}

	// 3. Test LWW avec mise à jour plus ancienne (t2 < t3) -> ignorée
	stalePayload := &domain.SyncPayload{
		Timestamp: t2,
		Documents: []documentsdomain.Document{
			{
				ID:               "sync-doc-1",
				Title:            "Plan d'architecture OBSOLETE",
				OriginalFilename: "arch.pdf",
				FileType:         documentsdomain.FileTypePDF,
				MimeType:         "application/pdf",
				FilePath:         "/uploads/arch.pdf",
				FileSize:         512,
				CreatedAt:        t1,
				UpdatedAt:        t2,
			},
		},
	}

	appliedStale, err := repo.ApplyIncomingChanges(ctx, stalePayload)
	if err != nil {
		t.Fatalf("stale document apply failed: %v", err)
	}
	if appliedStale != 0 {
		t.Errorf("expected 0 applied documents for stale payload, got %d", appliedStale)
	}

	// 4. Test ExportChangesSince(ctx, t2)
	exported, err := repo.ExportChangesSince(ctx, t2)
	if err != nil {
		t.Fatalf("export documents changes failed: %v", err)
	}
	if len(exported.Documents) != 1 {
		t.Fatalf("expected 1 exported document, got %d", len(exported.Documents))
	}
	if exported.Documents[0].Title != "Plan d'architecture V2" {
		t.Errorf("expected 'Plan d'architecture V2', got '%s'", exported.Documents[0].Title)
	}
}

func TestSyncRepository_SQLite_Galleries_LWW(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure all schemas: %v", err)
	}

	repo := syncsqlite.NewSyncRepository(db)

	t1 := time.Now().UTC().Add(-10 * time.Minute).Truncate(time.Second)
	t2 := time.Now().UTC().Add(-5 * time.Minute).Truncate(time.Second)
	t3 := time.Now().UTC().Truncate(time.Second)

	// 1. Initial ingestion
	initialPayload := &domain.SyncPayload{
		Timestamp: t1,
		Galleries: []documentsdomain.Gallery{
			{
				ID:          "sync-gal-1",
				Title:       "Vacances",
				Description: "Photos été",
				CreatedAt:   t1,
				UpdatedAt:   t1,
			},
		},
	}

	applied, err := repo.ApplyIncomingChanges(ctx, initialPayload)
	if err != nil {
		t.Fatalf("initial gallery apply failed: %v", err)
	}
	if applied != 1 {
		t.Errorf("expected 1 applied gallery, got %d", applied)
	}

	// 2. Newer update (t3 > t1)
	newerPayload := &domain.SyncPayload{
		Timestamp: t3,
		Galleries: []documentsdomain.Gallery{
			{
				ID:          "sync-gal-1",
				Title:       "Vacances 2026",
				Description: "Photos été 2026",
				CreatedAt:   t1,
				UpdatedAt:   t3,
			},
		},
	}
	appliedNewer, err := repo.ApplyIncomingChanges(ctx, newerPayload)
	if err != nil {
		t.Fatalf("newer gallery apply failed: %v", err)
	}
	if appliedNewer != 1 {
		t.Errorf("expected 1 applied gallery, got %d", appliedNewer)
	}

	// 3. Stale update (t2 < t3)
	stalePayload := &domain.SyncPayload{
		Timestamp: t2,
		Galleries: []documentsdomain.Gallery{
			{
				ID:          "sync-gal-1",
				Title:       "Vacances OBSOLETE",
				CreatedAt:   t1,
				UpdatedAt:   t2,
			},
		},
	}
	appliedStale, err := repo.ApplyIncomingChanges(ctx, stalePayload)
	if err != nil {
		t.Fatalf("stale gallery apply failed: %v", err)
	}
	if appliedStale != 0 {
		t.Errorf("expected 0 applied gallery, got %d", appliedStale)
	}

	// 4. Export changes since t2
	exported, err := repo.ExportChangesSince(ctx, t2)
	if err != nil {
		t.Fatalf("export galleries failed: %v", err)
	}
	if len(exported.Galleries) != 1 {
		t.Fatalf("expected 1 exported gallery, got %d", len(exported.Galleries))
	}
	if exported.Galleries[0].Title != "Vacances 2026" {
		t.Errorf("expected 'Vacances 2026', got '%s'", exported.Galleries[0].Title)
	}
}

func TestSyncRepository_SQLite_Audio_LWW(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure all schemas: %v", err)
	}

	repo := syncsqlite.NewSyncRepository(db)

	t1 := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	t3 := time.Date(2026, 1, 3, 10, 0, 0, 0, time.UTC)

	// 1. Initial insert of document + audio track + knowledge entry
	initialPayload := &domain.SyncPayload{
		Timestamp: t1,
		Notes: []notesdomain.KnowledgeEntry{
			{
				ID:        1,
				Title:     "Test Knowledge Note",
				CreatedAt: t1,
				UpdatedAt: t1,
			},
		},
		Documents: []documentsdomain.Document{
			{
				ID:               "sync-audio-doc-1",
				Title:            "Song Track",
				OriginalFilename: "song.mp3",
				FileType:         documentsdomain.FileTypeAudio,
				MimeType:         "audio/mpeg",
				FilePath:         "/tmp/song.mp3",
				FileSize:         5000,
				CreatedAt:        t1,
				UpdatedAt:        t1,
			},
		},
		MusicAlbums: []documentsdomain.MusicAlbum{
			{
				ID:          "sync-album-1",
				Title:       "Album X",
				ReleaseYear: 2026,
				Genre:       "Rock",
				CreatedAt:   t1,
				UpdatedAt:   t1,
			},
		},
		AudioTracks: []documentsdomain.AudioTrack{
			{
				ID:              "sync-track-1",
				DocumentID:      "sync-audio-doc-1",
				Kind:            documentsdomain.KindMusic,
				Title:           "Original Title",
				Artist:          "Artist A",
				Album:           "Album X",
				AlbumID:         "sync-album-1",
				TrackNumber:     1,
				DurationSeconds: 180,
				Genre:           "Rock",
				Year:            2026,
				CreatedAt:       t1,
				UpdatedAt:       t1,
			},
		},
		EntryAudioAttachments: []documentsdomain.EntryAudioAttachment{
			{
				ID:           "sync-att-1",
				EntryID:      1,
				DocumentID:   "sync-audio-doc-1",
				Label:        "Chorus sample",
				DisplayOrder: 1,
				CreatedAt:    t1,
			},
		},
	}

	applied, err := repo.ApplyIncomingChanges(ctx, initialPayload)
	if err != nil {
		t.Fatalf("initial audio apply failed: %v", err)
	}
	if applied != 5 {
		t.Errorf("expected 5 applied items (entry + doc + album + track + attachment), got %d", applied)
	}

	// 2. Newer update (t3 > t1)
	newerPayload := &domain.SyncPayload{
		Timestamp: t3,
		AudioTracks: []documentsdomain.AudioTrack{
			{
				ID:              "sync-track-1",
				DocumentID:      "sync-audio-doc-1",
				Title:           "Updated Title",
				Artist:          "Artist A",
				Album:           "Album X",
				TrackNumber:     1,
				DurationSeconds: 180,
				Genre:           "Rock",
				Year:            2026,
				CreatedAt:       t1,
				UpdatedAt:       t3,
			},
		},
	}
	appliedNewer, err := repo.ApplyIncomingChanges(ctx, newerPayload)
	if err != nil {
		t.Fatalf("newer track apply failed: %v", err)
	}
	if appliedNewer != 1 {
		t.Errorf("expected 1 applied track, got %d", appliedNewer)
	}

	// 3. Stale update (t2 < t3)
	stalePayload := &domain.SyncPayload{
		Timestamp: t2,
		AudioTracks: []documentsdomain.AudioTrack{
			{
				ID:              "sync-track-1",
				DocumentID:      "sync-audio-doc-1",
				Title:           "Obsolete Title",
				Artist:          "Artist A",
				Album:           "Album X",
				TrackNumber:     1,
				DurationSeconds: 180,
				Genre:           "Rock",
				Year:            2026,
				CreatedAt:       t1,
				UpdatedAt:       t2,
			},
		},
	}
	appliedStale, err := repo.ApplyIncomingChanges(ctx, stalePayload)
	if err != nil {
		t.Fatalf("stale track apply failed: %v", err)
	}
	if appliedStale != 0 {
		t.Errorf("expected 0 applied track, got %d", appliedStale)
	}

	// 4. Export changes since t2
	exported, err := repo.ExportChangesSince(ctx, t2)
	if err != nil {
		t.Fatalf("export audio failed: %v", err)
	}
	if len(exported.AudioTracks) != 1 {
		t.Fatalf("expected 1 exported track, got %d", len(exported.AudioTracks))
	}
	if exported.AudioTracks[0].Title != "Updated Title" {
		t.Errorf("expected 'Updated Title', got '%s'", exported.AudioTracks[0].Title)
	}
}

func TestSyncRepository_SQLite_StructuredKnowledge(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure all schemas: %v", err)
	}

	repo := syncsqlite.NewSyncRepository(db)

	t0 := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	t1 := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	t3 := time.Date(2026, 1, 3, 10, 0, 0, 0, time.UTC)

	// Seed metadata_types and metadata_tags for foreign keys at t0
	if _, err := db.ExecContext(ctx, `INSERT INTO metadata_types (id, name, applicable_entity_types, created_at, updated_at) VALUES (1, 'Doc', 'knowledge', ?, ?)`, t0.Format(time.RFC3339), t0.Format(time.RFC3339)); err != nil {
		t.Fatalf("seed metadata_types: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO metadata_tags (id, name, applicable_entity_types, created_at, updated_at) VALUES (1, 'Go', 'knowledge', ?, ?)`, t0.Format(time.RFC3339), t0.Format(time.RFC3339)); err != nil {
		t.Fatalf("seed metadata_tags: %v", err)
	}

	typeID := int64(1)
	domainID := "dom-uuid-1"

	// 1. Initial insert of KnowledgeDomains, KnowledgeEntries (Book + Chapter), KnowledgeHierarchy, and KnowledgeEntryTag
	initialPayload := &domain.SyncPayload{
		Timestamp: t1,
		KnowledgeDomains: []knowledgedomain.KnowledgeDomain{
			{
				ID:          domainID,
				Title:       "Développement",
				Slug:        "developpement",
				Description: "Manuels techniques",
				Color:       "#0284c7",
				CreatedAt:   t1,
				UpdatedAt:   t1,
			},
		},
		KnowledgeEntries: []knowledgedomain.KnowledgeEntry{
			{
				ID:              "book-uuid-1",
				DomainID:        &domainID,
				TypeID:          &typeID,
				Status:          knowledgedomain.StatusReview,
				Title:           "Guide Go",
				Slug:            "guide-go",
				ContentMarkdown: "# Guide Go",
				EntryType:       knowledgedomain.EntryTypeBook,
				IsPublished:     true,
				CreatedAt:       t1,
				UpdatedAt:       t1,
			},
			{
				ID:              "chap-uuid-1",
				Status:          knowledgedomain.StatusDraft,
				Title:           "Introduction",
				Slug:            "intro",
				ContentMarkdown: "## Bienvenue",
				EntryType:       knowledgedomain.EntryTypeChapter,
				IsPublished:     true,
				CreatedAt:       t1,
				UpdatedAt:       t1,
			},
		},
		KnowledgeHierarchies: []knowledgedomain.KnowledgeHierarchy{
			{
				ID:            1,
				ParentEntryID: "book-uuid-1",
				ChildEntryID:  "chap-uuid-1",
				DisplayOrder:  1,
				CreatedAt:     t1,
			},
		},
		KnowledgeEntryTags: []domain.KnowledgeEntryTagSync{
			{
				EntryID:   "book-uuid-1",
				TagID:     1,
				CreatedAt: t1,
			},
		},
	}

	applied, err := repo.ApplyIncomingChanges(ctx, initialPayload)
	if err != nil {
		t.Fatalf("initial knowledge apply failed: %v", err)
	}
	if applied != 5 {
		t.Errorf("expected 5 applied items (1 domain + 2 entries + 1 hierarchy + 1 tag), got %d", applied)
	}

	// 2. Newer update (t3 > t1)
	newerPayload := &domain.SyncPayload{
		Timestamp: t3,
		KnowledgeEntries: []knowledgedomain.KnowledgeEntry{
			{
				ID:              "book-uuid-1",
				TypeID:          &typeID,
				Status:          knowledgedomain.StatusCompleted,
				Title:           "Guide Go Avancé",
				Slug:            "guide-go-avance",
				ContentMarkdown: "# Guide Go Avancé",
				EntryType:       knowledgedomain.EntryTypeBook,
				IsPublished:     true,
				CreatedAt:       t1,
				UpdatedAt:       t3,
			},
		},
	}
	appliedNewer, err := repo.ApplyIncomingChanges(ctx, newerPayload)
	if err != nil {
		t.Fatalf("newer knowledge apply failed: %v", err)
	}
	if appliedNewer != 1 {
		t.Errorf("expected 1 applied entry, got %d", appliedNewer)
	}

	// 3. Stale update (t2 < t3)
	stalePayload := &domain.SyncPayload{
		Timestamp: t2,
		KnowledgeEntries: []knowledgedomain.KnowledgeEntry{
			{
				ID:              "book-uuid-1",
				Status:          knowledgedomain.StatusDraft,
				Title:           "Guide Go Obsolète",
				EntryType:       knowledgedomain.EntryTypeBook,
				CreatedAt:       t1,
				UpdatedAt:       t2,
			},
		},
	}
	appliedStale, err := repo.ApplyIncomingChanges(ctx, stalePayload)
	if err != nil {
		t.Fatalf("stale knowledge apply failed: %v", err)
	}
	if appliedStale != 0 {
		t.Errorf("expected 0 applied entry for stale LWW, got %d", appliedStale)
	}

	// 4. Export changes since t2
	exported, err := repo.ExportChangesSince(ctx, t2)
	if err != nil {
		t.Fatalf("export knowledge failed: %v", err)
	}
	if len(exported.KnowledgeEntries) != 1 {
		t.Fatalf("expected 1 exported knowledge entry, got %d", len(exported.KnowledgeEntries))
	}
	if exported.KnowledgeEntries[0].Title != "Guide Go Avancé" {
		t.Errorf("expected 'Guide Go Avancé', got '%s'", exported.KnowledgeEntries[0].Title)
	}
	if exported.KnowledgeEntries[0].Status != knowledgedomain.StatusCompleted {
		t.Errorf("expected status 'COMPLETED', got '%s'", exported.KnowledgeEntries[0].Status)
	}

	// Export tags since t0
	exportedAll, err := repo.ExportChangesSince(ctx, t0)
	if err != nil {
		t.Fatalf("export all failed: %v", err)
	}
	if len(exportedAll.KnowledgeDomains) != 1 || exportedAll.KnowledgeDomains[0].Title != "Développement" {
		t.Fatalf("expected 1 exported knowledge domain, got %+v", exportedAll.KnowledgeDomains)
	}
	if len(exportedAll.KnowledgeEntryTags) != 1 {
		t.Fatalf("expected 1 exported knowledge tag, got %d", len(exportedAll.KnowledgeEntryTags))
	}
}


