package web

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	documentsapp "adytum/internal/core/documents/application"
	documentsdomain "adytum/internal/core/documents/domain"
	classificationapp "adytum/internal/shared/classification/application"
	classificationdomain "adytum/internal/shared/classification/domain"
	"adytum/internal/view"
)

type pageData struct {
	Title              string
	Page               string
	ActiveTab          string
	Documents          []documentsdomain.Document
	Document           *documentsdomain.Document
	Galleries          []documentsdomain.Gallery
	Gallery            *documentsdomain.Gallery
	SelectedDocumentID string
	SelectedGalleryID  string
	MetadataCategories []classificationdomain.MetadataCategory
	AcceptMime         string
	ErrorMessage       string
	NoticeMessage      string
	TargetInputID      string
}

type DocumentHandler struct {
	service         *documentsapp.DocumentService
	categoryService *classificationapp.MetadataCategoryService
	renderer        *view.Renderer
}

func NewDocumentHandler(
	service *documentsapp.DocumentService,
	categoryService *classificationapp.MetadataCategoryService,
	renderer *view.Renderer,
) *DocumentHandler {
	return &DocumentHandler{
		service:         service,
		categoryService: categoryService,
		renderer:        renderer,
	}
}

// PDFView gère la liste, l'import et la visionneuse de fichiers PDF.
func (h *DocumentHandler) PDFView(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	docs, err := h.service.ListDocuments(ctx, string(documentsdomain.FileTypePDF))
	if err != nil {
		slog.ErrorContext(ctx, "list pdf documents", "error", err)
		http.Error(w, "impossible de lister les documents PDF", http.StatusInternalServerError)
		return
	}

	selectedID := r.URL.Query().Get("selected_id")
	var selectedDoc *documentsdomain.Document
	if selectedID != "" {
		doc, err := h.service.GetDocument(ctx, selectedID)
		if err == nil {
			selectedDoc = doc
		}
	}

	var categories []classificationdomain.MetadataCategory
	if h.categoryService != nil {
		cats, _ := h.categoryService.List(ctx)
		categories = cats
	}

	var noticeMsg string
	if r.URL.Query().Get("updated") == "true" {
		noticeMsg = "Document mis à jour avec succès."
	}

	data := pageData{
		Title:              "Documents PDF - Adytum",
		Page:               "documents-pdf",
		ActiveTab:          "pdf",
		Documents:          docs,
		Document:           selectedDoc,
		SelectedDocumentID: selectedID,
		MetadataCategories: categories,
		AcceptMime:         "application/pdf",
		NoticeMessage:      noticeMsg,
	}

	if isHTMXRequest(r) && r.Header.Get("HX-Target") == "pdf-content-container" {
		if err := h.renderer.Render(w, "documents-pdf-content", data); err != nil {
			slog.ErrorContext(ctx, "render pdf content fragment", "error", err)
			http.Error(w, "erreur de rendu", http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(ctx, "render documents pdf page", "error", err)
		http.Error(w, "erreur de rendu de la page", http.StatusInternalServerError)
	}
}

// ImagesView affiche la liste des galeries d'images et les formulaires de gestion.
func (h *DocumentHandler) ImagesView(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	galleries, err := h.service.ListGalleries(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "list galleries", "error", err)
		http.Error(w, "impossible de lister les galeries", http.StatusInternalServerError)
		return
	}

	var categories []classificationdomain.MetadataCategory
	if h.categoryService != nil {
		cats, _ := h.categoryService.List(ctx)
		categories = cats
	}

	var noticeMsg string
	if r.URL.Query().Get("created") == "true" {
		noticeMsg = "Galerie créée avec succès."
	} else if r.URL.Query().Get("deleted") == "true" {
		noticeMsg = "Galerie supprimée avec succès."
	}

	data := pageData{
		Title:              "Galeries d'Images - Adytum",
		Page:               "documents-images",
		ActiveTab:          "images",
		Galleries:          galleries,
		MetadataCategories: categories,
		AcceptMime:         "image/*",
		NoticeMessage:      noticeMsg,
	}

	if isHTMXRequest(r) && (r.Header.Get("HX-Target") == "images-content-container" || r.Header.Get("HX-Target") == "main-content") {
		if err := h.renderer.Render(w, "documents-images-content", data); err != nil {
			slog.ErrorContext(ctx, "render images galleries fragment", "error", err)
			http.Error(w, "erreur de rendu", http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(ctx, "render documents images page", "error", err)
		http.Error(w, "erreur de rendu de la page", http.StatusInternalServerError)
	}
}

// GalleryDetailView affiche le contenu d'une galerie d'images et permet d'y ajouter des photos.
func (h *DocumentHandler) GalleryDetailView(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	galID := extractID(r, "id")
	if galID == "" {
		http.Error(w, "identifiant de galerie manquant", http.StatusBadRequest)
		return
	}

	gallery, err := h.service.GetGallery(ctx, galID)
	if err != nil {
		slog.ErrorContext(ctx, "get gallery", "id", galID, "error", err)
		http.Error(w, "galerie introuvable", http.StatusNotFound)
		return
	}

	images, err := h.service.ListImagesByGallery(ctx, galID)
	if err != nil {
		slog.ErrorContext(ctx, "list images by gallery", "id", galID, "error", err)
		http.Error(w, "impossible de charger les images de la galerie", http.StatusInternalServerError)
		return
	}

	var categories []classificationdomain.MetadataCategory
	if h.categoryService != nil {
		cats, _ := h.categoryService.List(ctx)
		categories = cats
	}

	var noticeMsg string
	if r.URL.Query().Get("updated") == "true" {
		noticeMsg = "Galerie mise à jour avec succès."
	} else if r.URL.Query().Get("uploaded") == "true" {
		noticeMsg = "Image ajoutée à la galerie avec succès."
	} else if r.URL.Query().Get("cover_set") == "true" {
		noticeMsg = "Image de couverture définie avec succès."
	}

	data := pageData{
		Title:              fmt.Sprintf("%s - Galerie d'Images", gallery.Title),
		Page:               "documents-gallery-detail",
		ActiveTab:          "images",
		Gallery:            gallery,
		Documents:          images,
		MetadataCategories: categories,
		AcceptMime:         "image/*",
		NoticeMessage:      noticeMsg,
	}

	if isHTMXRequest(r) && (r.Header.Get("HX-Target") == "gallery-content-container" || r.Header.Get("HX-Target") == "images-content-container" || r.Header.Get("HX-Target") == "main-content") {
		if err := h.renderer.Render(w, "documents-gallery-detail", data); err != nil {
			slog.ErrorContext(ctx, "render gallery detail fragment", "error", err)
			http.Error(w, "erreur de rendu", http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(ctx, "render documents gallery detail page", "error", err)
		http.Error(w, "erreur de rendu de la page", http.StatusInternalServerError)
	}
}

// CreateGallery crée une nouvelle galerie d'images.
func (h *DocumentHandler) CreateGallery(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if err := r.ParseForm(); err != nil {
		http.Error(w, "formulaire invalide", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	description := r.FormValue("description")
	categoryIDStr := r.FormValue("category_id")
	var categoryID int64
	if categoryIDStr != "" {
		categoryID, _ = strconv.ParseInt(categoryIDStr, 10, 64)
	}

	gal, err := h.service.CreateGallery(ctx, title, description, categoryID)
	if err != nil {
		slog.ErrorContext(ctx, "create gallery", "error", err)
		http.Error(w, fmt.Sprintf("erreur de création de galerie: %v", err), http.StatusBadRequest)
		return
	}

	redirectURL := fmt.Sprintf("/galleries/%s", gal.ID)
	if isHTMXRequest(r) {
		w.Header().Set("HX-Redirect", redirectURL)
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

// UpdateGallery met à jour les informations d'une galerie.
func (h *DocumentHandler) UpdateGallery(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	galID := extractID(r, "id")
	if galID == "" {
		http.Error(w, "identifiant manquant", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "formulaire invalide", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	description := r.FormValue("description")
	categoryIDStr := r.FormValue("category_id")
	coverImageID := r.FormValue("cover_image_id")
	var categoryID int64
	if categoryIDStr != "" {
		categoryID, _ = strconv.ParseInt(categoryIDStr, 10, 64)
	}

	_, err := h.service.UpdateGallery(ctx, galID, title, description, categoryID, coverImageID)
	if err != nil {
		slog.ErrorContext(ctx, "update gallery", "id", galID, "error", err)
		http.Error(w, fmt.Sprintf("erreur lors de la mise à jour: %v", err), http.StatusInternalServerError)
		return
	}

	redirectURL := fmt.Sprintf("/galleries/%s?updated=true", galID)
	if isHTMXRequest(r) {
		w.Header().Set("HX-Redirect", redirectURL)
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

// DeleteGallery supprime une galerie.
func (h *DocumentHandler) DeleteGallery(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	galID := extractID(r, "id")
	if galID == "" {
		http.Error(w, "identifiant manquant", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteGallery(ctx, galID); err != nil {
		slog.ErrorContext(ctx, "delete gallery", "id", galID, "error", err)
		http.Error(w, "impossible de supprimer la galerie", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		w.Header().Set("HX-Redirect", "/documents/images?deleted=true")
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, "/documents/images?deleted=true", http.StatusSeeOther)
}

// SetCoverImage définit l'image de couverture d'une galerie.
func (h *DocumentHandler) SetCoverImage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	galID := extractID(r, "id")
	docID := r.URL.Query().Get("document_id")
	if docID == "" {
		_ = r.ParseForm()
		docID = r.FormValue("document_id")
	}

	if galID == "" || docID == "" {
		http.Error(w, "paramètres manquants", http.StatusBadRequest)
		return
	}

	if err := h.service.SetGalleryCover(ctx, galID, docID); err != nil {
		slog.ErrorContext(ctx, "set gallery cover", "gallery_id", galID, "document_id", docID, "error", err)
		http.Error(w, "erreur lors de la définition de la couverture", http.StatusInternalServerError)
		return
	}

	redirectURL := fmt.Sprintf("/galleries/%s?cover_set=true", galID)
	if isHTMXRequest(r) {
		w.Header().Set("HX-Redirect", redirectURL)
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

// RawStream diffuse le fichier brut ou la variante demandée.
func (h *DocumentHandler) RawStream(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	docID := extractID(r, "id")
	if docID == "" {
		http.Error(w, "identifiant manquant", http.StatusBadRequest)
		return
	}

	size := r.URL.Query().Get("size")
	filePath, mimeType, err := h.service.GetFileStream(ctx, docID, size)
	if err != nil {
		slog.ErrorContext(ctx, "get file stream", "doc_id", docID, "error", err)
		http.Error(w, "fichier introuvable", http.StatusNotFound)
		return
	}

	// Entêtes HTTP recommandés : mise en cache et type de contenu
	w.Header().Set("Cache-Control", "public, max-age=86400")
	if mimeType != "" {
		w.Header().Set("Content-Type", mimeType)
	}
	w.Header().Set("Content-Disposition", "inline")

	http.ServeFile(w, r, filePath)
}

// Upload traite l'envoi multipart d'un document.
func (h *DocumentHandler) Upload(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if err := r.ParseMultipartForm(50 << 20); err != nil {
		http.Error(w, "fichier trop volumineux ou requête invalide", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "fichier requis", http.StatusBadRequest)
		return
	}
	defer file.Close()

	title := r.FormValue("title")
	description := r.FormValue("description")
	categoryIDStr := r.FormValue("category_id")
	galleryID := r.FormValue("gallery_id")
	var categoryID int64
	if categoryIDStr != "" {
		categoryID, _ = strconv.ParseInt(categoryIDStr, 10, 64)
	}

	doc, err := h.service.UploadDocument(
		ctx,
		title,
		description,
		categoryID,
		galleryID,
		header.Filename,
		header.Header.Get("Content-Type"),
		file,
	)
	if err != nil {
		slog.ErrorContext(ctx, "upload document", "error", err)
		http.Error(w, fmt.Sprintf("erreur lors de l'import: %v", err), http.StatusBadRequest)
		return
	}

	redirectURL := "/documents/images"
	if doc.FileType == documentsdomain.FileTypePDF {
		redirectURL = fmt.Sprintf("/documents/pdf?selected_id=%s", doc.ID)
	} else if doc.GalleryID != "" {
		redirectURL = fmt.Sprintf("/galleries/%s?uploaded=true", doc.GalleryID)
	}

	if isHTMXRequest(r) {
		w.Header().Set("HX-Redirect", redirectURL)
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

// Update met à jour les métadonnées d'un document (titre, description, catégorie, galerie).
func (h *DocumentHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	docID := extractID(r, "id")
	if docID == "" {
		http.Error(w, "identifiant manquant", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "données de formulaire invalides", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	description := r.FormValue("description")
	categoryIDStr := r.FormValue("category_id")
	galleryID := r.FormValue("gallery_id")
	var categoryID int64
	if categoryIDStr != "" {
		categoryID, _ = strconv.ParseInt(categoryIDStr, 10, 64)
	}

	doc, err := h.service.UpdateDocument(ctx, docID, title, description, categoryID, galleryID)
	if err != nil {
		slog.ErrorContext(ctx, "update document", "id", docID, "error", err)
		http.Error(w, fmt.Sprintf("erreur lors de la mise à jour: %v", err), http.StatusInternalServerError)
		return
	}

	redirectURL := fmt.Sprintf("/documents/pdf?selected_id=%s&updated=true", doc.ID)
	if doc.FileType == documentsdomain.FileTypeImage {
		if doc.GalleryID != "" {
			redirectURL = fmt.Sprintf("/galleries/%s?updated=true", doc.GalleryID)
		} else {
			redirectURL = "/documents/images"
		}
	}

	if isHTMXRequest(r) {
		w.Header().Set("HX-Redirect", redirectURL)
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

// Delete supprime un document et ses variantes.
func (h *DocumentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	docID := extractID(r, "id")
	if docID == "" {
		http.Error(w, "identifiant manquant", http.StatusBadRequest)
		return
	}

	doc, _ := h.service.GetDocument(ctx, docID)
	var fileType documentsdomain.FileType
	var galleryID string
	if doc != nil {
		fileType = doc.FileType
		galleryID = doc.GalleryID
	}

	if err := h.service.DeleteDocument(ctx, docID); err != nil {
		slog.ErrorContext(ctx, "delete document", "id", docID, "error", err)
		http.Error(w, "impossible de supprimer le document", http.StatusInternalServerError)
		return
	}

	redirectURL := "/documents/images"
	if fileType == documentsdomain.FileTypePDF {
		redirectURL = "/documents/pdf"
	} else if galleryID != "" {
		redirectURL = fmt.Sprintf("/galleries/%s", galleryID)
	}

	if isHTMXRequest(r) {
		w.Header().Set("HX-Redirect", redirectURL)
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

// PickerFragment renvoie la modal de sélection d'image réutilisable.
func (h *DocumentHandler) PickerFragment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	images, err := h.service.ListDocuments(ctx, string(documentsdomain.FileTypeImage))
	if err != nil {
		http.Error(w, "impossible de charger les images", http.StatusInternalServerError)
		return
	}

	galleries, _ := h.service.ListGalleries(ctx)

	targetInputID := r.URL.Query().Get("target_input")
	data := pageData{
		Documents:     images,
		Galleries:     galleries,
		TargetInputID: targetInputID,
	}

	if err := h.renderer.Render(w, "image-picker", data); err != nil {
		slog.ErrorContext(ctx, "render image-picker fragment", "error", err)
		http.Error(w, "erreur de rendu", http.StatusInternalServerError)
	}
}

func isHTMXRequest(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func extractID(r *http.Request, key string) string {
	if val := r.PathValue(key); val != "" {
		return val
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	for i, p := range parts {
		if (p == "documents" || p == "galleries" || p == "raw") && i+1 < len(parts) {
			val := parts[i+1]
			if val != "pdf" && val != "images" && val != "upload" && val != "picker" && val != "raw" && val != "galleries" {
				return val
			}
		}
	}
	// Fallback check UUID or last segment
	for _, p := range parts {
		if len(p) >= 32 {
			return p
		}
	}
	if len(parts) >= 2 {
		return parts[len(parts)-1]
	}
	return ""
}
