package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"adytum/internal/core/documents/domain"
	"adytum/internal/shared/sqlite"
)

type DocumentRepository struct {
	db *sql.DB
}

func NewDocumentRepository(db *sql.DB) *DocumentRepository {
	return &DocumentRepository{db: db}
}

func EnsureDocumentSchema(ctx context.Context, db *sql.DB) error {
	const query = `
CREATE TABLE IF NOT EXISTS image_galleries (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    category_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
    cover_image_id TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE TABLE IF NOT EXISTS documents (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    original_filename TEXT NOT NULL,
    file_type TEXT NOT NULL CHECK (file_type IN ('IMAGE', 'PDF', 'AUDIO')),
    mime_type TEXT NOT NULL,
    file_path TEXT NOT NULL,
    file_size INTEGER NOT NULL,
    width INTEGER,
    height INTEGER,
    description TEXT,
    category_id INTEGER REFERENCES metadata_categories(id) ON DELETE SET NULL,
    gallery_id TEXT REFERENCES image_galleries(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE TABLE IF NOT EXISTS document_variants (
    id TEXT PRIMARY KEY,
    document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    variant_type TEXT NOT NULL CHECK (variant_type IN ('THUMB', 'MEDIUM', 'ORIGINAL')),
    file_path TEXT NOT NULL,
    file_size INTEGER NOT NULL,
    width INTEGER NOT NULL,
    height INTEGER NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_documents_type ON documents(file_type);
CREATE INDEX IF NOT EXISTS idx_documents_category ON documents(category_id);
CREATE INDEX IF NOT EXISTS idx_doc_variants_doc_id ON document_variants(document_id);
CREATE INDEX IF NOT EXISTS idx_image_galleries_cat ON image_galleries(category_id);
`
	_, err := db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("ensure documents sqlite schema: %w", err)
	}
	_, _ = db.ExecContext(ctx, "ALTER TABLE documents ADD COLUMN gallery_id TEXT REFERENCES image_galleries(id) ON DELETE SET NULL;")
	_, _ = db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_documents_gallery ON documents(gallery_id);")
	return nil
}

func (r *DocumentRepository) Create(ctx context.Context, doc *domain.Document) error {
	if err := doc.Validate(); err != nil {
		return err
	}
	const query = `
INSERT INTO documents (
    id, title, original_filename, file_type, mime_type, file_path, file_size, width, height, description, category_id, gallery_id, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, 0), NULLIF(?, ''), CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
`
	_, err := r.db.ExecContext(ctx, query,
		doc.ID,
		doc.Title,
		doc.OriginalFilename,
		string(doc.FileType),
		doc.MimeType,
		doc.FilePath,
		doc.FileSize,
		doc.Width,
		doc.Height,
		doc.Description,
		doc.CategoryID,
		doc.GalleryID,
	)
	if err != nil {
		return fmt.Errorf("sqlite create document: %w", err)
	}
	return nil
}

func (r *DocumentRepository) Update(ctx context.Context, doc *domain.Document) error {
	if err := doc.Validate(); err != nil {
		return err
	}
	const query = `
UPDATE documents
SET title = ?, description = ?, category_id = NULLIF(?, 0), gallery_id = NULLIF(?, ''), updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND deleted_at IS NULL;
`
	res, err := r.db.ExecContext(ctx, query, doc.Title, doc.Description, doc.CategoryID, doc.GalleryID, doc.ID)
	if err != nil {
		return fmt.Errorf("sqlite update document: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("sqlite update document rows affected: %w", err)
	}
	if rows == 0 {
		return domain.ErrDocumentNotFound
	}
	return nil
}

func (r *DocumentRepository) GetByID(ctx context.Context, id string) (*domain.Document, error) {
	const query = `
SELECT id, title, original_filename, file_type, mime_type, file_path, file_size, COALESCE(width, 0), COALESCE(height, 0),
       COALESCE(description, ''), COALESCE(category_id, 0), COALESCE(gallery_id, ''), created_at, updated_at, deleted_at
FROM documents
WHERE id = ? AND deleted_at IS NULL;
`
	doc := &domain.Document{}
	var ft string
	var createdAtRaw, updatedAtRaw any
	var deletedAtRaw any

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&doc.ID,
		&doc.Title,
		&doc.OriginalFilename,
		&ft,
		&doc.MimeType,
		&doc.FilePath,
		&doc.FileSize,
		&doc.Width,
		&doc.Height,
		&doc.Description,
		&doc.CategoryID,
		&doc.GalleryID,
		&createdAtRaw,
		&updatedAtRaw,
		&deletedAtRaw,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrDocumentNotFound
		}
		return nil, fmt.Errorf("sqlite get document: %w", err)
	}
	doc.FileType = domain.FileType(ft)
	doc.CreatedAt = sqlite.ParseTime(createdAtRaw)
	doc.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
	if deletedAtRaw != nil {
		t := sqlite.ParseTime(deletedAtRaw)
		doc.DeletedAt = &t
	}

	variants, err := r.GetVariantsByDocumentID(ctx, id)
	if err == nil {
		doc.Variants = variants
	}

	return doc, nil
}

