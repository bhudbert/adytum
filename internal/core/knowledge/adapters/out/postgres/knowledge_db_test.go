package postgres

import (
	"context"
	"testing"
	"time"

	"adytum/internal/core/knowledge/domain"
	"github.com/DATA-DOG/go-sqlmock"
)

func TestEnsureKnowledgeSchema(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS knowledge_entries").WillReturnResult(sqlmock.NewResult(0, 0))

	if err := EnsureKnowledgeSchema(context.Background(), db); err != nil {
		t.Fatalf("EnsureKnowledgeSchema returned error: %v", err)
	}
}

func TestCategoryFieldDefinitionRepository(t *testing.T) {
	now := time.Now()

	t.Run("Save UPSERT", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		repo := NewCategoryFieldDefinitionRepository(db)
		fd := &domain.CategoryFieldDefinition{
			CategoryID:   10,
			Key:          "power_watts",
			Label:        "Puissance (W)",
			DataType:     domain.DataTypeInt,
			Required:     true,
			DisplayOrder: 1,
		}

		mock.ExpectQuery("INSERT INTO category_field_definitions").
			WithArgs(fd.CategoryID, fd.Key, fd.Label, string(fd.DataType), fd.EnumOptions, fd.Required, fd.DisplayOrder).
			WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(1, now, now))

		if err := repo.Save(context.Background(), fd); err != nil {
			t.Fatalf("Save failed: %v", err)
		}
		if fd.ID != 1 {
			t.Errorf("expected ID 1, got %d", fd.ID)
		}
	})

	t.Run("ListByCategoryID", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		repo := NewCategoryFieldDefinitionRepository(db)
		mock.ExpectQuery("SELECT id, category_id, key, label, data_type, enum_options, required, display_order, created_at, updated_at").
			WithArgs(int64(10)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "category_id", "key", "label", "data_type", "enum_options", "required", "display_order", "created_at", "updated_at"}).
				AddRow(1, 10, "power_watts", "Puissance (W)", "INT", "", true, 1, now, now))

		defs, err := repo.ListByCategoryID(context.Background(), 10)
		if err != nil || len(defs) != 1 {
			t.Fatalf("ListByCategoryID failed: %v", err)
		}
	})
}

func TestEntryPropertyValueRepository(t *testing.T) {
	now := time.Now()

	t.Run("Save UPSERT", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		repo := NewEntryPropertyValueRepository(db)
		prop := &domain.EntryPropertyValue{
			EntryID:           1,
			FieldDefinitionID: 10,
			Key:               "power_watts",
			Value:             "100",
		}

		mock.ExpectQuery("INSERT INTO entry_property_values").
			WithArgs(prop.EntryID, prop.FieldDefinitionID, prop.Key, prop.Value).
			WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(1, now, now))

		if err := repo.Save(context.Background(), prop); err != nil {
			t.Fatalf("Save failed: %v", err)
		}
		if prop.ID != 1 {
			t.Errorf("expected ID 1, got %d", prop.ID)
		}
	})

	t.Run("ListByEntryID", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		repo := NewEntryPropertyValueRepository(db)
		mock.ExpectQuery("SELECT pv.id, pv.entry_id, COALESCE.*FROM entry_property_values pv").
			WithArgs(int64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "entry_id", "field_definition_id", "key", "value", "created_at", "updated_at", "label", "data_type", "required", "enum_options"}).
				AddRow(1, 1, 10, "power_watts", "100", now, now, "Puissance (W)", "INT", true, ""))

		props, err := repo.ListByEntryID(context.Background(), 1)
		if err != nil || len(props) != 1 {
			t.Fatalf("ListByEntryID failed: %v", err)
		}
		if props[0].Label != "Puissance (W)" {
			t.Errorf("expected label 'Puissance (W)', got %q", props[0].Label)
		}
	})
}

