package postgres_test

import (
	"context"
	"testing"
	"time"

	"adytum/internal/core/knowledge/adapters/out/postgres"
	"adytum/internal/core/knowledge/domain"
	"github.com/DATA-DOG/go-sqlmock"
)

func TestPostgresKnowledge_Repositories(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock new: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	now := time.Now()

	t.Run("EnsureSchema", func(t *testing.T) {
		mock.ExpectExec("CREATE TABLE IF NOT EXISTS knowledge_entries").WillReturnResult(sqlmock.NewResult(0, 0))
		if err := postgres.EnsureKnowledgeSchema(ctx, db); err != nil {
			t.Fatalf("ensure schema: %v", err)
		}
	})

	t.Run("EntryRepo_CreateAndGet", func(t *testing.T) {
		repo := postgres.NewKnowledgeEntryRepository(db)

		book := &domain.KnowledgeEntry{
			ID:          "book-1",
			CategoryID:  10,
			Title:       "Guitare",
			Slug:        "guitare",
			Summary:     "Livre guitare",
			EntryType:   domain.EntryTypeBook,
			IsPublished: true,
		}

		mock.ExpectQuery("INSERT INTO knowledge_entries").
			WithArgs(book.ID, book.CategoryID, (*string)(nil), (*int64)(nil), "DRAFT", book.Title, book.Slug, book.Summary, book.ContentMarkdown, "BOOK", true, 0).
			WillReturnRows(sqlmock.NewRows([]string{"created_at", "updated_at"}).AddRow(now, now))

		if err := repo.Create(ctx, book); err != nil {
			t.Fatalf("create error: %v", err)
		}

		cols := []string{
			"id", "category_id", "domain_id", "type_id", "status", "title", "slug", "summary", "content_markdown",
			"entry_type", "is_published", "created_at", "updated_at", "deleted_at", "category_name", "domain_name", "domain_color", "type_name",
		}
		mock.ExpectQuery("SELECT e.id, COALESCE.*FROM knowledge_entries e.*WHERE e.id = \\$1").
			WithArgs("book-1").
			WillReturnRows(sqlmock.NewRows(cols).AddRow(
				"book-1", int64(10), nil, nil, "DRAFT", "Guitare", "guitare", "Livre guitare", "", "BOOK", true, now, now, nil, "Musique", "", "", "",
			))

		mock.ExpectQuery("SELECT t.id, t.name.*FROM knowledge_entry_tags").
			WithArgs("book-1").
			WillReturnRows(sqlmock.NewRows([]string{"id", "name"}))

		got, err := repo.GetByID(ctx, "book-1")
		if err != nil {
			t.Fatalf("get by id: %v", err)
		}
		if got.Title != "Guitare" || got.CategoryName != "Musique" {
			t.Fatalf("unexpected got: %+v", got)
		}
	})

	t.Run("HierarchyRepo_AddChildAndGet", func(t *testing.T) {
		repo := postgres.NewKnowledgeHierarchyRepository(db)

		mock.ExpectExec("INSERT INTO knowledge_hierarchies").
			WithArgs("book-1", "chap-1", 1).
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := repo.AddChild(ctx, "book-1", "chap-1", 1); err != nil {
			t.Fatalf("add child: %v", err)
		}

		cols := []string{"id", "parent_entry_id", "child_entry_id", "display_order", "created_at", "child_title", "child_type"}
		mock.ExpectQuery("SELECT h.id, h.parent_entry_id.*FROM knowledge_hierarchies h.*WHERE h.parent_entry_id = \\$1").
			WithArgs("book-1").
			WillReturnRows(sqlmock.NewRows(cols).AddRow(1, "book-1", "chap-1", 1, now, "Chapitre 1", "CHAPTER"))

		children, err := repo.GetChildren(ctx, "book-1")
		if err != nil || len(children) != 1 {
			t.Fatalf("get children: %v", err)
		}
		if children[0].ChildTitle != "Chapitre 1" {
			t.Fatalf("unexpected child: %+v", children[0])
		}
	})
}
