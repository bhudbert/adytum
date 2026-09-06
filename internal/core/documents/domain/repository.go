package domain

import (
	"context"
)

type DocumentRepository interface {
	Create(ctx context.Context, doc *Document) error
	Update(ctx context.Context, doc *Document) error
	GetByID(ctx context.Context, id string) (*Document, error)
	ListByType(ctx context.Context, fileType FileType) ([]Document, error)
	ListAll(ctx context.Context) ([]Document, error)
	Delete(ctx context.Context, id string) error

	CreateVariant(ctx context.Context, variant *DocumentVariant) error
	GetVariantsByDocumentID(ctx context.Context, documentID string) ([]DocumentVariant, error)
	GetVariant(ctx context.Context, documentID string, variantType VariantType) (*DocumentVariant, error)

	CreateGallery(ctx context.Context, gallery *Gallery) error
	UpdateGallery(ctx context.Context, gallery *Gallery) error
	GetGalleryByID(ctx context.Context, id string) (*Gallery, error)
	ListGalleries(ctx context.Context) ([]Gallery, error)
	DeleteGallery(ctx context.Context, id string) error
	SetGalleryCover(ctx context.Context, galleryID, documentID string) error
	ListImagesByGalleryID(ctx context.Context, galleryID string) ([]Document, error)
}