func (r *DocumentRepository) ListByType(ctx context.Context, fileType domain.FileType) ([]domain.Document, error) {
	const query = `
SELECT id, title, original_filename, file_type, mime_type, file_path, file_size, COALESCE(width, 0), COALESCE(height, 0),
       COALESCE(description, ''), COALESCE(category_id, 0), COALESCE(gallery_id, ''), created_at, updated_at
FROM documents
WHERE file_type = ? AND deleted_at IS NULL
ORDER BY created_at DESC;
`
	rows, err := r.db.QueryContext(ctx, query, string(fileType))
	if err != nil {
		return nil, fmt.Errorf("sqlite list documents by type: %w", err)
	}
	defer rows.Close()

	var docs []domain.Document
	for rows.Next() {
		var doc domain.Document
		var ft string
		var createdAtRaw, updatedAtRaw any

		if err := rows.Scan(
			&doc.ID,
			&doc.Title,
			&doc.OriginalFilename,
			&ft,
			&doc.MimeType,
			&doc.FilePath,
			&doc.FileSize,
			&doc.Width,
			&doc.Height,
			&doc.Description,
			&doc.CategoryID,
			&doc.GalleryID,
			&createdAtRaw,
			&updatedAtRaw,
		); err != nil {
			return nil, fmt.Errorf("sqlite scan document: %w", err)
		}
		doc.FileType = domain.FileType(ft)
		doc.CreatedAt = sqlite.ParseTime(createdAtRaw)
		doc.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
		docs = append(docs, doc)
	}
	return docs, nil
}

