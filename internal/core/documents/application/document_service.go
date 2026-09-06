package application

import (
	"context"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"adytum/internal/core/documents/domain"

	"github.com/google/uuid"
)

type DocumentService struct {
	repo          domain.DocumentRepository
	resizer       domain.ImageResizer
	uploadBaseDir string
}

func NewDocumentService(repo domain.DocumentRepository, resizer domain.ImageResizer, uploadBaseDir string) *DocumentService {
	if uploadBaseDir == "" {
		uploadBaseDir = "./data/uploads"
	}
	return &DocumentService{
		repo:          repo,
		resizer:       resizer,
		uploadBaseDir: uploadBaseDir,
	}
}

func (s *DocumentService) EnsureDirectories() error {
	docsDir := filepath.Join(s.uploadBaseDir, "documents")
	variantsDir := filepath.Join(s.uploadBaseDir, "images", "variants")
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		return fmt.Errorf("create documents dir: %w", err)
	}
	if err := os.MkdirAll(variantsDir, 0755); err != nil {
		return fmt.Errorf("create variants dir: %w", err)
	}
	return nil
}

func (s *DocumentService) UploadDocument(
	ctx context.Context,
	title string,
	description string,
	categoryID int64,
	galleryID string,
	originalFilename string,
	mimeType string,
	src io.Reader,
) (*domain.Document, error) {
	if err := s.EnsureDirectories(); err != nil {
		return nil, err
	}

	fileType, detectedMime := detectFileTypeAndMime(originalFilename, mimeType)
	if !fileType.IsValid() {
		return nil, domain.ErrInvalidFileType
	}
	if strings.TrimSpace(title) == "" {
		title = strings.TrimSuffix(filepath.Base(originalFilename), filepath.Ext(originalFilename))
		if title == "" {
			title = "Document sans titre"
		}
	}

	docID := uuid.New().String()
	sanitizedName := sanitizeFilename(originalFilename)
	destPath := filepath.Join(s.uploadBaseDir, "documents", fmt.Sprintf("%s_%s", docID, sanitizedName))

	out, err := os.Create(destPath)
	if err != nil {
		return nil, fmt.Errorf("create destination file: %w", err)
	}
	defer out.Close()

	written, err := io.Copy(out, src)
	if err != nil {
		_ = os.Remove(destPath)
		return nil, fmt.Errorf("write document content: %w", err)
	}
	_ = out.Close()

	doc := &domain.Document{
		ID:               docID,
		Title:            strings.TrimSpace(title),
		OriginalFilename: originalFilename,
		FileType:         fileType,
		MimeType:         detectedMime,
		FilePath:         destPath,
		FileSize:         written,
		Description:      strings.TrimSpace(description),
		CategoryID:       categoryID,
		GalleryID:        galleryID,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if fileType == domain.FileTypeImage {
		variantsDir := filepath.Join(s.uploadBaseDir, "images", "variants")
		variants, origW, origH, err := s.resizer.ProcessImage(destPath, variantsDir, docID)
		if err != nil {
			_ = os.Remove(destPath)
			return nil, fmt.Errorf("process image variants: %w", err)
		}
		doc.Width = origW
		doc.Height = origH
		doc.Variants = variants

		if err := s.repo.Create(ctx, doc); err != nil {
			_ = os.Remove(destPath)
			for _, v := range variants {
				_ = os.Remove(v.FilePath)
			}
			return nil, fmt.Errorf("save image document: %w", err)
		}

		for _, v := range variants {
			if err := s.repo.CreateVariant(ctx, &v); err != nil {
				return nil, fmt.Errorf("save document variant: %w", err)
			}
		}
	} else {
		if err := s.repo.Create(ctx, doc); err != nil {
			_ = os.Remove(destPath)
			return nil, fmt.Errorf("save pdf document: %w", err)
		}
	}

	return doc, nil
}

func (s *DocumentService) GetDocument(ctx context.Context, id string) (*domain.Document, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *DocumentService) ListDocuments(ctx context.Context, fileType string) ([]domain.Document, error) {
	if fileType != "" {
		ft := domain.FileType(strings.ToUpper(fileType))
		if ft.IsValid() {
			return s.repo.ListByType(ctx, ft)
		}
	}
	return s.repo.ListAll(ctx)
}

func (s *DocumentService) UpdateDocument(ctx context.Context, id string, title, description string, categoryID int64, galleryID string) (*domain.Document, error) {
	doc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(title) != "" {
		doc.Title = strings.TrimSpace(title)
	}
	doc.Description = strings.TrimSpace(description)
	doc.CategoryID = categoryID
	if galleryID != "" {
		doc.GalleryID = galleryID
	}
	doc.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

// Galleries

func (s *DocumentService) CreateGallery(ctx context.Context, title, description string, categoryID int64) (*domain.Gallery, error) {
	if strings.TrimSpace(title) == "" {
		return nil, domain.ErrInvalidGalleryTitle
	}
	gal := &domain.Gallery{
		ID:          uuid.New().String(),
		Title:       strings.TrimSpace(title),
		Description: strings.TrimSpace(description),
		CategoryID:  categoryID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.repo.CreateGallery(ctx, gal); err != nil {
		return nil, err
	}
	return gal, nil
}

func (s *DocumentService) UpdateGallery(ctx context.Context, id string, title, description string, categoryID int64, coverImageID string) (*domain.Gallery, error) {
	gal, err := s.repo.GetGalleryByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(title) != "" {
		gal.Title = strings.TrimSpace(title)
	}
	gal.Description = strings.TrimSpace(description)
	gal.CategoryID = categoryID
	if coverImageID != "" {
		gal.CoverImageID = coverImageID
	}
	gal.UpdatedAt = time.Now()

	if err := s.repo.UpdateGallery(ctx, gal); err != nil {
		return nil, err
	}
	return gal, nil
}

func (s *DocumentService) GetGallery(ctx context.Context, id string) (*domain.Gallery, error) {
	return s.repo.GetGalleryByID(ctx, id)
}

func (s *DocumentService) ListGalleries(ctx context.Context) ([]domain.Gallery, error) {
	return s.repo.ListGalleries(ctx)
}

func (s *DocumentService) DeleteGallery(ctx context.Context, id string) error {
	return s.repo.DeleteGallery(ctx, id)
}

func (s *DocumentService) SetGalleryCover(ctx context.Context, galleryID, documentID string) error {
	return s.repo.SetGalleryCover(ctx, galleryID, documentID)
}

func (s *DocumentService) ListImagesByGallery(ctx context.Context, galleryID string) ([]domain.Document, error) {
	return s.repo.ListImagesByGalleryID(ctx, galleryID)
}

func (s *DocumentService) DeleteDocument(ctx context.Context, id string) error {
	doc, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	_ = os.Remove(doc.FilePath)
	for _, v := range doc.Variants {
		_ = os.Remove(v.FilePath)
	}
	return nil
}

func (s *DocumentService) GetFileStream(ctx context.Context, docID string, size string) (string, string, error) {
	doc, err := s.repo.GetByID(ctx, docID)
	if err != nil {
		return "", "", err
	}

	if doc.FileType == domain.FileTypePDF {
		return doc.FilePath, "application/pdf", nil
	}

	size = strings.ToLower(strings.TrimSpace(size))
	switch size {
	case "thumb":
		v, err := s.repo.GetVariant(ctx, docID, domain.VariantThumb)
		if err == nil && v.FilePath != "" {
			return v.FilePath, "image/jpeg", nil
		}
	case "medium":
		v, err := s.repo.GetVariant(ctx, docID, domain.VariantMedium)
		if err == nil && v.FilePath != "" {
			return v.FilePath, "image/jpeg", nil
		}
		// Fallback to original if medium was not generated
		vOrig, errOrig := s.repo.GetVariant(ctx, docID, domain.VariantOriginal)
		if errOrig == nil && vOrig.FilePath != "" {
			return vOrig.FilePath, "image/jpeg", nil
		}
	case "original":
		v, err := s.repo.GetVariant(ctx, docID, domain.VariantOriginal)
		if err == nil && v.FilePath != "" {
			return v.FilePath, "image/jpeg", nil
		}
	}

	return doc.FilePath, doc.MimeType, nil
}

var safeFilenameRegex = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func sanitizeFilename(name string) string {
	base := filepath.Base(name)
	sanitized := safeFilenameRegex.ReplaceAllString(base, "_")
	if sanitized == "" || sanitized == "." {
		return "file"
	}
	return sanitized
}

func detectFileTypeAndMime(filename, providedMime string) (domain.FileType, string) {
	ext := strings.ToLower(filepath.Ext(filename))
	if ext == ".pdf" || strings.Contains(providedMime, "pdf") {
		return domain.FileTypePDF, "application/pdf"
	}

	switch ext {
	case ".jpg", ".jpeg":
		return domain.FileTypeImage, "image/jpeg"
	case ".png":
		return domain.FileTypeImage, "image/png"
	case ".gif":
		return domain.FileTypeImage, "image/gif"
	case ".webp":
		return domain.FileTypeImage, "image/webp"
	case ".mp3":
		return domain.FileTypeAudio, "audio/mpeg"
	case ".wav":
		return domain.FileTypeAudio, "audio/wav"
	case ".flac":
		return domain.FileTypeAudio, "audio/flac"
	case ".ogg":
		return domain.FileTypeAudio, "audio/ogg"
	case ".m4a":
		return domain.FileTypeAudio, "audio/mp4"
	case ".aac":
		return domain.FileTypeAudio, "audio/aac"
	}

	if strings.HasPrefix(providedMime, "image/") {
		return domain.FileTypeImage, providedMime
	}
	if strings.HasPrefix(providedMime, "audio/") {
		return domain.FileTypeAudio, providedMime
	}

	detected := mime.TypeByExtension(ext)
	if strings.HasPrefix(detected, "image/") {
		return domain.FileTypeImage, detected
	}
	if strings.HasPrefix(detected, "audio/") {
		return domain.FileTypeAudio, detected
	}

	return "", ""
}
