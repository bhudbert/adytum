package postgres_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	contactspostgres "adytum/internal/shared/contacts/adapters/out/postgres"
	"adytum/internal/shared/contacts/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestPersonRepository(t *testing.T) {
	now := time.Now()
	birth := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)

	validPerson := domain.Person{
		OrganizationID:   "2",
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
	}

	personCols := []string{
		"id", "organization_id", "organization_name", "first_name", "last_name", "nickname", "birth_date", "email", "tel",
		"adress_first_line", "adress_second_line", "zip_code", "city", "country",
		"created_at", "updated_at",
	}

	t.Run("EnsurePersonSchema", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		mock.ExpectExec("CREATE TABLE IF NOT EXISTS organizations").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec("CREATE TABLE IF NOT EXISTS persons").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec("ALTER TABLE persons").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec("CREATE TABLE IF NOT EXISTS person_organizations").WillReturnResult(sqlmock.NewResult(0, 0))
		if err := contactspostgres.EnsurePersonSchema(context.Background(), db); err != nil {
			t.Fatalf("EnsurePersonSchema error: %v", err)
		}
	})

	t.Run("List", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := contactspostgres.NewPersonRepository(db)

		rows := sqlmock.NewRows(personCols).AddRow(
			1, "2", "Acme Corp", "John", "Doe", "johnd", birth, "john@example.com", "0102030405",
			"123 Street", "Apt 4", "75000", "Paris", "France", now, now,
		)

		mock.ExpectQuery("SELECT (.+) FROM persons p").WillReturnRows(rows)

		persons, err := repo.List(context.Background())
		if err != nil || len(persons) != 1 || persons[0].FirstName != "John" || persons[0].OrganizationName != "Acme Corp" {
			t.Fatalf("unexpected list result: %#v, err: %v", persons, err)
		}
	})

	t.Run("Create validation & success", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := contactspostgres.NewPersonRepository(db)

		invalid := validPerson
		invalid.FirstName = ""
		_, err := repo.Create(context.Background(), invalid)
		if err != domain.ErrInvalidPersonInput {
			t.Fatalf("expected ErrInvalidPersonInput, got: %v", err)
		}

		createCols := []string{
			"id", "organization_id", "first_name", "last_name", "nickname", "birth_date", "email", "tel",
			"adress_first_line", "adress_second_line", "zip_code", "city", "country",
			"created_at", "updated_at",
		}
		rows := sqlmock.NewRows(createCols).AddRow(
			1, "2", "John", "Doe", "johnd", birth, "john@example.com", "0102030405",
			"123 Street", "Apt 4", "75000", "Paris", "France", now, now,
		)

		mock.ExpectQuery("INSERT INTO persons").
			WithArgs("2", "John", "Doe", "johnd", birth, "john@example.com", "0102030405", "123 Street", "Apt 4", "75000", "Paris", "France").
			WillReturnRows(rows)

		created, err := repo.Create(context.Background(), validPerson)
		if err != nil || created.ID != 1 {
			t.Fatalf("unexpected create result: %#v, err: %v", created, err)
		}

		// Minimal person (only FirstName and LastName)
		minimalPerson := domain.Person{
			FirstName: "Bob",
			LastName:  "Dylan",
		}
		rowsMin := sqlmock.NewRows(createCols).AddRow(
			2, "", "Bob", "Dylan", "", nil, "", "",
			"", "", "", "", "", now, now,
		)
		mock.ExpectQuery("INSERT INTO persons").
			WithArgs("", "Bob", "Dylan", "", nil, nil, "", "", "", "", "", "").
			WillReturnRows(rowsMin)

		createdMin, err := repo.Create(context.Background(), minimalPerson)
		if err != nil || createdMin.ID != 2 || createdMin.FirstName != "Bob" {
			t.Fatalf("unexpected minimal create result: %#v, err: %v", createdMin, err)
		}
	})

	t.Run("FindByID", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := contactspostgres.NewPersonRepository(db)

		rows := sqlmock.NewRows(personCols).AddRow(
			1, "2", "Acme Corp", "John", "Doe", "johnd", birth, "john@example.com", "0102030405",
			"123 Street", "Apt 4", "75000", "Paris", "France", now, now,
		)

		mock.ExpectQuery("SELECT (.+) FROM persons p (.+) WHERE p.id = \\$1").
			WithArgs(int64(1)).
			WillReturnRows(rows)

		person, err := repo.FindByID(context.Background(), 1)
		if err != nil || person.ID != 1 {
			t.Fatalf("unexpected findByID result: %#v, err: %v", person, err)
		}
	})

	t.Run("Update", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := contactspostgres.NewPersonRepository(db)

		invalid := validPerson
		invalid.ID = 0
		_, err := repo.Update(context.Background(), invalid)
		if err != domain.ErrInvalidPersonInput {
			t.Fatalf("expected ErrInvalidPersonInput for ID=0, got %v", err)
		}

		personToUpdate := validPerson
		personToUpdate.ID = 1
		personToUpdate.FirstName = "Jane"

		updateCols := []string{
			"id", "organization_id", "first_name", "last_name", "nickname", "birth_date", "email", "tel",
			"adress_first_line", "adress_second_line", "zip_code", "city", "country",
			"created_at", "updated_at",
		}
		rows := sqlmock.NewRows(updateCols).AddRow(
			1, "2", "Jane", "Doe", "johnd", birth, "john@example.com", "0102030405",
			"123 Street", "Apt 4", "75000", "Paris", "France", now, now,
		)

		mock.ExpectQuery("UPDATE persons").
			WithArgs("2", "Jane", "Doe", "johnd", birth, "john@example.com", "0102030405", "123 Street", "Apt 4", "75000", "Paris", "France", int64(1)).
			WillReturnRows(rows)

		updated, err := repo.Update(context.Background(), personToUpdate)
		if err != nil || updated.FirstName != "Jane" {
			t.Fatalf("unexpected update result: %#v, err: %v", updated, err)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		repo := contactspostgres.NewPersonRepository(db)

		mock.ExpectExec("DELETE FROM persons").WithArgs(int64(1)).WillReturnResult(sqlmock.NewResult(0, 1))
		if err := repo.Delete(context.Background(), 1); err != nil {
			t.Fatalf("unexpected delete error: %v", err)
		}

		mock.ExpectExec("DELETE FROM persons").WithArgs(int64(99)).WillReturnResult(sqlmock.NewResult(0, 0))
		if err := repo.Delete(context.Background(), 99); err != sql.ErrNoRows {
			t.Fatalf("expected ErrNoRows, got: %v", err)
		}
	})
}