func (r *DocumentRepository) ListAll(ctx context.Context) ([]domain.Document, error) {
	const query = `
SELECT id, title, original_filename, file_type, mime_type, file_path, file_size, COALESCE(width, 0), COALESCE(height, 0),
       COALESCE(description, ''), COALESCE(category_id, 0), COALESCE(gallery_id, ''), created_at, updated_at
FROM documents
WHERE deleted_at IS NULL
ORDER BY created_at DESC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("sqlite list all documents: %w", err)
	}
	defer rows.Close()

	var docs []domain.Document
	for rows.Next() {
		var doc domain.Document
		var ft string
		var createdAtRaw, updatedAtRaw any

		if err := rows.Scan(
			&doc.ID,
			&doc.Title,
			&doc.OriginalFilename,
			&ft,
			&doc.MimeType,
			&doc.FilePath,
			&doc.FileSize,
			&doc.Width,
			&doc.Height,
			&doc.Description,
			&doc.CategoryID,
			&doc.GalleryID,
			&createdAtRaw,
			&updatedAtRaw,
		); err != nil {
			return nil, fmt.Errorf("sqlite scan document: %w", err)
		}
		doc.FileType = domain.FileType(ft)
		doc.CreatedAt = sqlite.ParseTime(createdAtRaw)
		doc.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
		docs = append(docs, doc)
	}
	return docs, nil
}

func (r *DocumentRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM documents WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("sqlite delete document: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("sqlite delete document rows affected: %w", err)
	}
	if rows == 0 {
		return domain.ErrDocumentNotFound
	}
	return nil
}

func (r *DocumentRepository) CreateVariant(ctx context.Context, v *domain.DocumentVariant) error {
	if err := v.Validate(); err != nil {
		return err
	}
	const query = `
INSERT INTO document_variants (id, document_id, variant_type, file_path, file_size, width, height, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP);
`
	_, err := r.db.ExecContext(ctx, query,
		v.ID,
		v.DocumentID,
		string(v.VariantType),
		v.FilePath,
		v.FileSize,
		v.Width,
		v.Height,
	)
	if err != nil {
		return fmt.Errorf("sqlite create variant: %w", err)
	}
	return nil
}

func (r *DocumentRepository) GetVariantsByDocumentID(ctx context.Context, documentID string) ([]domain.DocumentVariant, error) {
	const query = `
SELECT id, document_id, variant_type, file_path, file_size, width, height, created_at
FROM document_variants
WHERE document_id = ?
ORDER BY width ASC;
`
	rows, err := r.db.QueryContext(ctx, query, documentID)
	if err != nil {
		return nil, fmt.Errorf("sqlite get variants by doc id: %w", err)
	}
	defer rows.Close()

	var variants []domain.DocumentVariant
	for rows.Next() {
		var v domain.DocumentVariant
		var vt string
		var createdAtRaw any
		if err := rows.Scan(&v.ID, &v.DocumentID, &vt, &v.FilePath, &v.FileSize, &v.Width, &v.Height, &createdAtRaw); err != nil {
			return nil, fmt.Errorf("sqlite scan variant: %w", err)
		}
		v.VariantType = domain.VariantType(vt)
		v.CreatedAt = sqlite.ParseTime(createdAtRaw)
		variants = append(variants, v)
	}
	return variants, nil
}

func (r *DocumentRepository) GetVariant(ctx context.Context, documentID string, variantType domain.VariantType) (*domain.DocumentVariant, error) {
	const query = `
SELECT id, document_id, variant_type, file_path, file_size, width, height, created_at
FROM document_variants
WHERE document_id = ? AND variant_type = ?
LIMIT 1;
`
	v := &domain.DocumentVariant{}
	var vt string
	var createdAtRaw any
	err := r.db.QueryRowContext(ctx, query, documentID, string(variantType)).Scan(
		&v.ID, &v.DocumentID, &vt, &v.FilePath, &v.FileSize, &v.Width, &v.Height, &createdAtRaw,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrDocumentVariantNotFound
		}
		return nil, fmt.Errorf("sqlite get variant: %w", err)
	}
	v.VariantType = domain.VariantType(vt)
	v.CreatedAt = sqlite.ParseTime(createdAtRaw)
	return v, nil
}

// Galleries

func (r *DocumentRepository) CreateGallery(ctx context.Context, g *domain.Gallery) error {
	if err := g.Validate(); err != nil {
		return err
	}
	const query = `
INSERT INTO image_galleries (id, title, description, category_id, cover_image_id, created_at, updated_at)
VALUES (?, ?, ?, NULLIF(?, 0), NULLIF(?, ''), CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
`
	_, err := r.db.ExecContext(ctx, query, g.ID, g.Title, g.Description, g.CategoryID, g.CoverImageID)
	if err != nil {
		return fmt.Errorf("sqlite create gallery: %w", err)
	}
	return nil
}

func (r *DocumentRepository) UpdateGallery(ctx context.Context, g *domain.Gallery) error {
	if err := g.Validate(); err != nil {
		return err
	}
	const query = `
UPDATE image_galleries
SET title = ?, description = ?, category_id = NULLIF(?, 0), cover_image_id = NULLIF(?, ''), updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND deleted_at IS NULL;
`
	res, err := r.db.ExecContext(ctx, query, g.Title, g.Description, g.CategoryID, g.CoverImageID, g.ID)
	if err != nil {
		return fmt.Errorf("sqlite update gallery: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("sqlite update gallery rows affected: %w", err)
	}
	if rows == 0 {
		return domain.ErrGalleryNotFound
	}
	return nil
}

func (r *DocumentRepository) GetGalleryByID(ctx context.Context, id string) (*domain.Gallery, error) {
	const query = `
SELECT g.id, g.title, COALESCE(g.description, ''), COALESCE(g.category_id, 0),
       COALESCE(c.name, ''),
       COALESCE(g.cover_image_id, (SELECT id FROM documents WHERE gallery_id = g.id AND deleted_at IS NULL ORDER BY created_at DESC LIMIT 1), ''),
       (SELECT COUNT(*) FROM documents WHERE gallery_id = g.id AND deleted_at IS NULL) AS images_count,
       g.created_at, g.updated_at, g.deleted_at
FROM image_galleries g
LEFT JOIN metadata_categories c ON c.id = g.category_id
WHERE g.id = ? AND g.deleted_at IS NULL;
`
	g := &domain.Gallery{}
	var createdAtRaw, updatedAtRaw any
	var deletedAtRaw any

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&g.ID,
		&g.Title,
		&g.Description,
		&g.CategoryID,
		&g.CategoryName,
		&g.CoverImageID,
		&g.ImagesCount,
		&createdAtRaw,
		&updatedAtRaw,
		&deletedAtRaw,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrGalleryNotFound
		}
		return nil, fmt.Errorf("sqlite get gallery by id: %w", err)
	}
	g.CreatedAt = sqlite.ParseTime(createdAtRaw)
	g.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
	if deletedAtRaw != nil {
		t := sqlite.ParseTime(deletedAtRaw)
		g.DeletedAt = &t
	}
	return g, nil
}

func (r *DocumentRepository) ListGalleries(ctx context.Context) ([]domain.Gallery, error) {
	const query = `
SELECT g.id, g.title, COALESCE(g.description, ''), COALESCE(g.category_id, 0),
       COALESCE(c.name, ''),
       COALESCE(g.cover_image_id, (SELECT id FROM documents WHERE gallery_id = g.id AND deleted_at IS NULL ORDER BY created_at DESC LIMIT 1), '') AS cover_id,
       COUNT(d.id) AS images_count,
       g.created_at, g.updated_at
FROM image_galleries g
LEFT JOIN metadata_categories c ON c.id = g.category_id
LEFT JOIN documents d ON d.gallery_id = g.id AND d.deleted_at IS NULL
WHERE g.deleted_at IS NULL
GROUP BY g.id, g.title, g.description, g.category_id, c.name, g.cover_image_id, g.created_at, g.updated_at
ORDER BY g.created_at DESC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("sqlite list galleries: %w", err)
	}
	defer rows.Close()

	var galleries []domain.Gallery
	for rows.Next() {
		var g domain.Gallery
		var createdAtRaw, updatedAtRaw any
		if err := rows.Scan(
			&g.ID,
			&g.Title,
			&g.Description,
			&g.CategoryID,
			&g.CategoryName,
			&g.CoverImageID,
			&g.ImagesCount,
			&createdAtRaw,
			&updatedAtRaw,
		); err != nil {
			return nil, fmt.Errorf("sqlite scan gallery: %w", err)
		}
		g.CreatedAt = sqlite.ParseTime(createdAtRaw)
		g.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
		galleries = append(galleries, g)
	}
	return galleries, nil
}

