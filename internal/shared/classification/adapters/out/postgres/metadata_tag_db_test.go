package postgres

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	classificationdomain "adytum/internal/shared/classification/domain"
	"github.com/DATA-DOG/go-sqlmock"
)

func TestMetadataTagRepository(t *testing.T) {
	now := time.Now()
	cols := []string{"id", "name", "description", "applicable_entity_types", "created_at", "updated_at"}

	t.Run("EnsureMetadataTagSchema", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		mock.ExpectExec("CREATE TABLE IF NOT EXISTS metadata_tags").WillReturnResult(sqlmock.NewResult(0, 0))
		if err := EnsureMetadataTagSchema(context.Background(), db); err != nil {
			t.Fatalf("EnsureMetadataTagSchema error: %v", err)
		}
	})

	t.Run("List & ListForEntity", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &MetadataTagRepository{db: db}

		rows1 := sqlmock.NewRows(cols).AddRow(1, "Tag1", "Desc1", "task", now, now)
		mock.ExpectQuery("SELECT id, name, description, applicable_entity_types, created_at, updated_at FROM metadata_tags ORDER BY").WillReturnRows(rows1)
		res1, err := repo.List(context.Background())
		if err != nil || len(res1) != 1 {
			t.Fatalf("unexpected list: %#v, err: %v", res1, err)
		}

		rows2 := sqlmock.NewRows(cols).AddRow(1, "Tag1", "Desc1", "task", now, now)
		mock.ExpectQuery("SELECT id, name, description, applicable_entity_types, created_at, updated_at FROM metadata_tags WHERE applicable_entity_types LIKE").
			WithArgs("%task%").
			WillReturnRows(rows2)
		res2, err := repo.ListForEntity(context.Background(), "task")
		if err != nil || len(res2) != 1 {
			t.Fatalf("unexpected listForEntity: %#v, err: %v", res2, err)
		}
	})

	t.Run("Create validation & success", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &MetadataTagRepository{db: db}

		_, err := repo.Create(context.Background(), classificationdomain.MetadataTag{Name: "", ApplicableEntityTypes: "task"})
		if err == nil {
			t.Fatal("expected validation error")
		}

		rows := sqlmock.NewRows(cols).AddRow(10, "Tag10", "Desc10", "task", now, now)
		mock.ExpectQuery("INSERT INTO metadata_tags").
			WithArgs("Tag10", "Desc10", "task").
			WillReturnRows(rows)

		created, err := repo.Create(context.Background(), classificationdomain.MetadataTag{Name: "Tag10", Description: "Desc10", ApplicableEntityTypes: "task"})
		if err != nil || created.ID != 10 {
			t.Fatalf("unexpected create: %#v, err: %v", created, err)
		}
	})

	t.Run("FindByID", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &MetadataTagRepository{db: db}

		rows := sqlmock.NewRows(cols).AddRow(5, "Tag5", "Desc5", "task", now, now)
		mock.ExpectQuery("SELECT id, name, description.*WHERE id = \\$1").
			WithArgs(int64(5)).
			WillReturnRows(rows)

		got, err := repo.FindByID(context.Background(), 5)
		if err != nil || got.ID != 5 {
			t.Fatalf("unexpected findByID: %#v, err: %v", got, err)
		}
	})

	t.Run("Update & Delete", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &MetadataTagRepository{db: db}

		mock.ExpectQuery("UPDATE metadata_tags").
			WithArgs("urgent", "Priority", "task,project", int64(1)).
			WillReturnRows(sqlmock.NewRows(cols).AddRow(1, "urgent", "Priority", "task,project", now, now))

		got, err := repo.Update(context.Background(), classificationdomain.MetadataTag{ID: 1, Name: "urgent", Description: "Priority", ApplicableEntityTypes: "task,project"})
		if err != nil || got.ID != 1 || got.Name != "urgent" {
			t.Fatalf("unexpected metadata tag update: %#v, err: %v", got, err)
		}

		mock.ExpectExec("DELETE FROM metadata_tags").WithArgs(int64(1)).WillReturnResult(sqlmock.NewResult(0, 1))
		if err := repo.Delete(context.Background(), 1); err != nil {
			t.Fatalf("unexpected delete error: %v", err)
		}

		mock.ExpectExec("DELETE FROM metadata_tags").WithArgs(int64(99)).WillReturnResult(sqlmock.NewResult(0, 0))
		err = repo.Delete(context.Background(), 99)
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("expected sql.ErrNoRows, got %v", err)
		}
	})

	t.Run("Tag Associations", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &MetadataTagRepository{db: db}

		mock.ExpectExec("INSERT INTO entity_tag_associations").
			WithArgs("project", int64(10), int64(2)).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := repo.AddTagToEntity(context.Background(), "project", 10, 2); err != nil {
			t.Fatalf("unexpected addTag error: %v", err)
		}

		mock.ExpectExec("DELETE FROM entity_tag_associations").
			WithArgs("project", int64(10), int64(2)).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := repo.RemoveTagFromEntity(context.Background(), "project", 10, 2); err != nil {
			t.Fatalf("unexpected removeTag error: %v", err)
		}

		rows := sqlmock.NewRows(cols).AddRow(2, "urgent", "Priority", "task,project", now, now)
		mock.ExpectQuery("SELECT mt.id, mt.name.*FROM metadata_tags mt").
			WithArgs("project", int64(10)).
			WillReturnRows(rows)

		tags, err := repo.FindEntityTags(context.Background(), "project", 10)
		if err != nil || len(tags) != 1 {
			t.Fatalf("unexpected findEntityTags: %#v, err: %v", tags, err)
		}

		idRows := sqlmock.NewRows([]string{"entity_id"}).AddRow(10).AddRow(20)
		mock.ExpectQuery("SELECT entity_id FROM entity_tag_associations").
			WithArgs("project", int64(2)).
			WillReturnRows(idRows)

		ids, err := repo.FindEntitiesWithTag(context.Background(), "project", 2)
		if err != nil || len(ids) != 2 {
			t.Fatalf("unexpected findEntitiesWithTag: %#v, err: %v", ids, err)
		}
	})
}
