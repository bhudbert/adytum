package postgres_test

import (
	"context"
	"testing"
	"time"

	documentpostgres "adytum/internal/core/documents/adapters/out/postgres"
	"adytum/internal/core/documents/domain"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestPostgresDocumentRepository(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock new: %v", err)
	}
	defer db.Close()

	repo := documentpostgres.NewDocumentRepository(db)
	ctx := context.Background()

	t.Run("Create document", func(t *testing.T) {
		doc := &domain.Document{
			ID:               "doc-pg-1",
			Title:            "Graphique SVG",
			OriginalFilename: "chart.png",
			FileType:         domain.FileTypeImage,
			MimeType:         "image/png",
			FilePath:         "/uploads/chart.png",
			FileSize:         2048,
			Width:            800,
			Height:           600,
			Description:      "Un graphique",
			CategoryID:       1,
			GalleryID:        "gal-1",
		}

		mock.ExpectExec("INSERT INTO documents").
			WithArgs(
				doc.ID, doc.Title, doc.OriginalFilename, string(doc.FileType),
				doc.MimeType, doc.FilePath, doc.FileSize, doc.Width, doc.Height,
				doc.Description, doc.CategoryID, doc.GalleryID,
			).
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := repo.Create(ctx, doc); err != nil {
			t.Fatalf("create document: %v", err)
		}
	})

	t.Run("GetByID document", func(t *testing.T) {
		now := time.Now()
		rows := sqlmock.NewRows([]string{
			"id", "title", "original_filename", "file_type", "mime_type", "file_path",
			"file_size", "width", "height", "description", "category_id", "gallery_id", "created_at", "updated_at", "deleted_at",
		}).AddRow(
			"doc-pg-1", "Graphique SVG", "chart.png", "IMAGE", "image/png", "/uploads/chart.png",
			int64(2048), 800, 600, "Un graphique", int64(1), "gal-1", now, now, nil,
		)

		mock.ExpectQuery("SELECT id, title, original_filename, file_type.*FROM documents").
			WithArgs("doc-pg-1").
			WillReturnRows(rows)

		mock.ExpectQuery("SELECT id, document_id, variant_type.*FROM document_variants").
			WithArgs("doc-pg-1").
			WillReturnRows(sqlmock.NewRows([]string{"id", "document_id", "variant_type", "file_path", "file_size", "width", "height", "created_at"}))

		doc, err := repo.GetByID(ctx, "doc-pg-1")
		if err != nil {
			t.Fatalf("get document: %v", err)
		}
		if doc.Title != "Graphique SVG" || doc.FileType != domain.FileTypeImage || doc.GalleryID != "gal-1" {
			t.Errorf("unexpected doc: %+v", doc)
		}
	})

	t.Run("Delete document", func(t *testing.T) {
		mock.ExpectExec("DELETE FROM documents WHERE id = \\$1").
			WithArgs("doc-pg-1").
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := repo.Delete(ctx, "doc-pg-1"); err != nil {
			t.Fatalf("delete document: %v", err)
		}
	})

	t.Run("Gallery CRUD", func(t *testing.T) {
		gal := &domain.Gallery{
			ID:          "gal-1",
			Title:       "Galerie 1",
			Description: "Desc 1",
			CategoryID:  2,
		}

		mock.ExpectExec("INSERT INTO image_galleries").
			WithArgs(gal.ID, gal.Title, gal.Description, gal.CategoryID, gal.CoverImageID).
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := repo.CreateGallery(ctx, gal); err != nil {
			t.Fatalf("create gallery: %v", err)
		}

		now := time.Now()
		mock.ExpectQuery("SELECT g.id, g.title.*FROM image_galleries g").
			WithArgs("gal-1").
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "title", "description", "category_id", "category_name", "cover_image_id", "images_count", "created_at", "updated_at", "deleted_at",
			}).AddRow("gal-1", "Galerie 1", "Desc 1", int64(2), "Photos", "doc-1", 5, now, now, nil))

		fetched, err := repo.GetGalleryByID(ctx, "gal-1")
		if err != nil {
			t.Fatalf("get gallery: %v", err)
		}
		if fetched.Title != "Galerie 1" || fetched.ImagesCount != 5 {
			t.Errorf("unexpected gallery: %+v", fetched)
		}

		mock.ExpectExec("DELETE FROM image_galleries WHERE id = \\$1").
			WithArgs("gal-1").
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := repo.DeleteGallery(ctx, "gal-1"); err != nil {
			t.Fatalf("delete gallery: %v", err)
		}
	})
}
