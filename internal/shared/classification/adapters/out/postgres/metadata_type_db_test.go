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

func TestMetadataTypeRepository(t *testing.T) {
	now := time.Now()
	cols := []string{"id", "name", "description", "applicable_entity_types", "created_at", "updated_at"}

	t.Run("EnsureMetadataTypeSchema", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		mock.ExpectExec("CREATE TABLE IF NOT EXISTS metadata_types").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec("ALTER TABLE metadata_types").WillReturnResult(sqlmock.NewResult(0, 0))
		if err := EnsureMetadataTypeSchema(context.Background(), db); err != nil {
			t.Fatalf("EnsureMetadataTypeSchema error: %v", err)
		}
	})

	t.Run("List & ListForEntity", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &MetadataTypeRepository{db: db}

		rows1 := sqlmock.NewRows(cols).AddRow(1, "Type1", "Desc1", "task", now, now)
		mock.ExpectQuery("SELECT id, name, description, applicable_entity_types, created_at, updated_at FROM metadata_types ORDER BY").WillReturnRows(rows1)
		res1, err := repo.List(context.Background())
		if err != nil || len(res1) != 1 {
			t.Fatalf("unexpected list: %#v, err: %v", res1, err)
		}

		rows2 := sqlmock.NewRows(cols).AddRow(1, "Type1", "Desc1", "task", now, now)
		mock.ExpectQuery("SELECT id, name, description, applicable_entity_types, created_at, updated_at FROM metadata_types WHERE applicable_entity_types LIKE").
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
		repo := &MetadataTypeRepository{db: db}

		_, err := repo.Create(context.Background(), classificationdomain.MetadataType{Name: "", ApplicableEntityTypes: "task"})
		if err == nil {
			t.Fatal("expected validation error")
		}

		rows := sqlmock.NewRows(cols).AddRow(10, "Type10", "Desc10", "task", now, now)
		mock.ExpectQuery("INSERT INTO metadata_types").
			WithArgs("Type10", "Desc10", "task").
			WillReturnRows(rows)

		created, err := repo.Create(context.Background(), classificationdomain.MetadataType{Name: "Type10", Description: "Desc10", ApplicableEntityTypes: "task"})
		if err != nil || created.ID != 10 {
			t.Fatalf("unexpected create: %#v, err: %v", created, err)
		}
	})

	t.Run("FindByID", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &MetadataTypeRepository{db: db}

		rows := sqlmock.NewRows(cols).AddRow(5, "Type5", "Desc5", "task", now, now)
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
		repo := &MetadataTypeRepository{db: db}

		mock.ExpectQuery("UPDATE metadata_types").
			WithArgs("Web", "Frontend", "task,project", int64(5)).
			WillReturnRows(sqlmock.NewRows(cols).AddRow(5, "Web", "Frontend", "task,project", now, now))

		got, err := repo.Update(context.Background(), classificationdomain.MetadataType{ID: 5, Name: "Web", Description: "Frontend", ApplicableEntityTypes: "task,project"})
		if err != nil || got.ID != 5 || got.Name != "Web" {
			t.Fatalf("unexpected metadata type update: %#v, err: %v", got, err)
		}

		mock.ExpectExec("DELETE FROM metadata_types").WithArgs(int64(5)).WillReturnResult(sqlmock.NewResult(0, 1))
		if err := repo.Delete(context.Background(), 5); err != nil {
			t.Fatalf("unexpected delete error: %v", err)
		}

		mock.ExpectExec("DELETE FROM metadata_types").WithArgs(int64(99)).WillReturnResult(sqlmock.NewResult(0, 0))
		err = repo.Delete(context.Background(), 99)
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("expected sql.ErrNoRows, got %v", err)
		}
	})
}
