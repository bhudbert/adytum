package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type FileType string

const (
	FileTypeImage FileType = "IMAGE"
	FileTypePDF   FileType = "PDF"
	FileTypeAudio FileType = "AUDIO"
)

func (f FileType) IsValid() bool {
	return f == FileTypeImage || f == FileTypePDF || f == FileTypeAudio
}

type VariantType string

const (
	VariantThumb    VariantType = "THUMB"
	VariantMedium   VariantType = "MEDIUM"
	VariantOriginal VariantType = "ORIGINAL"
)

func (v VariantType) IsValid() bool {
	return v == VariantThumb || v == VariantMedium || v == VariantOriginal
}

var (
	ErrInvalidDocumentID       = errors.New("identifiant de document invalide")
	ErrInvalidDocumentTitle    = errors.New("le titre du document est requis")
	ErrInvalidFileType         = errors.New("type de fichier non supporté (IMAGE ou PDF uniquement)")
	ErrInvalidFilePath         = errors.New("le chemin du fichier est requis")
	ErrDocumentNotFound        = errors.New("document introuvable")
	ErrDocumentVariantNotFound = errors.New("variante de document introuvable")
)

type Document struct {
	ID               string            `json:"id"`
	Title            string            `json:"title"`
	OriginalFilename string            `json:"original_filename"`
	FileType         FileType          `json:"file_type"`
	MimeType         string            `json:"mime_type"`
	FilePath         string            `json:"file_path"`
	FileSize         int64             `json:"file_size"`
	Width            int               `json:"width,omitempty"`
	Height           int               `json:"height,omitempty"`
	Description      string            `json:"description,omitempty"`
	CategoryID       int64             `json:"category_id,omitempty"`
	GalleryID        string            `json:"gallery_id,omitempty"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
	DeletedAt        *time.Time        `json:"deleted_at,omitempty"`
	Variants         []DocumentVariant `json:"variants,omitempty"`
}

func (d Document) FormattedFileSize() string {
	const unit = 1024
	if d.FileSize < unit {
		return fmt.Sprintf("%d o", d.FileSize)
	}
	div, exp := int64(unit), 0
	for n := d.FileSize / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %co", float64(d.FileSize)/float64(div), "KMGTPE"[exp])
}

func (d *Document) Validate() error {
	if strings.TrimSpace(d.ID) == "" {
		return ErrInvalidDocumentID
	}
	if strings.TrimSpace(d.Title) == "" {
		return ErrInvalidDocumentTitle
	}
	if !d.FileType.IsValid() {
		return ErrInvalidFileType
	}
	if strings.TrimSpace(d.FilePath) == "" {
		return ErrInvalidFilePath
	}
	return nil
}

type DocumentVariant struct {
	ID          string      `json:"id"`
	DocumentID  string      `json:"document_id"`
	VariantType VariantType `json:"variant_type"`
	FilePath    string      `json:"file_path"`
	FileSize    int64       `json:"file_size"`
	Width       int         `json:"width"`
	Height      int         `json:"height"`
	CreatedAt   time.Time   `json:"created_at"`
}

func (v *DocumentVariant) Validate() error {
	if strings.TrimSpace(v.ID) == "" {
		return errors.New("identifiant de variante invalide")
	}
	if strings.TrimSpace(v.DocumentID) == "" {
		return ErrInvalidDocumentID
	}
	if !v.VariantType.IsValid() {
		return errors.New("type de variante invalide")
	}
	if strings.TrimSpace(v.FilePath) == "" {
		return ErrInvalidFilePath
	}
	return nil
}
