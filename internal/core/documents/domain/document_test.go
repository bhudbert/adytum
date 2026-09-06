package domain_test

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"adytum/internal/core/documents/domain"

	"github.com/disintegration/imaging"
)

func TestDocumentValidation(t *testing.T) {
	doc := &domain.Document{
		ID:       "doc-1",
		Title:    "Mon document",
		FileType: domain.FileTypePDF,
		FilePath: "/path/to/doc.pdf",
	}
	if err := doc.Validate(); err != nil {
		t.Fatalf("expected valid document, got %v", err)
	}

	invalid := &domain.Document{}
	if err := invalid.Validate(); err == nil {
		t.Fatal("expected error on empty document, got nil")
	}

	invalidType := &domain.Document{
		ID:       "doc-2",
		Title:    "Test",
		FileType: "DOCX",
		FilePath: "/path/to/doc.docx",
	}
	if err := invalidType.Validate(); err != domain.ErrInvalidFileType {
		t.Fatalf("expected ErrInvalidFileType, got %v", err)
	}
}

func TestGalleryValidation(t *testing.T) {
	g := &domain.Gallery{
		ID:    "gal-1",
		Title: "Ma Galerie",
	}
	if err := g.Validate(); err != nil {
		t.Fatalf("expected valid gallery, got %v", err)
	}

	invalid := &domain.Gallery{}
	if err := invalid.Validate(); err != domain.ErrInvalidGalleryID {
		t.Fatalf("expected ErrInvalidGalleryID, got %v", err)
	}

	invalidTitle := &domain.Gallery{ID: "gal-2"}
	if err := invalidTitle.Validate(); err != domain.ErrInvalidGalleryTitle {
		t.Fatalf("expected ErrInvalidGalleryTitle, got %v", err)
	}
}

func TestImageResizerVariants(t *testing.T) {
	tempDir := t.TempDir()
	srcImgPath := filepath.Join(tempDir, "source.png")

	// Create a test 1000x500 image (W > 800)
	img := image.NewRGBA(image.Rect(0, 0, 1000, 500))
	for x := 0; x < 1000; x++ {
		for y := 0; y < 500; y++ {
			img.Set(x, y, color.RGBA{R: 200, G: 100, B: 50, A: 255})
		}
	}
	if err := imaging.Save(img, srcImgPath); err != nil {
		t.Fatalf("save test image: %v", err)
	}

	resizer := domain.NewDefaultImageResizer()
	variantsDir := filepath.Join(tempDir, "variants")
	variants, w, h, err := resizer.ProcessImage(srcImgPath, variantsDir, "test-doc")
	if err != nil {
		t.Fatalf("process image: %v", err)
	}

	if w != 1000 || h != 500 {
		t.Errorf("expected 1000x500, got %dx%d", w, h)
	}

	// For 1000x500, we expect: THUMB (max 300), MEDIUM (max 800 because W > 800), and ORIGINAL (max 1920) -> 3 variants
	if len(variants) != 3 {
		t.Fatalf("expected 3 variants, got %d", len(variants))
	}

	var hasThumb, hasMedium, hasOriginal bool
	for _, v := range variants {
		switch v.VariantType {
		case domain.VariantThumb:
			hasThumb = true
			if v.Width > 300 || v.Height > 300 {
				t.Errorf("thumb exceeded 300px: %dx%d", v.Width, v.Height)
			}
		case domain.VariantMedium:
			hasMedium = true
			if v.Width > 800 || v.Height > 800 {
				t.Errorf("medium exceeded 800px: %dx%d", v.Width, v.Height)
			}
		case domain.VariantOriginal:
			hasOriginal = true
			if v.Width != 1000 || v.Height != 500 {
				t.Errorf("original dimensions changed: %dx%d", v.Width, v.Height)
			}
		}
		if _, err := os.Stat(v.FilePath); err != nil {
			t.Errorf("variant file does not exist: %v", err)
		}
	}

	if !hasThumb || !hasMedium || !hasOriginal {
		t.Errorf("missing variant: thumb=%v, medium=%v, original=%v", hasThumb, hasMedium, hasOriginal)
	}

	// Small image test (200x150) -> should NOT have MEDIUM variant
	srcSmallPath := filepath.Join(tempDir, "small.png")
	smallImg := image.NewRGBA(image.Rect(0, 0, 200, 150))
	if err := imaging.Save(smallImg, srcSmallPath); err != nil {
		t.Fatalf("save small image: %v", err)
	}

	smallVariants, sw, sh, err := resizer.ProcessImage(srcSmallPath, variantsDir, "small-doc")
	if err != nil {
		t.Fatalf("process small image: %v", err)
	}
	if sw != 200 || sh != 150 {
		t.Errorf("expected 200x150, got %dx%d", sw, sh)
	}
	// Expected: THUMB and ORIGINAL only (no MEDIUM because <= 800)
	if len(smallVariants) != 2 {
		t.Fatalf("expected 2 variants for small image, got %d", len(smallVariants))
	}
}
