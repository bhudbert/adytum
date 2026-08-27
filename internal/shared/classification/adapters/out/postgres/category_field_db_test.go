package postgres

import (
	"context"
	"testing"
	"time"

	classificationdomain "adytum/internal/shared/classification/domain"
	"github.com/DATA-DOG/go-sqlmock"
)

func TestEnsureCategoryFieldDefinitionSchema(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS category_field_definitions").WillReturnResult(sqlmock.NewResult(0, 0))

	if err := EnsureCategoryFieldDefinitionSchema(context.Background(), db); err != nil {
		t.Fatalf("EnsureCategoryFieldDefinitionSchema error: %v", err)
	}
}

func TestCategoryFieldRepository_CRUD(t *testing.T) {
	now := time.Now()

	t.Run("Create", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to open sqlmock: %v", err)
		}
		defer db.Close()

		repo := NewCategoryFieldRepository(db)

		fd := &classificationdomain.FieldDefinition{
			CategoryID:   1,
			FieldKey:     "circuit_type",
			Label:        "Type de circuit",
			FieldType:    classificationdomain.FieldTypeSelect,
			Options:      []string{"Lampes", "Transistor"},
			IsRequired:   true,
			DisplayOrder: 1,
		}

		mock.ExpectQuery("INSERT INTO category_field_definitions").
			WithArgs(fd.CategoryID, fd.FieldKey, fd.Label, string(fd.FieldType), []byte(`["Lampes","Transistor"]`), fd.IsRequired, fd.DisplayOrder).
			WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(10, now, now))

		if err := repo.Create(context.Background(), fd); err != nil {
			t.Fatalf("Create failed: %v", err)
		}
		if fd.ID != 10 {
			t.Errorf("expected ID 10, got %d", fd.ID)
		}
	})

	t.Run("FindByID", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to open sqlmock: %v", err)
		}
		defer db.Close()

		repo := NewCategoryFieldRepository(db)

		mock.ExpectQuery("SELECT id, category_id, field_key, label, field_type, COALESCE.*FROM category_field_definitions WHERE id = \\$1").
			WithArgs(int64(10)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "category_id", "field_key", "label", "field_type", "options", "is_required", "display_order", "created_at", "updated_at"}).
				AddRow(10, 1, "circuit_type", "Type de circuit", "SELECT", []byte(`["Lampes", "Transistor"]`), true, 1, now, now))

		fd, err := repo.FindByID(context.Background(), 10)
		if err != nil {
			t.Fatalf("FindByID failed: %v", err)
		}
		if fd.FieldKey != "circuit_type" || len(fd.Options) != 2 {
			t.Errorf("unexpected fd: %+v", fd)
		}
	})

	t.Run("ListByCategoryID", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to open sqlmock: %v", err)
		}
		defer db.Close()

		repo := NewCategoryFieldRepository(db)

		mock.ExpectQuery("SELECT id, category_id, field_key, label, field_type, COALESCE.*FROM category_field_definitions WHERE category_id = \\$1").
			WithArgs(int64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "category_id", "field_key", "label", "field_type", "options", "is_required", "display_order", "created_at", "updated_at"}).
				AddRow(10, 1, "circuit_type", "Type de circuit", "SELECT", []byte(`["Lampes"]`), true, 1, now, now).
				AddRow(11, 1, "power_watts", "Puissance (W)", "INT", []byte(`[]`), false, 2, now, now))

		list, err := repo.ListByCategoryID(context.Background(), 1)
		if err != nil || len(list) != 2 {
			t.Fatalf("ListByCategoryID failed: %v, count: %d", err, len(list))
		}
	})

	t.Run("Reorder", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to open sqlmock: %v", err)
		}
		defer db.Close()

		repo := NewCategoryFieldRepository(db)

		mock.ExpectBegin()
		mock.ExpectPrepare("UPDATE category_field_definitions SET display_order = \\$1, updated_at = NOW\\(\\) WHERE id = \\$2 AND category_id = \\$3")
		mock.ExpectExec("UPDATE category_field_definitions").WithArgs(1, int64(11), int64(1)).WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec("UPDATE category_field_definitions").WithArgs(2, int64(10), int64(1)).WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		if err := repo.Reorder(context.Background(), 1, []int64{11, 10}); err != nil {
			t.Fatalf("Reorder failed: %v", err)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to open sqlmock: %v", err)
		}
		defer db.Close()

		repo := NewCategoryFieldRepository(db)

		mock.ExpectExec("DELETE FROM category_field_definitions WHERE id = \\$1").
			WithArgs(int64(10)).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := repo.Delete(context.Background(), 10); err != nil {
			t.Fatalf("Delete failed: %v", err)
		}
	})
}