func (r *DocumentRepository) DeleteGallery(ctx context.Context, id string) error {
	const query = `DELETE FROM image_galleries WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("sqlite delete gallery: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("sqlite delete gallery rows affected: %w", err)
	}
	if rows == 0 {
		return domain.ErrGalleryNotFound
	}
	return nil
}

func (r *DocumentRepository) SetGalleryCover(ctx context.Context, galleryID, documentID string) error {
	const query = `
UPDATE image_galleries
SET cover_image_id = NULLIF(?, ''), updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND deleted_at IS NULL;
`
	res, err := r.db.ExecContext(ctx, query, documentID, galleryID)
	if err != nil {
		return fmt.Errorf("sqlite set gallery cover: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("sqlite set gallery cover rows affected: %w", err)
	}
	if rows == 0 {
		return domain.ErrGalleryNotFound
	}
	return nil
}

func (r *DocumentRepository) ListImagesByGalleryID(ctx context.Context, galleryID string) ([]domain.Document, error) {
	const query = `
SELECT id, title, original_filename, file_type, mime_type, file_path, file_size, COALESCE(width, 0), COALESCE(height, 0),
       COALESCE(description, ''), COALESCE(category_id, 0), COALESCE(gallery_id, ''), created_at, updated_at
FROM documents
WHERE gallery_id = ? AND deleted_at IS NULL
ORDER BY created_at DESC;
`
	rows, err := r.db.QueryContext(ctx, query, galleryID)
	if err != nil {
		return nil, fmt.Errorf("sqlite list images by gallery: %w", err)
	}
	defer rows.Close()

	var docs []domain.Document
	for rows.Next() {
		var doc domain.Document
		var ft string
		var createdAtRaw, updatedAtRaw any
		if err := rows.Scan(
			&doc.ID,
			&doc.Title,
			&doc.OriginalFilename,
			&ft,
			&doc.MimeType,
			&doc.FilePath,
			&doc.FileSize,
			&doc.Width,
			&doc.Height,
			&doc.Description,
			&doc.CategoryID,
			&doc.GalleryID,
			&createdAtRaw,
			&updatedAtRaw,
		); err != nil {
			return nil, fmt.Errorf("sqlite scan gallery image: %w", err)
		}
		doc.FileType = domain.FileType(ft)
		doc.CreatedAt = sqlite.ParseTime(createdAtRaw)
		doc.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
		docs = append(docs, doc)
	}
	return docs, nil
}
