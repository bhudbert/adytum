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

func TestMetadataCategoryRepository(t *testing.T) {
	now := time.Now()
	cols := []string{"id", "name", "description", "applicable_entity_types", "created_at", "updated_at"}

	t.Run("EnsureMetadataCategorySchema", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		mock.ExpectExec("CREATE TABLE IF NOT EXISTS metadata_categories").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec("ALTER TABLE metadata_categories").WillReturnResult(sqlmock.NewResult(0, 0))
		if err := EnsureMetadataCategorySchema(context.Background(), db); err != nil {
			t.Fatalf("EnsureMetadataCategorySchema error: %v", err)
		}
	})

	t.Run("List & ListForEntity", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &MetadataCategoryRepository{db: db}

		rows1 := sqlmock.NewRows(cols).AddRow(1, "Cat1", "Desc1", "task", now, now)
		mock.ExpectQuery("SELECT id, name, description, applicable_entity_types, created_at, updated_at FROM metadata_categories ORDER BY").WillReturnRows(rows1)
		res1, err := repo.List(context.Background())
		if err != nil || len(res1) != 1 {
			t.Fatalf("unexpected list: %#v, err: %v", res1, err)
		}

		rows2 := sqlmock.NewRows(cols).AddRow(1, "Cat1", "Desc1", "task", now, now)
		mock.ExpectQuery("SELECT id, name, description, applicable_entity_types, created_at, updated_at FROM metadata_categories WHERE applicable_entity_types LIKE").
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
		repo := &MetadataCategoryRepository{db: db}

		_, err := repo.Create(context.Background(), classificationdomain.MetadataCategory{Name: "", ApplicableEntityTypes: "task"})
		if err == nil {
			t.Fatal("expected validation error")
		}

		rows := sqlmock.NewRows(cols).AddRow(10, "Cat10", "Desc10", "task", now, now)
		mock.ExpectQuery("INSERT INTO metadata_categories").
			WithArgs("Cat10", "Desc10", "task").
			WillReturnRows(rows)

		created, err := repo.Create(context.Background(), classificationdomain.MetadataCategory{Name: "Cat10", Description: "Desc10", ApplicableEntityTypes: "task"})
		if err != nil || created.ID != 10 {
			t.Fatalf("unexpected create: %#v, err: %v", created, err)
		}
	})

	t.Run("FindByID", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &MetadataCategoryRepository{db: db}

		rows := sqlmock.NewRows(cols).AddRow(4, "Cat4", "Desc4", "task", now, now)
		mock.ExpectQuery("SELECT id, name, description.*WHERE id = \\$1").
			WithArgs(int64(4)).
			WillReturnRows(rows)

		got, err := repo.FindByID(context.Background(), 4)
		if err != nil || got.ID != 4 {
			t.Fatalf("unexpected findByID: %#v, err: %v", got, err)
		}

		mock.ExpectQuery("SELECT id, name, description.*WHERE id = \\$1").
			WithArgs(int64(99)).
			WillReturnError(sql.ErrNoRows)

		_, err = repo.FindByID(context.Background(), 99)
		if err != sql.ErrNoRows {
			t.Fatalf("expected ErrNoRows, got %v", err)
		}
	})

	t.Run("Update & Delete", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &MetadataCategoryRepository{db: db}

		mock.ExpectQuery("UPDATE metadata_categories").
			WithArgs("Ops", "Operations", "task,project", int64(4)).
			WillReturnRows(sqlmock.NewRows(cols).AddRow(4, "Ops", "Operations", "task,project", now, now))

		got, err := repo.Update(context.Background(), classificationdomain.MetadataCategory{ID: 4, Name: "Ops", Description: "Operations", ApplicableEntityTypes: "task,project"})
		if err != nil || got.ID != 4 || got.Name != "Ops" {
			t.Fatalf("unexpected metadata category update: %#v, err: %v", got, err)
		}

		mock.ExpectExec("DELETE FROM metadata_categories").WithArgs(int64(4)).WillReturnResult(sqlmock.NewResult(0, 1))
		if err := repo.Delete(context.Background(), 4); err != nil {
			t.Fatalf("unexpected delete error: %v", err)
		}

		mock.ExpectExec("DELETE FROM metadata_categories").WithArgs(int64(22)).WillReturnResult(sqlmock.NewResult(0, 0))
		err = repo.Delete(context.Background(), 22)
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("expected sql.ErrNoRows, got %v", err)
		}
	})
}
