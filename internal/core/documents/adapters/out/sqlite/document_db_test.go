package sqlite_test

import (
	"context"
	"testing"
	"time"

	documentsqlite "adytum/internal/core/documents/adapters/out/sqlite"
	"adytum/internal/core/documents/domain"
	"adytum/internal/shared/sqlite"
)

func TestSQLiteDocumentRepository(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure schemas: %v", err)
	}

	repo := documentsqlite.NewDocumentRepository(db)

	doc := &domain.Document{
		ID:               "doc-test-1",
		Title:            "Manuel utilisateur",
		OriginalFilename: "manuel.pdf",
		FileType:         domain.FileTypePDF,
		MimeType:         "application/pdf",
		FilePath:         "/uploads/manuel.pdf",
		FileSize:         1024,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := repo.Create(ctx, doc); err != nil {
		t.Fatalf("create document: %v", err)
	}

	fetched, err := repo.GetByID(ctx, "doc-test-1")
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if fetched.Title != "Manuel utilisateur" || fetched.FileType != domain.FileTypePDF {
		t.Errorf("unexpected document data: %+v", fetched)
	}

	// Update
	fetched.Title = "Manuel V2"
	if err := repo.Update(ctx, fetched); err != nil {
		t.Fatalf("update document: %v", err)
	}
	updated, err := repo.GetByID(ctx, "doc-test-1")
	if err != nil {
		t.Fatalf("get updated: %v", err)
	}
	if updated.Title != "Manuel V2" {
		t.Errorf("expected updated title 'Manuel V2', got '%s'", updated.Title)
	}

	// Variants
	variant := &domain.DocumentVariant{
		ID:          "var-1",
		DocumentID:  "doc-test-1",
		VariantType: domain.VariantThumb,
		FilePath:    "/uploads/manuel_thumb.jpg",
		FileSize:    256,
		Width:       300,
		Height:      200,
		CreatedAt:   time.Now(),
	}
	if err := repo.CreateVariant(ctx, variant); err != nil {
		t.Fatalf("create variant: %v", err)
	}

	vFetched, err := repo.GetVariant(ctx, "doc-test-1", domain.VariantThumb)
	if err != nil {
		t.Fatalf("get variant: %v", err)
	}
	if vFetched.Width != 300 {
		t.Errorf("expected variant width 300, got %d", vFetched.Width)
	}

	// List
	list, err := repo.ListByType(ctx, domain.FileTypePDF)
	if err != nil {
		t.Fatalf("list by type: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("expected 1 doc, got %d", len(list))
	}

	// Delete
	if err := repo.Delete(ctx, "doc-test-1"); err != nil {
		t.Fatalf("delete document: %v", err)
	}
	_, err = repo.GetByID(ctx, "doc-test-1")
	if err != domain.ErrDocumentNotFound {
		t.Fatalf("expected ErrDocumentNotFound after delete, got %v", err)
	}
}

func TestSQLiteGalleryRepository(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	if err := sqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure schemas: %v", err)
	}

	repo := documentsqlite.NewDocumentRepository(db)

	gal := &domain.Gallery{
		ID:          "gal-1",
		Title:       "Schémas Techniques",
		Description: "Galerie de schémas",
	}

	if err := repo.CreateGallery(ctx, gal); err != nil {
		t.Fatalf("create gallery: %v", err)
	}

	// Fetch
	g, err := repo.GetGalleryByID(ctx, "gal-1")
	if err != nil {
		t.Fatalf("get gallery by id: %v", err)
	}
	if g.Title != "Schémas Techniques" {
		t.Errorf("unexpected title: %s", g.Title)
	}

	// Add image to gallery
	doc := &domain.Document{
		ID:               "doc-img-1",
		Title:            "Schéma 1",
		OriginalFilename: "schema1.png",
		FileType:         domain.FileTypeImage,
		MimeType:         "image/png",
		FilePath:         "/uploads/schema1.png",
		FileSize:         2048,
		GalleryID:        gal.ID,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	if err := repo.Create(ctx, doc); err != nil {
		t.Fatalf("create image in gallery: %v", err)
	}

	// List images by gallery
	imgs, err := repo.ListImagesByGalleryID(ctx, gal.ID)
	if err != nil {
		t.Fatalf("list images by gallery: %v", err)
	}
	if len(imgs) != 1 {
		t.Errorf("expected 1 image, got %d", len(imgs))
	}

	// List galleries (with auto cover and image count)
	gals, err := repo.ListGalleries(ctx)
	if err != nil {
		t.Fatalf("list galleries: %v", err)
	}
	if len(gals) != 1 || gals[0].ImagesCount != 1 || gals[0].CoverImageID != doc.ID {
		t.Errorf("unexpected gallery list: %+v", gals)
	}

	// Update gallery
	gal.Title = "Schémas V2"
	if err := repo.UpdateGallery(ctx, gal); err != nil {
		t.Fatalf("update gallery: %v", err)
	}

	// Set cover
	if err := repo.SetGalleryCover(ctx, gal.ID, doc.ID); err != nil {
		t.Fatalf("set cover: %v", err)
	}

	// Delete
	if err := repo.DeleteGallery(ctx, "gal-1"); err != nil {
		t.Fatalf("delete gallery: %v", err)
	}
	_, err = repo.GetGalleryByID(ctx, "gal-1")
	if err != domain.ErrGalleryNotFound {
		t.Fatalf("expected ErrGalleryNotFound, got %v", err)
	}
}
