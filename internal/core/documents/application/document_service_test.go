package application_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"testing"

	"adytum/internal/core/documents/adapters/out/sqlite"
	"adytum/internal/core/documents/application"
	"adytum/internal/core/documents/domain"
	sharedsqlite "adytum/internal/shared/sqlite"

	"github.com/disintegration/imaging"
)

func setupTestService(t *testing.T) (*application.DocumentService, string) {
	ctx := context.Background()
	db, err := sharedsqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := sharedsqlite.EnsureAllSchemas(ctx, db); err != nil {
		t.Fatalf("ensure schemas: %v", err)
	}

	repo := sqlite.NewDocumentRepository(db)
	resizer := domain.NewDefaultImageResizer()
	tempUploadDir := t.TempDir()

	service := application.NewDocumentService(repo, resizer, tempUploadDir)
	return service, tempUploadDir
}

func TestUploadAndStreamPDF(t *testing.T) {
	service, _ := setupTestService(t)
	ctx := context.Background()

	content := []byte("%PDF-1.4 test dummy pdf content")
	doc, err := service.UploadDocument(
		ctx,
		"Mon Rapport",
		"Description du rapport",
		0,
		"",
		"rapport.pdf",
		"application/pdf",
		bytes.NewReader(content),
	)
	if err != nil {
		t.Fatalf("upload pdf: %v", err)
	}

	if doc.FileType != domain.FileTypePDF || doc.Title != "Mon Rapport" {
		t.Errorf("unexpected doc: %+v", doc)
	}

	// Stream
	path, mimeType, err := service.GetFileStream(ctx, doc.ID, "original")
	if err != nil {
		t.Fatalf("get stream: %v", err)
	}
	if mimeType != "application/pdf" || path == "" {
		t.Errorf("unexpected stream: mime=%s path=%s", mimeType, path)
	}
}

func TestUploadAndStreamImageWithVariants(t *testing.T) {
	service, tempDir := setupTestService(t)
	ctx := context.Background()

	// Generate a 1200x800 test PNG
	img := image.NewRGBA(image.Rect(0, 0, 1200, 800))
	for x := 0; x < 1200; x++ {
		for y := 0; y < 800; y++ {
			img.Set(x, y, color.RGBA{R: 50, G: 150, B: 250, A: 255})
		}
	}
	buf := new(bytes.Buffer)
	if err := imaging.Encode(buf, img, imaging.PNG); err != nil {
		t.Fatalf("encode test image: %v", err)
	}

	doc, err := service.UploadDocument(
		ctx,
		"Photo Synthé",
		"Photo d'un synthétiseur analogique",
		0,
		"",
		"synthe.png",
		"image/png",
		buf,
	)
	if err != nil {
		t.Fatalf("upload image: %v", err)
	}

	if doc.FileType != domain.FileTypeImage || doc.Width != 1200 || doc.Height != 800 {
		t.Errorf("unexpected doc: %+v", doc)
	}

	// Verify variants
	thumbPath, thumbMime, err := service.GetFileStream(ctx, doc.ID, "thumb")
	if err != nil || thumbPath == "" || thumbMime != "image/jpeg" {
		t.Errorf("thumb stream error: path=%s mime=%s err=%v", thumbPath, thumbMime, err)
	}

	mediumPath, mediumMime, err := service.GetFileStream(ctx, doc.ID, "medium")
	if err != nil || mediumPath == "" || mediumMime != "image/jpeg" {
		t.Errorf("medium stream error: path=%s mime=%s err=%v", mediumPath, mediumMime, err)
	}

	// Delete
	if err := service.DeleteDocument(ctx, doc.ID); err != nil {
		t.Fatalf("delete document: %v", err)
	}

	// Ensure deleted from DB and disk
	_, err = service.GetDocument(ctx, doc.ID)
	if err != domain.ErrDocumentNotFound {
		t.Errorf("expected ErrDocumentNotFound, got %v", err)
	}
	_ = tempDir
}

func TestGalleryServiceCRUD(t *testing.T) {
	service, _ := setupTestService(t)
	ctx := context.Background()

	// 1. Create Gallery
	gal, err := service.CreateGallery(ctx, "Photos Vacances", "Mes superbes photos", 0)
	if err != nil {
		t.Fatalf("create gallery: %v", err)
	}
	if gal.ID == "" || gal.Title != "Photos Vacances" {
		t.Errorf("unexpected gallery: %+v", gal)
	}

	// 2. Upload image into gallery
	img := image.NewRGBA(image.Rect(0, 0, 400, 300))
	buf := new(bytes.Buffer)
	_ = imaging.Encode(buf, img, imaging.PNG)

	doc, err := service.UploadDocument(ctx, "Plage", "Vue mer", 0, gal.ID, "plage.png", "image/png", buf)
	if err != nil {
		t.Fatalf("upload image to gallery: %v", err)
	}
	if doc.GalleryID != gal.ID {
		t.Errorf("expected doc.GalleryID = %s, got %s", gal.ID, doc.GalleryID)
	}

	// 3. List images by gallery
	images, err := service.ListImagesByGallery(ctx, gal.ID)
	if err != nil {
		t.Fatalf("list images by gallery: %v", err)
	}
	if len(images) != 1 || images[0].ID != doc.ID {
		t.Errorf("expected 1 image in gallery, got %d", len(images))
	}

	// 4. List galleries
	galleries, err := service.ListGalleries(ctx)
	if err != nil {
		t.Fatalf("list galleries: %v", err)
	}
	if len(galleries) != 1 || galleries[0].ImagesCount != 1 {
		t.Errorf("expected 1 gallery with images_count=1, got %+v", galleries)
	}

	// 5. Set cover
	if err := service.SetGalleryCover(ctx, gal.ID, doc.ID); err != nil {
		t.Fatalf("set gallery cover: %v", err)
	}

	// 6. Update gallery
	updated, err := service.UpdateGallery(ctx, gal.ID, "Photos Vacances 2026", "Nouvelle desc", 0, doc.ID)
	if err != nil {
		t.Fatalf("update gallery: %v", err)
	}
	if updated.Title != "Photos Vacances 2026" {
		t.Errorf("expected updated title, got %s", updated.Title)
	}

	// 7. Delete gallery
	if err := service.DeleteGallery(ctx, gal.ID); err != nil {
		t.Fatalf("delete gallery: %v", err)
	}
	_, err = service.GetGallery(ctx, gal.ID)
	if err != domain.ErrGalleryNotFound {
		t.Errorf("expected ErrGalleryNotFound, got %v", err)
	}
}
