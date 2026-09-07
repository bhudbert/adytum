package postgres_test

import (
	"context"
	"testing"
	"time"

	contactspostgres "adytum/internal/shared/contacts/adapters/out/postgres"
	"adytum/internal/shared/contacts/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestOrganizationRepository(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock new: %v", err)
	}
	defer db.Close()

	repo := contactspostgres.NewOrganizationRepository(db)
	ctx := context.Background()

	t.Run("Create Organization", func(t *testing.T) {
		org := domain.Organization{
			Name: "Stark Industries",
			Kind: domain.OrganizationKindCompany,
		}
		now := time.Now()
		mock.ExpectQuery("INSERT INTO organizations").
			WithArgs(
				org.Name, org.Kind, "", "", "",
				"", "", "", "", "", "",
			).
			WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(1, now, now))

		created, err := repo.Create(ctx, org)
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}
		if created.ID != 1 {
			t.Fatalf("expected ID 1, got %d", created.ID)
		}
	})

	t.Run("List Organizations", func(t *testing.T) {
		now := time.Now()
		mock.ExpectQuery("SELECT (.+) FROM organizations").
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "name", "kind", "email", "phone", "website",
				"address_first_line", "address_second_line", "zip_code", "city", "country",
				"description", "created_at", "updated_at",
			}).AddRow(1, "Stark Industries", "COMPANY", "", "", "", "", "", "", "", "", "", now, now))

		list, err := repo.List(ctx)
		if err != nil {
			t.Fatalf("list failed: %v", err)
		}
		if len(list) != 1 {
			t.Fatalf("expected 1 item, got %d", len(list))
		}
	})

	t.Run("Delete Organization", func(t *testing.T) {
		mock.ExpectExec("DELETE FROM organizations WHERE id = \\$1").
			WithArgs(int64(1)).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := repo.Delete(ctx, 1); err != nil {
			t.Fatalf("delete failed: %v", err)
		}
	})
}
