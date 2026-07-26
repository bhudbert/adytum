package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"adytum/internal/domain"
)

func TestUserRepository(t *testing.T) {
	now := time.Now()
	birth := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)

	validUser := domain.User{
		FirstName:        "John",
		LastName:         "Doe",
		NickName:         "johnd",
		BirthDate:        birth,
		Email:            "john@example.com",
		Tel:              "0102030405",
		AdressFirstLine:  "123 Street",
		AdressSecondLine: "Apt 4",
		ZipCode:          "75000",
		City:             "Paris",
		Country:          "France",
		Password:         "secret123",
	}

	userCols := []string{
		"id", "first_name", "last_name", "nickname", "birth_date", "email", "tel",
		"adress_first_line", "adress_second_line", "zip_code", "city", "country", "password",
		"created_at", "updated_at",
	}

	t.Run("ensureUserSchema", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		mock.ExpectExec("CREATE TABLE IF NOT EXISTS users").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec("ALTER TABLE users").WillReturnResult(sqlmock.NewResult(0, 0))
		if err := ensureUserSchema(context.Background(), db); err != nil {
			t.Fatalf("ensureUserSchema error: %v", err)
		}
	})

	t.Run("List", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &userRepository{db: db}

		rows := sqlmock.NewRows(userCols).AddRow(
			1, "John", "Doe", "johnd", birth, "john@example.com", "0102030405",
			"123 Street", "Apt 4", "75000", "Paris", "France", "secret123", now, now,
		)

		mock.ExpectQuery("SELECT id, first_name, last_name").WillReturnRows(rows)

		users, err := repo.List(context.Background())
		if err != nil || len(users) != 1 || users[0].FirstName != "John" {
			t.Fatalf("unexpected list result: %#v, err: %v", users, err)
		}
	})

	t.Run("Create validation & success", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &userRepository{db: db}

		invalid := validUser
		invalid.FirstName = ""
		_, err := repo.Create(context.Background(), invalid)
		if err != domain.ErrInvalidUserInput {
			t.Fatalf("expected ErrInvalidUserInput, got: %v", err)
		}

		rows := sqlmock.NewRows(userCols).AddRow(
			1, "John", "Doe", "johnd", birth, "john@example.com", "0102030405",
			"123 Street", "Apt 4", "75000", "Paris", "France", "secret123", now, now,
		)

		mock.ExpectQuery("INSERT INTO users").
			WithArgs("John", "Doe", "johnd", birth, "john@example.com", "0102030405", "123 Street", "Apt 4", "75000", "Paris", "France", "secret123").
			WillReturnRows(rows)

		created, err := repo.Create(context.Background(), validUser)
		if err != nil || created.ID != 1 {
			t.Fatalf("unexpected create result: %#v, err: %v", created, err)
		}
	})

	t.Run("FindByID", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &userRepository{db: db}

		rows := sqlmock.NewRows(userCols).AddRow(
			1, "John", "Doe", "johnd", birth, "john@example.com", "0102030405",
			"123 Street", "Apt 4", "75000", "Paris", "France", "secret123", now, now,
		)

		mock.ExpectQuery("SELECT id, first_name.*WHERE id = \\$1").
			WithArgs(int64(1)).
			WillReturnRows(rows)

		user, err := repo.FindByID(context.Background(), 1)
		if err != nil || user.ID != 1 {
			t.Fatalf("unexpected findByID result: %#v, err: %v", user, err)
		}
	})

	t.Run("Update", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &userRepository{db: db}

		invalid := validUser
		invalid.ID = 0
		_, err := repo.Update(context.Background(), invalid)
		if err != domain.ErrInvalidUserInput {
			t.Fatalf("expected ErrInvalidUserInput for ID=0, got %v", err)
		}

		userToUpdate := validUser
		userToUpdate.ID = 1
		userToUpdate.FirstName = "Jane"

		rows := sqlmock.NewRows(userCols).AddRow(
			1, "Jane", "Doe", "johnd", birth, "john@example.com", "0102030405",
			"123 Street", "Apt 4", "75000", "Paris", "France", "secret123", now, now,
		)

		mock.ExpectQuery("UPDATE users").
			WithArgs("Jane", "Doe", "johnd", birth, "john@example.com", "0102030405", "123 Street", "Apt 4", "75000", "Paris", "France", "secret123", int64(1)).
			WillReturnRows(rows)

		updated, err := repo.Update(context.Background(), userToUpdate)
		if err != nil || updated.FirstName != "Jane" {
			t.Fatalf("unexpected update result: %#v, err: %v", updated, err)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := &userRepository{db: db}

		mock.ExpectExec("DELETE FROM users").WithArgs(int64(1)).WillReturnResult(sqlmock.NewResult(0, 1))
		if err := repo.Delete(context.Background(), 1); err != nil {
			t.Fatalf("unexpected delete error: %v", err)
		}

		mock.ExpectExec("DELETE FROM users").WithArgs(int64(99)).WillReturnResult(sqlmock.NewResult(0, 0))
		if err := repo.Delete(context.Background(), 99); err != sql.ErrNoRows {
			t.Fatalf("expected ErrNoRows, got: %v", err)
		}
	})
}
