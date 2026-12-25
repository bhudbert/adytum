package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	agendadomain "adytum/internal/core/agenda/domain"
	documentsdomain "adytum/internal/core/documents/domain"
	knowledgedomain "adytum/internal/core/knowledge/domain"
	notesdomain "adytum/internal/core/notes/domain"
	practicaldomain "adytum/internal/core/practical/domain"
	projectsdomain "adytum/internal/core/projects/domain"
	"adytum/internal/core/sync/domain"
	classificationdomain "adytum/internal/shared/classification/domain"
	contactsdomain "adytum/internal/shared/contacts/domain"
)

type SyncRepository struct {
	db *sql.DB
}

func NewSyncRepository(db *sql.DB) *SyncRepository {
	return &SyncRepository{db: db}
}

// EnsureSyncSchema crée les tables de synchronisation PostgreSQL si elles n'existent pas.
func EnsureSyncSchema(ctx context.Context, db *sql.DB) error {
	const query = `
CREATE TABLE IF NOT EXISTS sync_logs (
    id VARCHAR(36) PRIMARY KEY,
    synced_at TIMESTAMP WITH TIME ZONE NOT NULL,
    sync_type VARCHAR(20) NOT NULL,
    direction VARCHAR(10) NOT NULL,
    status VARCHAR(20) NOT NULL,
    items_sent_count INTEGER NOT NULL DEFAULT 0,
    items_received_count INTEGER NOT NULL DEFAULT 0,
    error_message TEXT,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sync_logs_synced_at ON sync_logs(synced_at DESC);

CREATE TABLE IF NOT EXISTS sync_state (
    key VARCHAR(50) PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	_, err := db.ExecContext(ctx, query)
	return err
}

// -----------------------------------------------------------------------------
// SyncLogRepository
// -----------------------------------------------------------------------------

func (r *SyncRepository) Create(ctx context.Context, log *domain.SyncLog) error {
	if err := log.Validate(); err != nil {
		return err
	}
	const query = `
INSERT INTO sync_logs (id, synced_at, sync_type, direction, status, items_sent_count, items_received_count, error_message, duration_ms, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
`
	_, err := r.db.ExecContext(ctx, query,
		log.ID,
		log.SyncedAt,
		string(log.SyncType),
		string(log.Direction),
		string(log.Status),
		log.ItemsSentCount,
		log.ItemsReceivedCount,
		log.ErrorMessage,
		log.DurationMs,
		log.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("postgres create sync log: %w", err)
	}
	return nil
}

func (r *SyncRepository) List(ctx context.Context, limit int) ([]domain.SyncLog, error) {
	if limit <= 0 {
		limit = 20
	}
	const query = `
SELECT id, synced_at, sync_type, direction, status, items_sent_count, items_received_count, error_message, duration_ms, created_at
FROM sync_logs
ORDER BY synced_at DESC, created_at DESC
LIMIT $1
`
	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("postgres list sync logs: %w", err)
	}
	defer rows.Close()

	var logs []domain.SyncLog
	for rows.Next() {
		var l domain.SyncLog
		var errMsg sql.NullString
		if err := rows.Scan(
			&l.ID,
			&l.SyncedAt,
			&l.SyncType,
			&l.Direction,
			&l.Status,
			&l.ItemsSentCount,
			&l.ItemsReceivedCount,
			&errMsg,
			&l.DurationMs,
			&l.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres scan sync log: %w", err)
		}
		if errMsg.Valid {
			l.ErrorMessage = errMsg.String
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

func (r *SyncRepository) GetLatest(ctx context.Context) (*domain.SyncLog, error) {
	logs, err := r.List(ctx, 1)
	if err != nil {
		return nil, err
	}
	if len(logs) == 0 {
		return nil, nil
	}
	return &logs[0], nil
}

// -----------------------------------------------------------------------------
// SyncStateRepository
// -----------------------------------------------------------------------------

func (r *SyncRepository) Get(ctx context.Context, key string) (string, error) {
	const query = `SELECT value FROM sync_state WHERE key = $1`
	var val string
	err := r.db.QueryRowContext(ctx, query, key).Scan(&val)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("postgres get sync state: %w", err)
	}
	return val, nil
}

func (r *SyncRepository) Set(ctx context.Context, key, value string) error {
	const query = `
INSERT INTO sync_state (key, value, updated_at)
VALUES ($1, $2, CURRENT_TIMESTAMP)
ON CONFLICT(key) DO UPDATE SET value = EXCLUDED.value, updated_at = CURRENT_TIMESTAMP
`
	_, err := r.db.ExecContext(ctx, query, key, value)
	if err != nil {
		return fmt.Errorf("postgres set sync state: %w", err)
	}
	return nil
}

func (r *SyncRepository) GetLastSyncedAt(ctx context.Context) (time.Time, error) {
	val, err := r.Get(ctx, domain.StateKeyLastSyncedAt)
	if err != nil || val == "" {
		return time.Time{}, err
	}
	t, err := time.Parse(time.RFC3339, val)
	if err != nil {
		return time.Time{}, nil
	}
	return t, nil
}

func (r *SyncRepository) SetLastSyncedAt(ctx context.Context, t time.Time) error {
	return r.Set(ctx, domain.StateKeyLastSyncedAt, t.UTC().Format(time.RFC3339))
}

// -----------------------------------------------------------------------------
// SyncDataRepository (Delta Export & LWW Ingestion)
// -----------------------------------------------------------------------------

func (r *SyncRepository) ExportChangesSince(ctx context.Context, since time.Time) (*domain.SyncPayload, error) {
	payload := &domain.SyncPayload{
		Timestamp: time.Now().UTC(),
	}

	// 1. Metadata Types
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, name, description, applicable_entity_types, created_at, updated_at FROM metadata_types WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item classificationdomain.MetadataType
				if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err == nil {
					payload.MetadataTypes = append(payload.MetadataTypes, item)
				}
			}
		}
	}

	// 2. Metadata Categories
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, name, description, applicable_entity_types, created_at, updated_at FROM metadata_categories WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item classificationdomain.MetadataCategory
				if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err == nil {
					payload.MetadataCategories = append(payload.MetadataCategories, item)
				}
			}
		}
	}

	// 3. Category Fields
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, category_id, field_key, label, field_type, options, is_required, display_order, created_at, updated_at FROM category_field_definitions WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item classificationdomain.FieldDefinition
				var optStr sql.NullString
				if err := rows.Scan(&item.ID, &item.CategoryID, &item.FieldKey, &item.Label, &item.FieldType, &optStr, &item.IsRequired, &item.DisplayOrder, &item.CreatedAt, &item.UpdatedAt); err == nil {
					if optStr.Valid && optStr.String != "" {
						_ = json.Unmarshal([]byte(optStr.String), &item.Options)
					}
					payload.CategoryFields = append(payload.CategoryFields, item)
				}
			}
		}
	}

	// 4. Metadata Tags
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, name, description, applicable_entity_types, created_at, updated_at FROM metadata_tags WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item classificationdomain.MetadataTag
				if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &item.CreatedAt, &item.UpdatedAt); err == nil {
					payload.MetadataTags = append(payload.MetadataTags, item)
				}
			}
		}
	}

	// 5. Organizations
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, name, kind, email, phone, website, address_first_line, address_second_line, zip_code, city, country, description, created_at, updated_at FROM organizations WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item contactsdomain.Organization
				if err := rows.Scan(&item.ID, &item.Name, &item.Kind, &item.Email, &item.Phone, &item.Website, &item.AddressFirstLine, &item.AddressSecondLine, &item.ZipCode, &item.City, &item.Country, &item.Description, &item.CreatedAt, &item.UpdatedAt); err == nil {
					payload.Organizations = append(payload.Organizations, item)
				}
			}
		}
	}

	// 5b. Persons
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, COALESCE(organization_id, ''), first_name, last_name, COALESCE(nickname, ''), birth_date, COALESCE(email, ''), COALESCE(tel, ''), COALESCE(adress_first_line, ''), COALESCE(adress_second_line, ''), COALESCE(zip_code, ''), COALESCE(city, ''), COALESCE(country, ''), created_at, updated_at FROM persons WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item contactsdomain.Person
				var bDate sql.NullTime
				if err := rows.Scan(&item.ID, &item.OrganizationID, &item.FirstName, &item.LastName, &item.NickName, &bDate, &item.Email, &item.Tel, &item.AdressFirstLine, &item.AdressSecondLine, &item.ZipCode, &item.City, &item.Country, &item.CreatedAt, &item.UpdatedAt); err == nil {
					if bDate.Valid {
						item.BirthDate = bDate.Time
					}
					payload.Persons = append(payload.Persons, item)
				}
			}
		}
	}

	// 6. Projects
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, name, description, COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at FROM projects WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item projectsdomain.Project
				if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.TypeID, &item.CategoryID, &item.CreatedAt, &item.UpdatedAt); err == nil {
					payload.Projects = append(payload.Projects, item)
				}
			}
		}
	}

	// 7. Tasks
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, title, COALESCE(project_id, 0), COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at FROM tasks WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item projectsdomain.Task
				if err := rows.Scan(&item.ID, &item.Title, &item.ProjectID, &item.TypeID, &item.CategoryID, &item.CreatedAt, &item.UpdatedAt); err == nil {
					payload.Tasks = append(payload.Tasks, item)
				}
			}
		}
	}

	// 8. TimeBlocks
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, title, description, start_time, end_time, is_all_day, is_completed, COALESCE(project_id, 0), created_at, updated_at FROM time_blocks WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item agendadomain.TimeBlock
				if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.StartTime, &item.EndTime, &item.IsAllDay, &item.IsCompleted, &item.ProjectID, &item.CreatedAt, &item.UpdatedAt); err == nil {
					payload.TimeBlocks = append(payload.TimeBlocks, item)
				}
			}
		}
	}

	// 9. Notes
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, COALESCE(category_id, 0), COALESCE(type_id, 0), title, COALESCE(slug, ''), summary, content_markdown, entry_type, is_published, created_at, updated_at FROM notes WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item notesdomain.KnowledgeEntry
				if err := rows.Scan(&item.ID, &item.CategoryID, &item.TypeID, &item.Title, &item.Slug, &item.Summary, &item.ContentMarkdown, &item.EntryType, &item.IsPublished, &item.CreatedAt, &item.UpdatedAt); err == nil {
					payload.Notes = append(payload.Notes, item)
				}
			}
		}
	}

	// 10. Note Property Values
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, note_id, COALESCE(field_definition_id, 0), key, value, created_at, updated_at FROM note_property_values WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item notesdomain.EntryPropertyValue
				if err := rows.Scan(&item.ID, &item.EntryID, &item.FieldDefinitionID, &item.Key, &item.Value, &item.CreatedAt, &item.UpdatedAt); err == nil {
					payload.NotePropertyValues = append(payload.NotePropertyValues, item)
				}
			}
		}
	}

	// 11. Note Links
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, source_id, target_type, target_id, relation_type, notes, created_at FROM note_links WHERE created_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item notesdomain.KnowledgeLink
				if err := rows.Scan(&item.ID, &item.SourceID, &item.TargetType, &item.TargetID, &item.RelationType, &item.Notes, &item.CreatedAt); err == nil {
					payload.NoteLinks = append(payload.NoteLinks, item)
				}
			}
		}
	}

	// 11b. Knowledge Domains (UUID-based autonomous domains)
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, parent_id, title, COALESCE(slug, ''), COALESCE(description, ''), COALESCE(color, '#4f46e5'), COALESCE(icon, ''), COALESCE(icon_tone, 'light'), display_order, created_at, updated_at, deleted_at FROM knowledge_domains WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item knowledgedomain.KnowledgeDomain
				if err := rows.Scan(&item.ID, &item.ParentID, &item.Title, &item.Slug, &item.Description, &item.Color, &item.Icon, &item.IconTone, &item.DisplayOrder, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt); err == nil {
					payload.KnowledgeDomains = append(payload.KnowledgeDomains, item)
				}
			}
		}
	}

	// 12. Knowledge Entries (UUID-based structured knowledge)
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, COALESCE(category_id, 0), domain_id, type_id, COALESCE(status, 'DRAFT'), title, COALESCE(slug, ''), summary, content_markdown, entry_type, is_published, COALESCE(display_order, 0), created_at, updated_at, deleted_at FROM knowledge_entries WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item knowledgedomain.KnowledgeEntry
				var statusStr, entryTypeStr string
				if err := rows.Scan(&item.ID, &item.CategoryID, &item.DomainID, &item.TypeID, &statusStr, &item.Title, &item.Slug, &item.Summary, &item.ContentMarkdown, &entryTypeStr, &item.IsPublished, &item.DisplayOrder, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt); err == nil {
					item.EntryType = knowledgedomain.EntryType(entryTypeStr)
					item.Status = knowledgedomain.EntryStatus(statusStr)
					payload.KnowledgeEntries = append(payload.KnowledgeEntries, item)
				}
			}
		}
	}

	// 12b. Knowledge Hierarchies
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, parent_entry_id, child_entry_id, display_order, created_at FROM knowledge_hierarchies WHERE created_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item knowledgedomain.KnowledgeHierarchy
				if err := rows.Scan(&item.ID, &item.ParentEntryID, &item.ChildEntryID, &item.DisplayOrder, &item.CreatedAt); err == nil {
					payload.KnowledgeHierarchies = append(payload.KnowledgeHierarchies, item)
				}
			}
		}
	}

	// 12c. Knowledge Entry Tags
	{
		rows, err := r.db.QueryContext(ctx, `SELECT entry_id, tag_id, created_at FROM knowledge_entry_tags WHERE created_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item domain.KnowledgeEntryTagSync
				if err := rows.Scan(&item.EntryID, &item.TagID, &item.CreatedAt); err == nil {
					payload.KnowledgeEntryTags = append(payload.KnowledgeEntryTags, item)
				}
			}
		}
	}

	// 13. Shopping Items
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, name, default_category, created_at, updated_at FROM shopping_items WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item practicaldomain.ShoppingItem
				if err := rows.Scan(&item.ID, &item.Name, &item.DefaultCategory, &item.CreatedAt, &item.UpdatedAt); err == nil {
					payload.ShoppingItems = append(payload.ShoppingItems, item)
				}
			}
		}
	}

	// 14. Shopping Runs
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, status, completed_at, created_at, updated_at FROM shopping_runs WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item practicaldomain.ShoppingRun
				var compAt sql.NullTime
				if err := rows.Scan(&item.ID, &item.Status, &compAt, &item.CreatedAt, &item.UpdatedAt); err == nil {
					if compAt.Valid {
						item.CompletedAt = &compAt.Time
					}
					payload.ShoppingRuns = append(payload.ShoppingRuns, item)
				}
			}
		}
	}

	// 15. Shopping Run Items
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, run_id, item_id, item_name, category, quantity, notes, is_checked, created_at, updated_at FROM shopping_run_items WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item practicaldomain.ShoppingRunItem
				if err := rows.Scan(&item.ID, &item.RunID, &item.ItemID, &item.ItemName, &item.Category, &item.Quantity, &item.Notes, &item.IsChecked, &item.CreatedAt, &item.UpdatedAt); err == nil {
					payload.ShoppingRunItems = append(payload.ShoppingRunItems, item)
				}
			}
		}
	}

	// 16. Documents
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, title, original_filename, file_type, mime_type, file_path, file_size, COALESCE(width, 0), COALESCE(height, 0), COALESCE(description, ''), COALESCE(category_id, 0), COALESCE(gallery_id, ''), created_at, updated_at FROM documents WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item documentsdomain.Document
				var ft string
				if err := rows.Scan(&item.ID, &item.Title, &item.OriginalFilename, &ft, &item.MimeType, &item.FilePath, &item.FileSize, &item.Width, &item.Height, &item.Description, &item.CategoryID, &item.GalleryID, &item.CreatedAt, &item.UpdatedAt); err == nil {
					item.FileType = documentsdomain.FileType(ft)
					payload.Documents = append(payload.Documents, item)
				}
			}
		}
	}

	// 17. Document Variants
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, document_id, variant_type, file_path, file_size, width, height, created_at FROM document_variants WHERE created_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item documentsdomain.DocumentVariant
				var vt string
				if err := rows.Scan(&item.ID, &item.DocumentID, &vt, &item.FilePath, &item.FileSize, &item.Width, &item.Height, &item.CreatedAt); err == nil {
					item.VariantType = documentsdomain.VariantType(vt)
					payload.DocumentVariants = append(payload.DocumentVariants, item)
				}
			}
		}
	}

	// 18. Image Galleries
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, title, COALESCE(description, ''), COALESCE(category_id, 0), COALESCE(cover_image_id, ''), created_at, updated_at FROM image_galleries WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item documentsdomain.Gallery
				if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.CategoryID, &item.CoverImageID, &item.CreatedAt, &item.UpdatedAt); err == nil {
					payload.Galleries = append(payload.Galleries, item)
				}
			}
		}
	}

	// 19. Music Albums
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, title, COALESCE(artist_person_id, 0), COALESCE(release_year, 0), COALESCE(genre, ''), COALESCE(cover_image_id, ''), COALESCE(description, ''), created_at, updated_at FROM music_albums WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item documentsdomain.MusicAlbum
				if err := rows.Scan(&item.ID, &item.Title, &item.ArtistPersonID, &item.ReleaseYear, &item.Genre, &item.CoverImageID, &item.Description, &item.CreatedAt, &item.UpdatedAt); err == nil {
					payload.MusicAlbums = append(payload.MusicAlbums, item)
				}
			}
		}
	}

	// 20. Audio Tracks
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, document_id, kind, title, artist, album, COALESCE(album_id, ''), COALESCE(artist_person_id, 0), track_number, duration_seconds, genre, year, COALESCE(cover_image_id, ''), created_at, updated_at FROM audio_tracks WHERE updated_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item documentsdomain.AudioTrack
				var kindStr string
				if err := rows.Scan(&item.ID, &item.DocumentID, &kindStr, &item.Title, &item.Artist, &item.Album, &item.AlbumID, &item.ArtistPersonID, &item.TrackNumber, &item.DurationSeconds, &item.Genre, &item.Year, &item.CoverImageID, &item.CreatedAt, &item.UpdatedAt); err == nil {
					item.Kind = documentsdomain.AudioTrackKind(kindStr)
					if !item.Kind.IsValid() {
						item.Kind = documentsdomain.KindMusic
					}
					payload.AudioTracks = append(payload.AudioTracks, item)
				}
			}
		}
	}

	// 21. Entry Audio Attachments
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, entry_id, document_id, label, display_order, created_at FROM entry_audio_attachments WHERE created_at > $1`, since)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item documentsdomain.EntryAudioAttachment
				if err := rows.Scan(&item.ID, &item.EntryID, &item.DocumentID, &item.Label, &item.DisplayOrder, &item.CreatedAt); err == nil {
					payload.EntryAudioAttachments = append(payload.EntryAudioAttachments, item)
				}
			}
		}
	}

	return payload, nil
}

func (r *SyncRepository) ApplyIncomingChanges(ctx context.Context, payload *domain.SyncPayload) (int, error) {
	if payload == nil {
		return 0, nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin sync tx: %w", err)
	}
	defer tx.Rollback()

	appliedCount := 0

	shouldApply := func(table string, id int64, incomingUpdated time.Time) (bool, bool, error) {
		var existingTime time.Time
		err := tx.QueryRowContext(ctx, fmt.Sprintf("SELECT updated_at FROM %s WHERE id = $1", table), id).Scan(&existingTime)
		if errors.Is(err, sql.ErrNoRows) {
			return true, false, nil
		}
		if err != nil {
			return false, false, err
		}
		return incomingUpdated.After(existingTime), true, nil
	}

	shouldApplyString := func(table string, id string, incomingUpdated time.Time) (bool, bool, error) {
		var existingTime time.Time
		err := tx.QueryRowContext(ctx, fmt.Sprintf("SELECT updated_at FROM %s WHERE id = $1", table), id).Scan(&existingTime)
		if errors.Is(err, sql.ErrNoRows) {
			return true, false, nil
		}
		if err != nil {
			return false, false, err
		}
		return incomingUpdated.After(existingTime), true, nil
	}

	// 1. Metadata Types
	for _, item := range payload.MetadataTypes {
		apply, exists, err := shouldApply("metadata_types", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE metadata_types SET name=$1, description=$2, applicable_entity_types=$3, updated_at=$4 WHERE id=$5`,
				item.Name, item.Description, item.ApplicableEntityTypes, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO metadata_types (id, name, description, applicable_entity_types, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`,
				item.ID, item.Name, item.Description, item.ApplicableEntityTypes, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 2. Metadata Categories
	for _, item := range payload.MetadataCategories {
		apply, exists, err := shouldApply("metadata_categories", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE metadata_categories SET name=$1, description=$2, applicable_entity_types=$3, updated_at=$4 WHERE id=$5`,
				item.Name, item.Description, item.ApplicableEntityTypes, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO metadata_categories (id, name, description, applicable_entity_types, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`,
				item.ID, item.Name, item.Description, item.ApplicableEntityTypes, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 3. Category Fields
	for _, item := range payload.CategoryFields {
		apply, exists, err := shouldApply("category_field_definitions", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		optsJSON, _ := json.Marshal(item.Options)
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE category_field_definitions SET category_id=$1, field_key=$2, label=$3, field_type=$4, options=$5, is_required=$6, display_order=$7, updated_at=$8 WHERE id=$9`,
				item.CategoryID, item.FieldKey, item.Label, item.FieldType, string(optsJSON), item.IsRequired, item.DisplayOrder, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO category_field_definitions (id, category_id, field_key, label, field_type, options, is_required, display_order, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
				item.ID, item.CategoryID, item.FieldKey, item.Label, item.FieldType, string(optsJSON), item.IsRequired, item.DisplayOrder, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 4. Metadata Tags
	for _, item := range payload.MetadataTags {
		apply, exists, err := shouldApply("metadata_tags", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE metadata_tags SET name=$1, description=$2, applicable_entity_types=$3, updated_at=$4 WHERE id=$5`,
				item.Name, item.Description, item.ApplicableEntityTypes, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO metadata_tags (id, name, description, applicable_entity_types, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`,
				item.ID, item.Name, item.Description, item.ApplicableEntityTypes, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 5. Organizations
	for _, item := range payload.Organizations {
		apply, exists, err := shouldApply("organizations", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE organizations SET name=$1, kind=$2, email=$3, phone=$4, website=$5, address_first_line=$6, address_second_line=$7, zip_code=$8, city=$9, country=$10, description=$11, updated_at=$12 WHERE id=$13`,
				item.Name, item.Kind, item.Email, item.Phone, item.Website, item.AddressFirstLine, item.AddressSecondLine, item.ZipCode, item.City, item.Country, item.Description, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO organizations (id, name, kind, email, phone, website, address_first_line, address_second_line, zip_code, city, country, description, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
				item.ID, item.Name, item.Kind, item.Email, item.Phone, item.Website, item.AddressFirstLine, item.AddressSecondLine, item.ZipCode, item.City, item.Country, item.Description, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 5b. Persons
	for _, item := range payload.Persons {
		apply, exists, err := shouldApply("persons", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		var bDate any
		if !item.BirthDate.IsZero() {
			bDate = item.BirthDate
		}
		var emailVal any
		if item.Email != "" {
			emailVal = item.Email
		}
		var orgID any
		if strings.TrimSpace(item.OrganizationID) != "" {
			orgID = item.OrganizationID
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE persons SET organization_id=$1, first_name=$2, last_name=$3, nickname=$4, birth_date=$5, email=$6, tel=$7, adress_first_line=$8, adress_second_line=$9, zip_code=$10, city=$11, country=$12, updated_at=$13 WHERE id=$14`,
				orgID, item.FirstName, item.LastName, item.NickName, bDate, emailVal, item.Tel, item.AdressFirstLine, item.AdressSecondLine, item.ZipCode, item.City, item.Country, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO persons (id, organization_id, first_name, last_name, nickname, birth_date, email, tel, adress_first_line, adress_second_line, zip_code, city, country, password, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, '', $14, $15)`,
				item.ID, orgID, item.FirstName, item.LastName, item.NickName, bDate, emailVal, item.Tel, item.AdressFirstLine, item.AdressSecondLine, item.ZipCode, item.City, item.Country, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 6. Projects
	for _, item := range payload.Projects {
		apply, exists, err := shouldApply("projects", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		var typeID, catID *int64
		if item.TypeID > 0 {
			typeID = &item.TypeID
		}
		if item.CategoryID > 0 {
			catID = &item.CategoryID
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE projects SET name=$1, description=$2, type_id=$3, category_id=$4, updated_at=$5 WHERE id=$6`,
				item.Name, item.Description, typeID, catID, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO projects (id, name, description, type_id, category_id, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				item.ID, item.Name, item.Description, typeID, catID, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 7. Tasks
	for _, item := range payload.Tasks {
		apply, exists, err := shouldApply("tasks", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		var projID, typeID, catID *int64
		if item.ProjectID > 0 {
			projID = &item.ProjectID
		}
		if item.TypeID > 0 {
			typeID = &item.TypeID
		}
		if item.CategoryID > 0 {
			catID = &item.CategoryID
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE tasks SET title=$1, project_id=$2, type_id=$3, category_id=$4, updated_at=$5 WHERE id=$6`,
				item.Title, projID, typeID, catID, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO tasks (id, title, project_id, type_id, category_id, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				item.ID, item.Title, projID, typeID, catID, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 8. TimeBlocks
	for _, item := range payload.TimeBlocks {
		apply, exists, err := shouldApply("time_blocks", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		var projID *int64
		if item.ProjectID > 0 {
			projID = &item.ProjectID
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE time_blocks SET title=$1, description=$2, start_time=$3, end_time=$4, is_all_day=$5, is_completed=$6, project_id=$7, updated_at=$8 WHERE id=$9`,
				item.Title, item.Description, item.StartTime, item.EndTime, item.IsAllDay, item.IsCompleted, projID, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO time_blocks (id, title, description, start_time, end_time, is_all_day, is_completed, project_id, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
				item.ID, item.Title, item.Description, item.StartTime, item.EndTime, item.IsAllDay, item.IsCompleted, projID, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 9. Notes
	for _, item := range payload.Notes {
		apply, exists, err := shouldApply("notes", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		var catID *int64
		if item.CategoryID > 0 {
			catID = &item.CategoryID
		}
		var typeID *int64
		if item.TypeID > 0 {
			typeID = &item.TypeID
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE notes SET category_id=$1, type_id=$2, title=$3, slug=$4, summary=$5, content_markdown=$6, entry_type=$7, is_published=$8, updated_at=$9 WHERE id=$10`,
				catID, typeID, item.Title, item.Slug, item.Summary, item.ContentMarkdown, string(item.EntryType), item.IsPublished, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO notes (id, category_id, type_id, title, slug, summary, content_markdown, entry_type, is_published, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
				item.ID, catID, typeID, item.Title, item.Slug, item.Summary, item.ContentMarkdown, string(item.EntryType), item.IsPublished, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 10. Note Property Values
	for _, item := range payload.NotePropertyValues {
		apply, exists, err := shouldApply("note_property_values", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		var fieldDefID *int64
		if item.FieldDefinitionID > 0 {
			fieldDefID = &item.FieldDefinitionID
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE note_property_values SET note_id=$1, field_definition_id=$2, key=$3, value=$4, updated_at=$5 WHERE id=$6`,
				item.EntryID, fieldDefID, item.Key, item.Value, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO note_property_values (id, note_id, field_definition_id, key, value, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				item.ID, item.EntryID, fieldDefID, item.Key, item.Value, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 11. Note Links
	for _, item := range payload.NoteLinks {
		var existsID int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM note_links WHERE id = $1`, item.ID).Scan(&existsID)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.ExecContext(ctx, `INSERT INTO note_links (id, source_id, target_type, target_id, relation_type, notes, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				item.ID, item.SourceID, item.TargetType, item.TargetID, item.RelationType, item.Notes, item.CreatedAt)
			if err == nil {
				appliedCount++
			}
		}
	}

	// 11b. Knowledge Domains (UUID string) - MUST be applied before KnowledgeEntries for domain_id FK
	// Topological order (root -> level 2 -> level 3) to satisfy parent_id FK at any depth
	orderedDomains := make([]knowledgedomain.KnowledgeDomain, 0, len(payload.KnowledgeDomains))
	addedDomain := make(map[string]bool, len(payload.KnowledgeDomains))
	payloadDomainSet := make(map[string]bool, len(payload.KnowledgeDomains))
	for _, item := range payload.KnowledgeDomains {
		payloadDomainSet[item.ID] = true
	}
	for pass := 0; pass < len(payload.KnowledgeDomains); pass++ {
		progressed := false
		for _, item := range payload.KnowledgeDomains {
			if addedDomain[item.ID] {
				continue
			}
			if item.ParentID == nil || *item.ParentID == "" || !payloadDomainSet[*item.ParentID] || addedDomain[*item.ParentID] {
				orderedDomains = append(orderedDomains, item)
				addedDomain[item.ID] = true
				progressed = true
			}
		}
		if !progressed {
			break
		}
	}
	for _, item := range payload.KnowledgeDomains {
		if !addedDomain[item.ID] {
			orderedDomains = append(orderedDomains, item)
		}
	}
	for _, item := range orderedDomains {
		apply, exists, err := shouldApplyString("knowledge_domains", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		color := item.Color
		if color == "" {
			color = "#4f46e5"
		}
		iconTone := item.IconTone
		if iconTone == "" {
			iconTone = "light"
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE knowledge_domains SET parent_id=$1, title=$2, slug=$3, description=$4, color=$5, icon=$6, icon_tone=$7, display_order=$8, updated_at=$9, deleted_at=$10 WHERE id=$11`,
				item.ParentID, item.Title, item.Slug, item.Description, color, item.Icon, iconTone, item.DisplayOrder, item.UpdatedAt, item.DeletedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO knowledge_domains (id, parent_id, title, slug, description, color, icon, icon_tone, display_order, created_at, updated_at, deleted_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
				item.ID, item.ParentID, item.Title, item.Slug, item.Description, color, item.Icon, iconTone, item.DisplayOrder, item.CreatedAt, item.UpdatedAt, item.DeletedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 12. Knowledge Entries (UUID string)
	for _, item := range payload.KnowledgeEntries {
		apply, exists, err := shouldApplyString("knowledge_entries", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		var catID *int64
		if item.CategoryID > 0 {
			catID = &item.CategoryID
		}
		status := string(item.Status)
		if status == "" {
			status = "DRAFT"
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE knowledge_entries SET category_id=$1, domain_id=$2, type_id=$3, status=$4, title=$5, slug=$6, summary=$7, content_markdown=$8, entry_type=$9, is_published=$10, display_order=$11, updated_at=$12, deleted_at=$13 WHERE id=$14`,
				catID, item.DomainID, item.TypeID, status, item.Title, item.Slug, item.Summary, item.ContentMarkdown, string(item.EntryType), item.IsPublished, item.DisplayOrder, item.UpdatedAt, item.DeletedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO knowledge_entries (id, category_id, domain_id, type_id, status, title, slug, summary, content_markdown, entry_type, is_published, display_order, created_at, updated_at, deleted_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
				item.ID, catID, item.DomainID, item.TypeID, status, item.Title, item.Slug, item.Summary, item.ContentMarkdown, string(item.EntryType), item.IsPublished, item.DisplayOrder, item.CreatedAt, item.UpdatedAt, item.DeletedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 12b. Knowledge Hierarchies
	for _, item := range payload.KnowledgeHierarchies {
		var existsID int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM knowledge_hierarchies WHERE parent_entry_id = $1 AND child_entry_id = $2`, item.ParentEntryID, item.ChildEntryID).Scan(&existsID)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.ExecContext(ctx, `INSERT INTO knowledge_hierarchies (id, parent_entry_id, child_entry_id, display_order, created_at) VALUES ($1, $2, $3, $4, $5)`,
				item.ID, item.ParentEntryID, item.ChildEntryID, item.DisplayOrder, item.CreatedAt)
			if err == nil {
				appliedCount++
			}
		} else if err == nil {
			_, err = tx.ExecContext(ctx, `UPDATE knowledge_hierarchies SET display_order = $1 WHERE id = $2`, item.DisplayOrder, existsID)
			if err == nil {
				appliedCount++
			}
		}
	}

	// 12c. Knowledge Entry Tags
	for _, item := range payload.KnowledgeEntryTags {
		createdAt := item.CreatedAt
		if createdAt.IsZero() {
			createdAt = time.Now()
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO knowledge_entry_tags (entry_id, tag_id, created_at) VALUES ($1, $2, $3) ON CONFLICT (entry_id, tag_id) DO NOTHING`,
			item.EntryID, item.TagID, createdAt)
		if err == nil {
			appliedCount++
		}
	}

	// 13. Shopping Items
	for _, item := range payload.ShoppingItems {
		apply, exists, err := shouldApply("shopping_items", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE shopping_items SET name=$1, default_category=$2, updated_at=$3 WHERE id=$4`,
				item.Name, item.DefaultCategory, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO shopping_items (id, name, default_category, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)`,
				item.ID, item.Name, item.DefaultCategory, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 14. Shopping Runs
	for _, item := range payload.ShoppingRuns {
		apply, exists, err := shouldApply("shopping_runs", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE shopping_runs SET status=$1, completed_at=$2, updated_at=$3 WHERE id=$4`,
				item.Status, item.CompletedAt, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO shopping_runs (id, status, completed_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5)`,
				item.ID, item.Status, item.CompletedAt, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 15. Shopping Run Items
	for _, item := range payload.ShoppingRunItems {
		apply, exists, err := shouldApply("shopping_run_items", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE shopping_run_items SET run_id=$1, item_id=$2, item_name=$3, category=$4, quantity=$5, notes=$6, is_checked=$7, updated_at=$8 WHERE id=$9`,
				item.RunID, item.ItemID, item.ItemName, item.Category, item.Quantity, item.Notes, item.IsChecked, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO shopping_run_items (id, run_id, item_id, item_name, category, quantity, notes, is_checked, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
				item.ID, item.RunID, item.ItemID, item.ItemName, item.Category, item.Quantity, item.Notes, item.IsChecked, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 16. Image Galleries (applied before documents due to FK)
	for _, item := range payload.Galleries {
		apply, exists, err := shouldApplyString("image_galleries", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE image_galleries SET title=$1, description=$2, category_id=NULLIF($3, 0), cover_image_id=NULLIF($4, ''), updated_at=$5 WHERE id=$6`,
				item.Title, item.Description, item.CategoryID, item.CoverImageID, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO image_galleries (id, title, description, category_id, cover_image_id, created_at, updated_at) VALUES ($1, $2, $3, NULLIF($4, 0), NULLIF($5, ''), $6, $7)`,
				item.ID, item.Title, item.Description, item.CategoryID, item.CoverImageID, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 17. Documents
	for _, item := range payload.Documents {
		apply, exists, err := shouldApplyString("documents", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE documents SET title=$1, original_filename=$2, file_type=$3, mime_type=$4, file_path=$5, file_size=$6, width=$7, height=$8, description=$9, category_id=NULLIF($10, 0), gallery_id=NULLIF($11, ''), updated_at=$12 WHERE id=$13`,
				item.Title, item.OriginalFilename, string(item.FileType), item.MimeType, item.FilePath, item.FileSize, item.Width, item.Height, item.Description, item.CategoryID, item.GalleryID, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO documents (id, title, original_filename, file_type, mime_type, file_path, file_size, width, height, description, category_id, gallery_id, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, 0), NULLIF($11, ''), $12, $13)`,
				item.ID, item.Title, item.OriginalFilename, string(item.FileType), item.MimeType, item.FilePath, item.FileSize, item.Width, item.Height, item.Description, item.CategoryID, item.GalleryID, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 18. Document Variants
	for _, item := range payload.DocumentVariants {
		var existingID string
		err := tx.QueryRowContext(ctx, `SELECT id FROM document_variants WHERE id = $1`, item.ID).Scan(&existingID)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.ExecContext(ctx, `INSERT INTO document_variants (id, document_id, variant_type, file_path, file_size, width, height, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
				item.ID, item.DocumentID, string(item.VariantType), item.FilePath, item.FileSize, item.Width, item.Height, item.CreatedAt)
			if err == nil {
				appliedCount++
			}
		}
	}

	// 19. Music Albums (after persons & documents due to FKs)
	for _, item := range payload.MusicAlbums {
		apply, exists, err := shouldApplyString("music_albums", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE music_albums SET title=$1, artist_person_id=NULLIF($2, 0), release_year=NULLIF($3, 0), genre=NULLIF($4, ''), cover_image_id=NULLIF($5, ''), description=NULLIF($6, ''), updated_at=$7 WHERE id=$8`,
				item.Title, item.ArtistPersonID, item.ReleaseYear, item.Genre, item.CoverImageID, item.Description, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO music_albums (id, title, artist_person_id, release_year, genre, cover_image_id, description, created_at, updated_at) VALUES ($1, $2, NULLIF($3, 0), NULLIF($4, 0), NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, ''), $8, $9)`,
				item.ID, item.Title, item.ArtistPersonID, item.ReleaseYear, item.Genre, item.CoverImageID, item.Description, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 20. Audio Tracks (after music_albums & documents due to FK)
	for _, item := range payload.AudioTracks {
		apply, exists, err := shouldApplyString("audio_tracks", item.ID, item.UpdatedAt)
		if err != nil || !apply {
			continue
		}
		kindStr := string(item.Kind)
		if !item.Kind.IsValid() {
			kindStr = string(documentsdomain.KindMusic)
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE audio_tracks SET document_id=$1, kind=$2, title=$3, artist=$4, album=$5, album_id=NULLIF($6, ''), artist_person_id=NULLIF($7, 0), track_number=$8, duration_seconds=$9, genre=$10, year=$11, cover_image_id=NULLIF($12, ''), updated_at=$13 WHERE id=$14`,
				item.DocumentID, kindStr, item.Title, item.Artist, item.Album, item.AlbumID, item.ArtistPersonID, item.TrackNumber, item.DurationSeconds, item.Genre, item.Year, item.CoverImageID, item.UpdatedAt, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO audio_tracks (id, document_id, kind, title, artist, album, album_id, artist_person_id, track_number, duration_seconds, genre, year, cover_image_id, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), NULLIF($8, 0), $9, $10, $11, $12, NULLIF($13, ''), $14, $15)`,
				item.ID, item.DocumentID, kindStr, item.Title, item.Artist, item.Album, item.AlbumID, item.ArtistPersonID, item.TrackNumber, item.DurationSeconds, item.Genre, item.Year, item.CoverImageID, item.CreatedAt, item.UpdatedAt)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 21. Entry Audio Attachments
	for _, item := range payload.EntryAudioAttachments {
		var existingID string
		err := tx.QueryRowContext(ctx, `SELECT id FROM entry_audio_attachments WHERE id = $1`, item.ID).Scan(&existingID)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.ExecContext(ctx, `INSERT INTO entry_audio_attachments (id, entry_id, document_id, label, display_order, created_at) VALUES ($1, $2, $3, $4, $5, $6)`,
				item.ID, item.EntryID, item.DocumentID, item.Label, item.DisplayOrder, item.CreatedAt)
			if err == nil {
				appliedCount++
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit sync tx: %w", err)
	}

	return appliedCount, nil
}
