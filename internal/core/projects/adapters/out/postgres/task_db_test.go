package postgres

import (
	"context"
	"database/sql"
	"testing"
	"time"

	projectsdomain "adytum/internal/core/projects/domain"
	"github.com/DATA-DOG/go-sqlmock"
)

func TestTaskRepository(t *testing.T) {
	now := time.Now()

	t.Run("EnsureTaskSchema", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		mock.ExpectExec("CREATE TABLE IF NOT EXISTS tasks").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec("ALTER TABLE tasks").WillReturnResult(sqlmock.NewResult(0, 0))
		if err := EnsureTaskSchema(context.Background(), db); err != nil {
			t.Fatalf("EnsureTaskSchema error: %v", err)
		}
	})

	t.Run("List", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &TaskRepository{db: db}

		rows := sqlmock.NewRows([]string{"id", "title", "project_id", "type_id", "category_id", "created_at", "updated_at"}).
			AddRow(1, "Task 1", 10, 2, 3, now, now)

		mock.ExpectQuery("SELECT id, title, COALESCE\\(project_id, 0\\)").WillReturnRows(rows)

		tasks, err := repo.List(context.Background())
		if err != nil || len(tasks) != 1 {
			t.Fatalf("unexpected list result: %#v, err: %v", tasks, err)
		}
	})

	t.Run("ListByProject", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &TaskRepository{db: db}

		rows := sqlmock.NewRows([]string{"id", "title", "project_id", "type_id", "category_id", "created_at", "updated_at"}).
			AddRow(1, "Task 1", 10, 2, 3, now, now)

		mock.ExpectQuery("SELECT id, title, COALESCE\\(project_id, 0\\).*WHERE project_id = \\$1").
			WithArgs(int64(10)).
			WillReturnRows(rows)

		tasks, err := repo.ListByProject(context.Background(), 10)
		if err != nil || len(tasks) != 1 {
			t.Fatalf("unexpected listByProject result: %#v, err: %v", tasks, err)
		}
	})

	t.Run("Create validation & success", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &TaskRepository{db: db}

		_, err := repo.Create(context.Background(), "  ", 0)
		if err != projectsdomain.ErrInvalidTitle {
			t.Fatalf("expected ErrInvalidTitle, got: %v", err)
		}

		rows := sqlmock.NewRows([]string{"id", "title", "project_id", "type_id", "category_id", "created_at", "updated_at"}).
			AddRow(1, "New Task", 0, 0, 0, now, now)

		mock.ExpectQuery("INSERT INTO tasks").
			WithArgs("New Task", int64(0)).
			WillReturnRows(rows)

		created, err := repo.Create(context.Background(), "New Task", 0)
		if err != nil || created.ID != 1 {
			t.Fatalf("unexpected create result: %#v, err: %v", created, err)
		}
	})

	t.Run("FindByID", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &TaskRepository{db: db}

		rows := sqlmock.NewRows([]string{"id", "title", "project_id", "type_id", "category_id", "created_at", "updated_at"}).
			AddRow(1, "Task 1", 10, 2, 3, now, now)

		mock.ExpectQuery("SELECT id, title.*WHERE id = \\$1").
			WithArgs(int64(1)).
			WillReturnRows(rows)

		task, err := repo.FindByID(context.Background(), 1)
		if err != nil || task.ID != 1 {
			t.Fatalf("unexpected findByID result: %#v, err: %v", task, err)
		}

		mock.ExpectQuery("SELECT id, title.*WHERE id = \\$1").
			WithArgs(int64(99)).
			WillReturnError(sql.ErrNoRows)

		_, err = repo.FindByID(context.Background(), 99)
		if err != sql.ErrNoRows {
			t.Fatalf("expected ErrNoRows, got %v", err)
		}
	})

	t.Run("Update", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &TaskRepository{db: db}

		_, err := repo.Update(context.Background(), projectsdomain.Task{ID: 1, Title: ""})
		if err != projectsdomain.ErrInvalidTitle {
			t.Fatalf("expected ErrInvalidTitle, got: %v", err)
		}

		rows := sqlmock.NewRows([]string{"id", "title", "project_id", "type_id", "category_id", "created_at", "updated_at"}).
			AddRow(1, "Updated Title", 10, 2, 3, now, now)

		mock.ExpectQuery("UPDATE tasks").
			WithArgs("Updated Title", int64(10), int64(2), int64(3), int64(1)).
			WillReturnRows(rows)

		updated, err := repo.Update(context.Background(), projectsdomain.Task{ID: 1, Title: "Updated Title", ProjectID: 10, TypeID: 2, CategoryID: 3})
		if err != nil || updated.Title != "Updated Title" {
			t.Fatalf("unexpected update result: %#v, err: %v", updated, err)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &TaskRepository{db: db}

		mock.ExpectExec("DELETE FROM tasks").WithArgs(int64(1)).WillReturnResult(sqlmock.NewResult(0, 1))
		if err := repo.Delete(context.Background(), 1); err != nil {
			t.Fatalf("unexpected delete error: %v", err)
		}

		mock.ExpectExec("DELETE FROM tasks").WithArgs(int64(99)).WillReturnResult(sqlmock.NewResult(0, 0))
		if err := repo.Delete(context.Background(), 99); err != sql.ErrNoRows {
			t.Fatalf("expected ErrNoRows, got: %v", err)
		}
	})
}
