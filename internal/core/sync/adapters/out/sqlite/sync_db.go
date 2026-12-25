package sqlite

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

// EnsureSyncSchema crée les tables de synchronisation si elles n'existent pas.
func EnsureSyncSchema(ctx context.Context, db *sql.DB) error {
	const query = `
CREATE TABLE IF NOT EXISTS sync_logs (
    id TEXT PRIMARY KEY,
    synced_at DATETIME NOT NULL,
    sync_type TEXT NOT NULL,
    direction TEXT NOT NULL,
    status TEXT NOT NULL,
    items_sent_count INTEGER NOT NULL DEFAULT 0,
    items_received_count INTEGER NOT NULL DEFAULT 0,
    error_message TEXT,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sync_logs_synced_at ON sync_logs(synced_at DESC);

CREATE TABLE IF NOT EXISTS sync_state (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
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
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
`
	_, err := r.db.ExecContext(ctx, query,
		log.ID,
		log.SyncedAt.Format(time.RFC3339),
		string(log.SyncType),
		string(log.Direction),
		string(log.Status),
		log.ItemsSentCount,
		log.ItemsReceivedCount,
		log.ErrorMessage,
		log.DurationMs,
		log.CreatedAt.Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("sqlite create sync log: %w", err)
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
ORDER BY synced_at DESC, created_at DESC, rowid DESC
LIMIT ?
`
	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("sqlite list sync logs: %w", err)
	}
	defer rows.Close()

	var logs []domain.SyncLog
	for rows.Next() {
		var l domain.SyncLog
		var syncedAtStr, createdAtStr, errMsg sql.NullString
		if err := rows.Scan(
			&l.ID,
			&syncedAtStr,
			&l.SyncType,
			&l.Direction,
			&l.Status,
			&l.ItemsSentCount,
			&l.ItemsReceivedCount,
			&errMsg,
			&l.DurationMs,
			&createdAtStr,
		); err != nil {
			return nil, fmt.Errorf("sqlite scan sync log: %w", err)
		}
		if syncedAtStr.Valid {
			l.SyncedAt, _ = time.Parse(time.RFC3339, syncedAtStr.String)
		}
		if createdAtStr.Valid {
			l.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr.String)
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
	const query = `SELECT value FROM sync_state WHERE key = ?`
	var val string
	err := r.db.QueryRowContext(ctx, query, key).Scan(&val)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("sqlite get sync state: %w", err)
	}
	return val, nil
}

func (r *SyncRepository) Set(ctx context.Context, key, value string) error {
	const query = `
INSERT INTO sync_state (key, value, updated_at)
VALUES (?, ?, CURRENT_TIMESTAMP)
ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP
`
	_, err := r.db.ExecContext(ctx, query, key, value)
	if err != nil {
		return fmt.Errorf("sqlite set sync state: %w", err)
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
	sinceStr := since.UTC().Format(time.RFC3339)

	// 1. Metadata Types
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, name, description, applicable_entity_types, created_at, updated_at FROM metadata_types WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item classificationdomain.MetadataType
				var cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &cStr, &uStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.MetadataTypes = append(payload.MetadataTypes, item)
				}
			}
		}
	}

	// 2. Metadata Categories
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, name, description, applicable_entity_types, created_at, updated_at FROM metadata_categories WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item classificationdomain.MetadataCategory
				var cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &cStr, &uStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.MetadataCategories = append(payload.MetadataCategories, item)
				}
			}
		}
	}

	// 3. Category Field Definitions
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, category_id, field_key, label, field_type, options, is_required, display_order, created_at, updated_at FROM category_field_definitions WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item classificationdomain.FieldDefinition
				var optStr, cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.CategoryID, &item.FieldKey, &item.Label, &item.FieldType, &optStr, &item.IsRequired, &item.DisplayOrder, &cStr, &uStr); err == nil {
					if optStr.Valid && optStr.String != "" {
						_ = json.Unmarshal([]byte(optStr.String), &item.Options)
					}
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.CategoryFields = append(payload.CategoryFields, item)
				}
			}
		}
	}

	// 4. Metadata Tags
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, name, description, applicable_entity_types, created_at, updated_at FROM metadata_tags WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item classificationdomain.MetadataTag
				var cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.ApplicableEntityTypes, &cStr, &uStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.MetadataTags = append(payload.MetadataTags, item)
				}
			}
		}
	}

	// 5. Organizations
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, name, kind, email, phone, website, address_first_line, address_second_line, zip_code, city, country, description, created_at, updated_at FROM organizations WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item contactsdomain.Organization
				var cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.Name, &item.Kind, &item.Email, &item.Phone, &item.Website, &item.AddressFirstLine, &item.AddressSecondLine, &item.ZipCode, &item.City, &item.Country, &item.Description, &cStr, &uStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.Organizations = append(payload.Organizations, item)
				}
			}
		}
	}

	// 5b. Persons
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, COALESCE(organization_id, ''), first_name, last_name, COALESCE(nickname, ''), COALESCE(birth_date, ''), COALESCE(email, ''), COALESCE(tel, ''), COALESCE(adress_first_line, ''), COALESCE(adress_second_line, ''), COALESCE(zip_code, ''), COALESCE(city, ''), COALESCE(country, ''), created_at, updated_at FROM persons WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item contactsdomain.Person
				var bStr, cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.OrganizationID, &item.FirstName, &item.LastName, &item.NickName, &bStr, &item.Email, &item.Tel, &item.AdressFirstLine, &item.AdressSecondLine, &item.ZipCode, &item.City, &item.Country, &cStr, &uStr); err == nil {
					if bStr.Valid {
						item.BirthDate, _ = time.Parse("2006-01-02", bStr.String)
					}
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.Persons = append(payload.Persons, item)
				}
			}
		}
	}

	// 6. Projects
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, name, description, COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at FROM projects WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item projectsdomain.Project
				var cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.TypeID, &item.CategoryID, &cStr, &uStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.Projects = append(payload.Projects, item)
				}
			}
		}
	}

	// 7. Tasks
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, title, COALESCE(project_id, 0), COALESCE(type_id, 0), COALESCE(category_id, 0), created_at, updated_at FROM tasks WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item projectsdomain.Task
				var cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.Title, &item.ProjectID, &item.TypeID, &item.CategoryID, &cStr, &uStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.Tasks = append(payload.Tasks, item)
				}
			}
		}
	}

	// 8. TimeBlocks
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, title, description, start_time, end_time, is_all_day, is_completed, COALESCE(project_id, 0), created_at, updated_at FROM time_blocks WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item agendadomain.TimeBlock
				var sStr, eStr, cStr, uStr sql.NullString
				var isAllDayInt, isCompletedInt int
				if err := rows.Scan(&item.ID, &item.Title, &item.Description, &sStr, &eStr, &isAllDayInt, &isCompletedInt, &item.ProjectID, &cStr, &uStr); err == nil {
					item.IsAllDay = isAllDayInt != 0
					item.IsCompleted = isCompletedInt != 0
					if sStr.Valid {
						item.StartTime, _ = time.Parse(time.RFC3339, sStr.String)
					}
					if eStr.Valid {
						item.EndTime, _ = time.Parse(time.RFC3339, eStr.String)
					}
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.TimeBlocks = append(payload.TimeBlocks, item)
				}
			}
		}
	}

	// 9. Notes
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, COALESCE(category_id, 0), COALESCE(type_id, 0), title, COALESCE(slug, ''), summary, content_markdown, entry_type, is_published, created_at, updated_at FROM notes WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item notesdomain.KnowledgeEntry
				var isPub int
				var cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.CategoryID, &item.TypeID, &item.Title, &item.Slug, &item.Summary, &item.ContentMarkdown, &item.EntryType, &isPub, &cStr, &uStr); err == nil {
					item.IsPublished = isPub == 1
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.Notes = append(payload.Notes, item)
				}
			}
		}
	}

	// 10. Note Property Values
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, note_id, COALESCE(field_definition_id, 0), key, value, created_at, updated_at FROM note_property_values WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item notesdomain.EntryPropertyValue
				var cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.EntryID, &item.FieldDefinitionID, &item.Key, &item.Value, &cStr, &uStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.NotePropertyValues = append(payload.NotePropertyValues, item)
				}
			}
		}
	}

	// 11. Note Links
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, source_id, target_type, target_id, relation_type, notes, created_at FROM note_links WHERE created_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item notesdomain.KnowledgeLink
				var cStr sql.NullString
				if err := rows.Scan(&item.ID, &item.SourceID, &item.TargetType, &item.TargetID, &item.RelationType, &item.Notes, &cStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					payload.NoteLinks = append(payload.NoteLinks, item)
				}
			}
		}
	}

	// 11b. Knowledge Domains (UUID-based autonomous domains)
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, parent_id, title, COALESCE(slug, ''), COALESCE(description, ''), COALESCE(color, '#4f46e5'), COALESCE(icon, ''), COALESCE(icon_tone, 'light'), display_order, created_at, updated_at, deleted_at FROM knowledge_domains WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item knowledgedomain.KnowledgeDomain
				var cStr, uStr, dStr sql.NullString
				if err := rows.Scan(&item.ID, &item.ParentID, &item.Title, &item.Slug, &item.Description, &item.Color, &item.Icon, &item.IconTone, &item.DisplayOrder, &cStr, &uStr, &dStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					if dStr.Valid && dStr.String != "" {
						t, err := time.Parse(time.RFC3339, dStr.String)
						if err == nil {
							item.DeletedAt = &t
						}
					}
					payload.KnowledgeDomains = append(payload.KnowledgeDomains, item)
				}
			}
		}
	}

	// 12. Knowledge Entries (UUID-based structured knowledge)
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, COALESCE(category_id, 0), domain_id, type_id, COALESCE(status, 'DRAFT'), title, COALESCE(slug, ''), summary, content_markdown, entry_type, is_published, COALESCE(display_order, 0), created_at, updated_at, deleted_at FROM knowledge_entries WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item knowledgedomain.KnowledgeEntry
				var isPub int
				var statusStr, entryTypeStr string
				var cStr, uStr, dStr sql.NullString
				if err := rows.Scan(&item.ID, &item.CategoryID, &item.DomainID, &item.TypeID, &statusStr, &item.Title, &item.Slug, &item.Summary, &item.ContentMarkdown, &entryTypeStr, &isPub, &item.DisplayOrder, &cStr, &uStr, &dStr); err == nil {
					item.EntryType = knowledgedomain.EntryType(entryTypeStr)
					item.Status = knowledgedomain.EntryStatus(statusStr)
					item.IsPublished = isPub == 1
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					if dStr.Valid && dStr.String != "" {
						t, err := time.Parse(time.RFC3339, dStr.String)
						if err == nil {
							item.DeletedAt = &t
						}
					}
					payload.KnowledgeEntries = append(payload.KnowledgeEntries, item)
				}
			}
		}
	}

	// 12b. Knowledge Hierarchies
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, parent_entry_id, child_entry_id, display_order, created_at FROM knowledge_hierarchies WHERE created_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item knowledgedomain.KnowledgeHierarchy
				var cStr sql.NullString
				if err := rows.Scan(&item.ID, &item.ParentEntryID, &item.ChildEntryID, &item.DisplayOrder, &cStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					payload.KnowledgeHierarchies = append(payload.KnowledgeHierarchies, item)
				}
			}
		}
	}

	// 12c. Knowledge Entry Tags
	{
		rows, err := r.db.QueryContext(ctx, `SELECT entry_id, tag_id, created_at FROM knowledge_entry_tags WHERE created_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item domain.KnowledgeEntryTagSync
				var cStr sql.NullString
				if err := rows.Scan(&item.EntryID, &item.TagID, &cStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					payload.KnowledgeEntryTags = append(payload.KnowledgeEntryTags, item)
				}
			}
		}
	}

	// 13. Shopping Items
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, name, default_category, created_at, updated_at FROM shopping_items WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item practicaldomain.ShoppingItem
				var cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.Name, &item.DefaultCategory, &cStr, &uStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.ShoppingItems = append(payload.ShoppingItems, item)
				}
			}
		}
	}

	// 14. Shopping Runs
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, status, completed_at, created_at, updated_at FROM shopping_runs WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item practicaldomain.ShoppingRun
				var compStr, cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.Status, &compStr, &cStr, &uStr); err == nil {
					if compStr.Valid && compStr.String != "" {
						t, err := time.Parse(time.RFC3339, compStr.String)
						if err == nil {
							item.CompletedAt = &t
						}
					}
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.ShoppingRuns = append(payload.ShoppingRuns, item)
				}
			}
		}
	}

	// 15. Shopping Run Items
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, run_id, item_id, item_name, category, quantity, notes, is_checked, created_at, updated_at FROM shopping_run_items WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item practicaldomain.ShoppingRunItem
				var isCheckedInt int
				var cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.RunID, &item.ItemID, &item.ItemName, &item.Category, &item.Quantity, &item.Notes, &isCheckedInt, &cStr, &uStr); err == nil {
					item.IsChecked = isCheckedInt == 1
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.ShoppingRunItems = append(payload.ShoppingRunItems, item)
				}
			}
		}
	}

	// 16. Documents
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, title, original_filename, file_type, mime_type, file_path, file_size, COALESCE(width, 0), COALESCE(height, 0), COALESCE(description, ''), COALESCE(category_id, 0), COALESCE(gallery_id, ''), created_at, updated_at FROM documents WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item documentsdomain.Document
				var ft string
				var cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.Title, &item.OriginalFilename, &ft, &item.MimeType, &item.FilePath, &item.FileSize, &item.Width, &item.Height, &item.Description, &item.CategoryID, &item.GalleryID, &cStr, &uStr); err == nil {
					item.FileType = documentsdomain.FileType(ft)
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.Documents = append(payload.Documents, item)
				}
			}
		}
	}

	// 17. Document Variants
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, document_id, variant_type, file_path, file_size, width, height, created_at FROM document_variants WHERE created_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item documentsdomain.DocumentVariant
				var vt string
				var cStr sql.NullString
				if err := rows.Scan(&item.ID, &item.DocumentID, &vt, &item.FilePath, &item.FileSize, &item.Width, &item.Height, &cStr); err == nil {
					item.VariantType = documentsdomain.VariantType(vt)
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					payload.DocumentVariants = append(payload.DocumentVariants, item)
				}
			}
		}
	}

	// 18. Image Galleries
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, title, COALESCE(description, ''), COALESCE(category_id, 0), COALESCE(cover_image_id, ''), created_at, updated_at FROM image_galleries WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item documentsdomain.Gallery
				var cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.CategoryID, &item.CoverImageID, &cStr, &uStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.Galleries = append(payload.Galleries, item)
				}
			}
		}
	}

	// 19. Music Albums
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, title, COALESCE(artist_person_id, 0), COALESCE(release_year, 0), COALESCE(genre, ''), COALESCE(cover_image_id, ''), COALESCE(description, ''), created_at, updated_at FROM music_albums WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item documentsdomain.MusicAlbum
				var cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.Title, &item.ArtistPersonID, &item.ReleaseYear, &item.Genre, &item.CoverImageID, &item.Description, &cStr, &uStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.MusicAlbums = append(payload.MusicAlbums, item)
				}
			}
		}
	}

	// 20. Audio Tracks
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, document_id, kind, title, artist, album, COALESCE(album_id, ''), COALESCE(artist_person_id, 0), track_number, duration_seconds, genre, year, COALESCE(cover_image_id, ''), created_at, updated_at FROM audio_tracks WHERE updated_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item documentsdomain.AudioTrack
				var kindStr string
				var cStr, uStr sql.NullString
				if err := rows.Scan(&item.ID, &item.DocumentID, &kindStr, &item.Title, &item.Artist, &item.Album, &item.AlbumID, &item.ArtistPersonID, &item.TrackNumber, &item.DurationSeconds, &item.Genre, &item.Year, &item.CoverImageID, &cStr, &uStr); err == nil {
					item.Kind = documentsdomain.AudioTrackKind(kindStr)
					if !item.Kind.IsValid() {
						item.Kind = documentsdomain.KindMusic
					}
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
					if uStr.Valid {
						item.UpdatedAt, _ = time.Parse(time.RFC3339, uStr.String)
					}
					payload.AudioTracks = append(payload.AudioTracks, item)
				}
			}
		}
	}

	// 21. Entry Audio Attachments
	{
		rows, err := r.db.QueryContext(ctx, `SELECT id, entry_id, document_id, label, display_order, created_at FROM entry_audio_attachments WHERE created_at > ?`, sinceStr)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var item documentsdomain.EntryAudioAttachment
				var cStr sql.NullString
				if err := rows.Scan(&item.ID, &item.EntryID, &item.DocumentID, &item.Label, &item.DisplayOrder, &cStr); err == nil {
					if cStr.Valid {
						item.CreatedAt, _ = time.Parse(time.RFC3339, cStr.String)
					}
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

	// Helper pour vérifier si on doit appliquer selon LWW
	shouldApply := func(table string, id int64, incomingUpdated time.Time) (bool, bool, error) {
		var existingUpdatedStr sql.NullString
		err := tx.QueryRowContext(ctx, fmt.Sprintf("SELECT updated_at FROM %s WHERE id = ?", table), id).Scan(&existingUpdatedStr)
		if errors.Is(err, sql.ErrNoRows) {
			return true, false, nil // Existe pas -> Insertion
		}
		if err != nil {
			return false, false, err
		}
		if !existingUpdatedStr.Valid {
			return true, true, nil // Existe sans date -> Mise à jour
		}
		existingTime, err := time.Parse(time.RFC3339, existingUpdatedStr.String)
		if err != nil {
			return true, true, nil
		}
		// Règle LWW : Mise à jour uniquement si la date entrante est strictement plus récente
		return incomingUpdated.After(existingTime), true, nil
	}

	shouldApplyString := func(table string, id string, incomingUpdated time.Time) (bool, bool, error) {
		var existingUpdatedStr sql.NullString
		err := tx.QueryRowContext(ctx, fmt.Sprintf("SELECT updated_at FROM %s WHERE id = ?", table), id).Scan(&existingUpdatedStr)
		if errors.Is(err, sql.ErrNoRows) {
			return true, false, nil // Existe pas -> Insertion
		}
		if err != nil {
			return false, false, err
		}
		if !existingUpdatedStr.Valid {
			return true, true, nil // Existe sans date -> Mise à jour
		}
		existingTime, err := time.Parse(time.RFC3339, existingUpdatedStr.String)
		if err != nil {
			return true, true, nil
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
			_, err = tx.ExecContext(ctx, `UPDATE metadata_types SET name=?, description=?, applicable_entity_types=?, updated_at=? WHERE id=?`,
				item.Name, item.Description, item.ApplicableEntityTypes, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO metadata_types (id, name, description, applicable_entity_types, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
				item.ID, item.Name, item.Description, item.ApplicableEntityTypes, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
			_, err = tx.ExecContext(ctx, `UPDATE metadata_categories SET name=?, description=?, applicable_entity_types=?, updated_at=? WHERE id=?`,
				item.Name, item.Description, item.ApplicableEntityTypes, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO metadata_categories (id, name, description, applicable_entity_types, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
				item.ID, item.Name, item.Description, item.ApplicableEntityTypes, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
			_, err = tx.ExecContext(ctx, `UPDATE category_field_definitions SET category_id=?, field_key=?, label=?, field_type=?, options=?, is_required=?, display_order=?, updated_at=? WHERE id=?`,
				item.CategoryID, item.FieldKey, item.Label, item.FieldType, string(optsJSON), item.IsRequired, item.DisplayOrder, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO category_field_definitions (id, category_id, field_key, label, field_type, options, is_required, display_order, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				item.ID, item.CategoryID, item.FieldKey, item.Label, item.FieldType, string(optsJSON), item.IsRequired, item.DisplayOrder, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
			_, err = tx.ExecContext(ctx, `UPDATE metadata_tags SET name=?, description=?, applicable_entity_types=?, updated_at=? WHERE id=?`,
				item.Name, item.Description, item.ApplicableEntityTypes, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO metadata_tags (id, name, description, applicable_entity_types, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
				item.ID, item.Name, item.Description, item.ApplicableEntityTypes, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
			_, err = tx.ExecContext(ctx, `UPDATE organizations SET name=?, kind=?, email=?, phone=?, website=?, address_first_line=?, address_second_line=?, zip_code=?, city=?, country=?, description=?, updated_at=? WHERE id=?`,
				item.Name, item.Kind, item.Email, item.Phone, item.Website, item.AddressFirstLine, item.AddressSecondLine, item.ZipCode, item.City, item.Country, item.Description, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO organizations (id, name, kind, email, phone, website, address_first_line, address_second_line, zip_code, city, country, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				item.ID, item.Name, item.Kind, item.Email, item.Phone, item.Website, item.AddressFirstLine, item.AddressSecondLine, item.ZipCode, item.City, item.Country, item.Description, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
		var bDate string
		if !item.BirthDate.IsZero() {
			bDate = item.BirthDate.Format("2006-01-02")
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
			_, err = tx.ExecContext(ctx, `UPDATE persons SET organization_id=?, first_name=?, last_name=?, nickname=?, birth_date=?, email=?, tel=?, adress_first_line=?, adress_second_line=?, zip_code=?, city=?, country=?, updated_at=? WHERE id=?`,
				orgID, item.FirstName, item.LastName, item.NickName, bDate, emailVal, item.Tel, item.AdressFirstLine, item.AdressSecondLine, item.ZipCode, item.City, item.Country, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO persons (id, organization_id, first_name, last_name, nickname, birth_date, email, tel, adress_first_line, adress_second_line, zip_code, city, country, password, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '', ?, ?)`,
				item.ID, orgID, item.FirstName, item.LastName, item.NickName, bDate, emailVal, item.Tel, item.AdressFirstLine, item.AdressSecondLine, item.ZipCode, item.City, item.Country, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
			_, err = tx.ExecContext(ctx, `UPDATE projects SET name=?, description=?, type_id=?, category_id=?, updated_at=? WHERE id=?`,
				item.Name, item.Description, typeID, catID, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO projects (id, name, description, type_id, category_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
				item.ID, item.Name, item.Description, typeID, catID, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
			_, err = tx.ExecContext(ctx, `UPDATE tasks SET title=?, project_id=?, type_id=?, category_id=?, updated_at=? WHERE id=?`,
				item.Title, projID, typeID, catID, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO tasks (id, title, project_id, type_id, category_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
				item.ID, item.Title, projID, typeID, catID, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
		isAllDayInt := 0
		if item.IsAllDay {
			isAllDayInt = 1
		}
		isCompletedInt := 0
		if item.IsCompleted {
			isCompletedInt = 1
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE time_blocks SET title=?, description=?, start_time=?, end_time=?, is_all_day=?, is_completed=?, project_id=?, updated_at=? WHERE id=?`,
				item.Title, item.Description, item.StartTime.Format(time.RFC3339), item.EndTime.Format(time.RFC3339), isAllDayInt, isCompletedInt, projID, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO time_blocks (id, title, description, start_time, end_time, is_all_day, is_completed, project_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				item.ID, item.Title, item.Description, item.StartTime.Format(time.RFC3339), item.EndTime.Format(time.RFC3339), isAllDayInt, isCompletedInt, projID, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
		isPub := 0
		if item.IsPublished {
			isPub = 1
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE notes SET category_id=?, type_id=?, title=?, slug=?, summary=?, content_markdown=?, entry_type=?, is_published=?, updated_at=? WHERE id=?`,
				catID, typeID, item.Title, item.Slug, item.Summary, item.ContentMarkdown, string(item.EntryType), isPub, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO notes (id, category_id, type_id, title, slug, summary, content_markdown, entry_type, is_published, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				item.ID, catID, typeID, item.Title, item.Slug, item.Summary, item.ContentMarkdown, string(item.EntryType), isPub, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
			_, err = tx.ExecContext(ctx, `UPDATE note_property_values SET note_id=?, field_definition_id=?, key=?, value=?, updated_at=? WHERE id=?`,
				item.EntryID, fieldDefID, item.Key, item.Value, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO note_property_values (id, note_id, field_definition_id, key, value, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
				item.ID, item.EntryID, fieldDefID, item.Key, item.Value, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
		}
		if err == nil {
			appliedCount++
		}
	}

	// 11. Note Links
	for _, item := range payload.NoteLinks {
		var existsID int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM note_links WHERE id = ?`, item.ID).Scan(&existsID)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.ExecContext(ctx, `INSERT INTO note_links (id, source_id, target_type, target_id, relation_type, notes, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
				item.ID, item.SourceID, item.TargetType, item.TargetID, item.RelationType, item.Notes, item.CreatedAt.Format(time.RFC3339))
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
		var delStr *string
		if item.DeletedAt != nil {
			s := item.DeletedAt.UTC().Format(time.RFC3339)
			delStr = &s
		}
		iconTone := item.IconTone
		if iconTone == "" {
			iconTone = "light"
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE knowledge_domains SET parent_id=?, title=?, slug=?, description=?, color=?, icon=?, icon_tone=?, display_order=?, updated_at=?, deleted_at=? WHERE id=?`,
				item.ParentID, item.Title, item.Slug, item.Description, color, item.Icon, iconTone, item.DisplayOrder, item.UpdatedAt.Format(time.RFC3339), delStr, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO knowledge_domains (id, parent_id, title, slug, description, color, icon, icon_tone, display_order, created_at, updated_at, deleted_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				item.ID, item.ParentID, item.Title, item.Slug, item.Description, color, item.Icon, iconTone, item.DisplayOrder, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339), delStr)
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
		isPub := 0
		if item.IsPublished {
			isPub = 1
		}
		var delStr *string
		if item.DeletedAt != nil {
			s := item.DeletedAt.UTC().Format(time.RFC3339)
			delStr = &s
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE knowledge_entries SET category_id=?, domain_id=?, type_id=?, status=?, title=?, slug=?, summary=?, content_markdown=?, entry_type=?, is_published=?, display_order=?, updated_at=?, deleted_at=? WHERE id=?`,
				catID, item.DomainID, item.TypeID, status, item.Title, item.Slug, item.Summary, item.ContentMarkdown, string(item.EntryType), isPub, item.DisplayOrder, item.UpdatedAt.Format(time.RFC3339), delStr, item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO knowledge_entries (id, category_id, domain_id, type_id, status, title, slug, summary, content_markdown, entry_type, is_published, display_order, created_at, updated_at, deleted_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				item.ID, catID, item.DomainID, item.TypeID, status, item.Title, item.Slug, item.Summary, item.ContentMarkdown, string(item.EntryType), isPub, item.DisplayOrder, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339), delStr)
		}
		if err == nil {
			appliedCount++
		}
	}

	// 12b. Knowledge Hierarchies
	for _, item := range payload.KnowledgeHierarchies {
		var existsID int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM knowledge_hierarchies WHERE parent_entry_id = ? AND child_entry_id = ?`, item.ParentEntryID, item.ChildEntryID).Scan(&existsID)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.ExecContext(ctx, `INSERT INTO knowledge_hierarchies (id, parent_entry_id, child_entry_id, display_order, created_at) VALUES (?, ?, ?, ?, ?)`,
				item.ID, item.ParentEntryID, item.ChildEntryID, item.DisplayOrder, item.CreatedAt.Format(time.RFC3339))
			if err == nil {
				appliedCount++
			}
		} else if err == nil {
			_, err = tx.ExecContext(ctx, `UPDATE knowledge_hierarchies SET display_order = ? WHERE id = ?`, item.DisplayOrder, existsID)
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
		_, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO knowledge_entry_tags (entry_id, tag_id, created_at) VALUES (?, ?, ?)`,
			item.EntryID, item.TagID, createdAt.Format(time.RFC3339))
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
			_, err = tx.ExecContext(ctx, `UPDATE shopping_items SET name=?, default_category=?, updated_at=? WHERE id=?`,
				item.Name, item.DefaultCategory, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO shopping_items (id, name, default_category, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
				item.ID, item.Name, item.DefaultCategory, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
		var compStr *string
		if item.CompletedAt != nil {
			s := item.CompletedAt.UTC().Format(time.RFC3339)
			compStr = &s
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE shopping_runs SET status=?, completed_at=?, updated_at=? WHERE id=?`,
				item.Status, compStr, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO shopping_runs (id, status, completed_at, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
				item.ID, item.Status, compStr, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
		isCheckedInt := 0
		if item.IsChecked {
			isCheckedInt = 1
		}
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE shopping_run_items SET run_id=?, item_id=?, item_name=?, category=?, quantity=?, notes=?, is_checked=?, updated_at=? WHERE id=?`,
				item.RunID, item.ItemID, item.ItemName, item.Category, item.Quantity, item.Notes, isCheckedInt, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO shopping_run_items (id, run_id, item_id, item_name, category, quantity, notes, is_checked, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				item.ID, item.RunID, item.ItemID, item.ItemName, item.Category, item.Quantity, item.Notes, isCheckedInt, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
			_, err = tx.ExecContext(ctx, `UPDATE image_galleries SET title=?, description=?, category_id=NULLIF(?, 0), cover_image_id=NULLIF(?, ''), updated_at=? WHERE id=?`,
				item.Title, item.Description, item.CategoryID, item.CoverImageID, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO image_galleries (id, title, description, category_id, cover_image_id, created_at, updated_at) VALUES (?, ?, ?, NULLIF(?, 0), NULLIF(?, ''), ?, ?)`,
				item.ID, item.Title, item.Description, item.CategoryID, item.CoverImageID, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
			_, err = tx.ExecContext(ctx, `UPDATE documents SET title=?, original_filename=?, file_type=?, mime_type=?, file_path=?, file_size=?, width=?, height=?, description=?, category_id=NULLIF(?, 0), gallery_id=NULLIF(?, ''), updated_at=? WHERE id=?`,
				item.Title, item.OriginalFilename, string(item.FileType), item.MimeType, item.FilePath, item.FileSize, item.Width, item.Height, item.Description, item.CategoryID, item.GalleryID, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO documents (id, title, original_filename, file_type, mime_type, file_path, file_size, width, height, description, category_id, gallery_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, 0), NULLIF(?, ''), ?, ?)`,
				item.ID, item.Title, item.OriginalFilename, string(item.FileType), item.MimeType, item.FilePath, item.FileSize, item.Width, item.Height, item.Description, item.CategoryID, item.GalleryID, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
		}
		if err == nil {
			appliedCount++
		}
	}

	// 18. Document Variants
	for _, item := range payload.DocumentVariants {
		var existingID string
		err := tx.QueryRowContext(ctx, `SELECT id FROM document_variants WHERE id = ?`, item.ID).Scan(&existingID)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.ExecContext(ctx, `INSERT INTO document_variants (id, document_id, variant_type, file_path, file_size, width, height, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				item.ID, item.DocumentID, string(item.VariantType), item.FilePath, item.FileSize, item.Width, item.Height, item.CreatedAt.Format(time.RFC3339))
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
			_, err = tx.ExecContext(ctx, `UPDATE music_albums SET title=?, artist_person_id=NULLIF(?, 0), release_year=NULLIF(?, 0), genre=NULLIF(?, ''), cover_image_id=NULLIF(?, ''), description=NULLIF(?, ''), updated_at=? WHERE id=?`,
				item.Title, item.ArtistPersonID, item.ReleaseYear, item.Genre, item.CoverImageID, item.Description, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO music_albums (id, title, artist_person_id, release_year, genre, cover_image_id, description, created_at, updated_at) VALUES (?, ?, NULLIF(?, 0), NULLIF(?, 0), NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?, ?)`,
				item.ID, item.Title, item.ArtistPersonID, item.ReleaseYear, item.Genre, item.CoverImageID, item.Description, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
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
			_, err = tx.ExecContext(ctx, `UPDATE audio_tracks SET document_id=?, kind=?, title=?, artist=?, album=?, album_id=NULLIF(?, ''), artist_person_id=NULLIF(?, 0), track_number=?, duration_seconds=?, genre=?, year=?, cover_image_id=NULLIF(?, ''), updated_at=? WHERE id=?`,
				item.DocumentID, kindStr, item.Title, item.Artist, item.Album, item.AlbumID, item.ArtistPersonID, item.TrackNumber, item.DurationSeconds, item.Genre, item.Year, item.CoverImageID, item.UpdatedAt.Format(time.RFC3339), item.ID)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO audio_tracks (id, document_id, kind, title, artist, album, album_id, artist_person_id, track_number, duration_seconds, genre, year, cover_image_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, 0), ?, ?, ?, ?, NULLIF(?, ''), ?, ?)`,
				item.ID, item.DocumentID, kindStr, item.Title, item.Artist, item.Album, item.AlbumID, item.ArtistPersonID, item.TrackNumber, item.DurationSeconds, item.Genre, item.Year, item.CoverImageID, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
		}
		if err == nil {
			appliedCount++
		}
	}

	// 21. Entry Audio Attachments
	for _, item := range payload.EntryAudioAttachments {
		var existingID string
		err := tx.QueryRowContext(ctx, `SELECT id FROM entry_audio_attachments WHERE id = ?`, item.ID).Scan(&existingID)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = tx.ExecContext(ctx, `INSERT INTO entry_audio_attachments (id, entry_id, document_id, label, display_order, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
				item.ID, item.EntryID, item.DocumentID, item.Label, item.DisplayOrder, item.CreatedAt.Format(time.RFC3339))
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