func TestKnowledgeEntryRepository(t *testing.T) {
	now := time.Now()

	t.Run("Create success", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		repo := NewKnowledgeEntryRepository(db)
		entry := &domain.KnowledgeEntry{
			Title:           "Test Entry",
			CategoryID:      1,
			TypeID:          2,
			Slug:            "test-entry",
			Summary:         "Some summary",
			ContentMarkdown: "# Header",
			EntryType:       domain.EntryTypeArticle,
			IsPublished:     true,
		}

		mock.ExpectQuery("INSERT INTO knowledge_entries").
			WithArgs(entry.Title, entry.CategoryID, entry.TypeID, entry.Slug, entry.Summary, entry.ContentMarkdown, string(entry.EntryType), entry.IsPublished).
			WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(1, now, now))

		if err := repo.Create(context.Background(), entry); err != nil {
			t.Fatalf("Create failed: %v", err)
		}
		if entry.ID != 1 {
			t.Errorf("expected ID 1, got %d", entry.ID)
		}
	})

	t.Run("GetByID found", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		repo := NewKnowledgeEntryRepository(db)
		mock.ExpectQuery("SELECT e.id, e.title, COALESCE").
			WithArgs(int64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "title", "category_id", "type_id", "slug", "summary", "content_markdown", "entry_type", "is_published", "created_at", "updated_at", "category_name", "type_name"}).
				AddRow(1, "Test Entry", 1, 2, "test-entry", "Some summary", "# Header", "ARTICLE", true, now, now, "Category 1", "Type 1"))

		entry, err := repo.GetByID(context.Background(), 1)
		if err != nil {
			t.Fatalf("GetByID failed: %v", err)
		}
		if entry.Title != "Test Entry" || entry.CategoryName != "Category 1" || entry.TypeName != "Type 1" || entry.EntryType != domain.EntryTypeArticle {
			t.Errorf("unexpected entry data: %+v", entry)
		}
	})

	t.Run("GetBySlug found", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		repo := NewKnowledgeEntryRepository(db)
		mock.ExpectQuery("SELECT e.id, e.title, COALESCE").
			WithArgs("test-slug").
			WillReturnRows(sqlmock.NewRows([]string{"id", "title", "category_id", "type_id", "slug", "summary", "content_markdown", "entry_type", "is_published", "created_at", "updated_at", "category_name", "type_name"}).
				AddRow(1, "Test Slug Entry", 1, 2, "test-slug", "Some summary", "# Header", "ARTICLE", true, now, now, "Category 1", "Type 1"))

		entry, err := repo.GetBySlug(context.Background(), "test-slug")
		if err != nil {
			t.Fatalf("GetBySlug failed: %v", err)
		}
		if entry.Slug != "test-slug" {
			t.Errorf("unexpected entry slug: %s", entry.Slug)
		}
	})

	t.Run("List", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		repo := NewKnowledgeEntryRepository(db)
		mock.ExpectQuery("SELECT e.id, e.title, COALESCE").
			WillReturnRows(sqlmock.NewRows([]string{"id", "title", "category_id", "type_id", "slug", "summary", "content_markdown", "entry_type", "is_published", "created_at", "updated_at", "category_name", "type_name"}).
				AddRow(1, "Entry 1", 1, 2, "entry-1", "Summary 1", "", "SPEC_SHEET", false, now, now, "Cat 1", "Type 1").
				AddRow(2, "Entry 2", 0, 0, "entry-2", "Summary 2", "", "COURSE", true, now, now, "", ""))

		entries, err := repo.List(context.Background())
		if err != nil || len(entries) != 2 {
			t.Fatalf("List failed: %v, count=%d", err, len(entries))
		}
	})
}

func TestKnowledgeLinkRepository(t *testing.T) {
	now := time.Now()

	t.Run("Create", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		repo := NewKnowledgeLinkRepository(db)
		link := &domain.KnowledgeLink{
			SourceID:     1,
			TargetType:   domain.TargetTypePerson,
			TargetID:     10,
			RelationType: "used_by",
			Notes:        "Note on link",
		}

		mock.ExpectQuery("INSERT INTO knowledge_links").
			WithArgs(link.SourceID, link.TargetType, link.TargetID, link.RelationType, link.Notes).
			WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(1, now))

		if err := repo.Create(context.Background(), link); err != nil {
			t.Fatalf("Create link failed: %v", err)
		}
		if link.ID != 1 {
			t.Errorf("expected ID 1, got %d", link.ID)
		}
	})

	t.Run("ListBySourceID", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		repo := NewKnowledgeLinkRepository(db)
		mock.ExpectQuery("SELECT l.id, l.source_id, l.target_type, l.target_id, l.relation_type, l.notes, l.created_at").
			WithArgs(int64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "source_id", "target_type", "target_id", "relation_type", "notes", "created_at", "target_title"}).
				AddRow(1, 1, "person", 10, "used_by", "Note on link", now, "John Doe"))

		links, err := repo.ListBySourceID(context.Background(), 1)
		if err != nil || len(links) != 1 {
			t.Fatalf("ListBySourceID failed: %v", err)
		}
		if links[0].TargetTitle != "John Doe" {
			t.Errorf("expected target title 'John Doe', got %q", links[0].TargetTitle)
		}
	})
}
