package postgres

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	projectsdomain "adytum/internal/core/projects/domain"
	"github.com/DATA-DOG/go-sqlmock"
)

func TestProjectRepository(t *testing.T) {
	now := time.Now()
	cols := []string{"id", "name", "description", "type_id", "category_id", "created_at", "updated_at"}

	t.Run("EnsureProjectSchema", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		mock.ExpectExec("CREATE TABLE IF NOT EXISTS projects").WillReturnResult(sqlmock.NewResult(0, 0))
		if err := EnsureProjectSchema(context.Background(), db); err != nil {
			t.Fatalf("EnsureProjectSchema error: %v", err)
		}
	})

	t.Run("List", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &ProjectRepository{db: db}

		rows := sqlmock.NewRows(cols).AddRow(1, "Project 1", "Desc 1", 0, 0, now, now)
		mock.ExpectQuery("SELECT id, name, description, COALESCE\\(type_id, 0\\)").WillReturnRows(rows)
		res, err := repo.List(context.Background())
		if err != nil || len(res) != 1 {
			t.Fatalf("unexpected list: %#v, err: %v", res, err)
		}
	})

	t.Run("Create validation & success", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &ProjectRepository{db: db}

		_, err := repo.Create(context.Background(), projectsdomain.Project{Name: ""})
		if err == nil {
			t.Fatal("expected validation error")
		}

		rows := sqlmock.NewRows(cols).AddRow(10, "Adytum", "Go App", 1, 2, now, now)
		mock.ExpectQuery("INSERT INTO projects").
			WithArgs("Adytum", "Go App", int64(1), int64(2)).
			WillReturnRows(rows)

		created, err := repo.Create(context.Background(), projectsdomain.Project{Name: "Adytum", Description: "Go App", TypeID: 1, CategoryID: 2})
		if err != nil || created.ID != 10 {
			t.Fatalf("unexpected create: %#v, err: %v", created, err)
		}
	})

	t.Run("FindByID", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &ProjectRepository{db: db}

		rows := sqlmock.NewRows(cols).AddRow(10, "Adytum", "Go App", 1, 2, now, now)
		mock.ExpectQuery("SELECT id, name, description.*WHERE id = \\$1").
			WithArgs(int64(10)).
			WillReturnRows(rows)

		got, err := repo.FindByID(context.Background(), 10)
		if err != nil || got.ID != 10 {
			t.Fatalf("unexpected findByID: %#v, err: %v", got, err)
		}
	})

	t.Run("Update & Delete", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &ProjectRepository{db: db}

		mock.ExpectQuery("UPDATE projects").
			WithArgs("New Name", "New Desc", int64(0), int64(0), int64(2)).
			WillReturnRows(sqlmock.NewRows(cols).AddRow(2, "New Name", "New Desc", 0, 0, now, now))

		got, err := repo.Update(context.Background(), projectsdomain.Project{ID: 2, Name: "New Name", Description: "New Desc"})
		if err != nil || got.Name != "New Name" {
			t.Fatalf("unexpected update: %#v, err: %v", got, err)
		}

		mock.ExpectQuery("UPDATE projects").
			WithArgs("Bad", "", int64(0), int64(0), int64(99)).
			WillReturnError(sql.ErrNoRows)

		_, err = repo.Update(context.Background(), projectsdomain.Project{ID: 99, Name: "Bad"})
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("expected sql.ErrNoRows, got %v", err)
		}

		mock.ExpectExec("DELETE FROM projects").WithArgs(int64(2)).WillReturnResult(sqlmock.NewResult(0, 1))
		if err := repo.Delete(context.Background(), 2); err != nil {
			t.Fatalf("unexpected delete error: %v", err)
		}

		mock.ExpectExec("DELETE FROM projects").WithArgs(int64(99)).WillReturnResult(sqlmock.NewResult(0, 0))
		err = repo.Delete(context.Background(), 99)
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("expected sql.ErrNoRows, got %v", err)
		}
	})
}
