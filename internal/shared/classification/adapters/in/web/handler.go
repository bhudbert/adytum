package web

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	classificationapp "adytum/internal/shared/classification/application"
	classificationdomain "adytum/internal/shared/classification/domain"
	"adytum/internal/view"
)

type pageData struct {
	Title              string
	Page               string
	MetadataTypes      []classificationdomain.MetadataType
	MetadataCategories []classificationdomain.MetadataCategory
	MetadataTags       []classificationdomain.MetadataTag
	MetadataType       classificationdomain.MetadataType
	MetadataCategory   classificationdomain.MetadataCategory
	MetadataTag        classificationdomain.MetadataTag
}

type Handler struct {
	metadataTypes      *classificationapp.MetadataTypeService
	metadataCategories *classificationapp.MetadataCategoryService
	metadataTags       *classificationapp.MetadataTagService
	renderer           *view.Renderer
}

func NewHandler(
	metadataTypes *classificationapp.MetadataTypeService,
	metadataCategories *classificationapp.MetadataCategoryService,
	metadataTags *classificationapp.MetadataTagService,
	renderer *view.Renderer,
) *Handler {
	return &Handler{
		metadataTypes:      metadataTypes,
		metadataCategories: metadataCategories,
		metadataTags:       metadataTags,
		renderer:           renderer,
	}
}

func (h *Handler) MetadataTypesPage(w http.ResponseWriter, r *http.Request) {
	types, err := h.metadataTypes.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "metadataTypesPage: list metadata types", "error", err)
		http.Error(w, "unable to load metadata types", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-types", MetadataTypes: types}); err != nil {
		slog.ErrorContext(r.Context(), "metadataTypesPage: render", "error", err)
		http.Error(w, "unable to render metadata types page", http.StatusInternalServerError)
	}
}

func (h *Handler) MetadataTypeNewPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-types-new"}); err != nil {
		slog.ErrorContext(r.Context(), "metadataTypeNewPage: render", "error", err)
		http.Error(w, "unable to render metadata type form", http.StatusInternalServerError)
	}
}

func (h *Handler) MetadataTypeEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid metadata type identifier", http.StatusBadRequest)
		return
	}
	item, err := h.metadataTypes.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load metadata type", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-types-edit", MetadataType: item}); err != nil {
		http.Error(w, "unable to render metadata type form", http.StatusInternalServerError)
	}
}

func (h *Handler) CreateMetadataType(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "createMetadataType: parse form", "error", err)
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	_, err := h.metadataTypes.Create(r.Context(), classificationdomain.MetadataType{
		Name:                  r.FormValue("name"),
		Description:           r.FormValue("description"),
		ApplicableEntityTypes: r.FormValue("applicable_entity_types"),
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "createMetadataType: create", "error", err)
		http.Error(w, "unable to create metadata type", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/metadata/types", http.StatusSeeOther)
}

func (h *Handler) UpdateMetadataType(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid metadata type identifier", http.StatusBadRequest)
		return
	}
	input := classificationdomain.MetadataType{ID: id}
	if isJSONRequest(r) {
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "invalid json payload", http.StatusBadRequest)
			return
		}
		input.ID = id
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form payload", http.StatusBadRequest)
			return
		}
		input.Name = r.FormValue("name")
		input.Description = r.FormValue("description")
		input.ApplicableEntityTypes = r.FormValue("applicable_entity_types")
	}
	updated, err := h.metadataTypes.Update(r.Context(), input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to update metadata type", http.StatusInternalServerError)
		return
	}
	if r.Method == http.MethodPut || isJSONRequest(r) {
		writeJSON(w, http.StatusOK, updated)
		return
	}
	http.Redirect(w, r, "/metadata/types", http.StatusSeeOther)
}

func (h *Handler) DeleteMetadataType(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		slog.WarnContext(r.Context(), "deleteMetadataType: parse id", "raw", r.PathValue("id"), "error", err)
		http.Error(w, "invalid metadata type identifier", http.StatusBadRequest)
		return
	}

	if err := h.metadataTypes.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "deleteMetadataType: delete", "id", id, "error", err)
		http.Error(w, "unable to delete metadata type", http.StatusInternalServerError)
		return
	}

	h.renderMetadataTypeList(w, r)
}

func (h *Handler) MetadataCategoriesPage(w http.ResponseWriter, r *http.Request) {
	categories, err := h.metadataCategories.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "metadataCategoriesPage: list metadata categories", "error", err)
		http.Error(w, "unable to load metadata categories", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-categories", MetadataCategories: categories}); err != nil {
		slog.ErrorContext(r.Context(), "metadataCategoriesPage: render", "error", err)
		http.Error(w, "unable to render metadata categories page", http.StatusInternalServerError)
	}
}

func (h *Handler) MetadataCategoryNewPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-categories-new"}); err != nil {
		slog.ErrorContext(r.Context(), "metadataCategoryNewPage: render", "error", err)
		http.Error(w, "unable to render metadata category form", http.StatusInternalServerError)
	}
}

func (h *Handler) MetadataCategoryEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid metadata category identifier", http.StatusBadRequest)
		return
	}
	item, err := h.metadataCategories.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load metadata category", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-categories-edit", MetadataCategory: item}); err != nil {
		http.Error(w, "unable to render metadata category form", http.StatusInternalServerError)
	}
}

func (h *Handler) CreateMetadataCategory(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "createMetadataCategory: parse form", "error", err)
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	_, err := h.metadataCategories.Create(r.Context(), classificationdomain.MetadataCategory{
		Name:                  r.FormValue("name"),
		Description:           r.FormValue("description"),
		ApplicableEntityTypes: r.FormValue("applicable_entity_types"),
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "createMetadataCategory: create", "error", err)
		http.Error(w, "unable to create metadata category", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/metadata/categories", http.StatusSeeOther)
}

func (h *Handler) UpdateMetadataCategory(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid metadata category identifier", http.StatusBadRequest)
		return
	}
	input := classificationdomain.MetadataCategory{ID: id}
	if isJSONRequest(r) {
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "invalid json payload", http.StatusBadRequest)
			return
		}
		input.ID = id
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form payload", http.StatusBadRequest)
			return
		}
		input.Name = r.FormValue("name")
		input.Description = r.FormValue("description")
		input.ApplicableEntityTypes = r.FormValue("applicable_entity_types")
	}
	updated, err := h.metadataCategories.Update(r.Context(), input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to update metadata category", http.StatusInternalServerError)
		return
	}
	if r.Method == http.MethodPut || isJSONRequest(r) {
		writeJSON(w, http.StatusOK, updated)
		return
	}
	http.Redirect(w, r, "/metadata/categories", http.StatusSeeOther)
}

func (h *Handler) DeleteMetadataCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		slog.WarnContext(r.Context(), "deleteMetadataCategory: parse id", "raw", r.PathValue("id"), "error", err)
		http.Error(w, "invalid metadata category identifier", http.StatusBadRequest)
		return
	}

	if err := h.metadataCategories.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "deleteMetadataCategory: delete", "id", id, "error", err)
		http.Error(w, "unable to delete metadata category", http.StatusInternalServerError)
		return
	}

	h.renderMetadataCategoryList(w, r)
}

func (h *Handler) MetadataTagsPage(w http.ResponseWriter, r *http.Request) {
	tags, err := h.metadataTags.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "metadataTagsPage: list metadata tags", "error", err)
		http.Error(w, "unable to load metadata tags", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-tags", MetadataTags: tags}); err != nil {
		slog.ErrorContext(r.Context(), "metadataTagsPage: render", "error", err)
		http.Error(w, "unable to render metadata tags page", http.StatusInternalServerError)
	}
}

func (h *Handler) MetadataTagNewPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-tags-new"}); err != nil {
		slog.ErrorContext(r.Context(), "metadataTagNewPage: render", "error", err)
		http.Error(w, "unable to render metadata tag form", http.StatusInternalServerError)
	}
}

func (h *Handler) MetadataTagEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid metadata tag identifier", http.StatusBadRequest)
		return
	}
	item, err := h.metadataTags.FindByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load metadata tag", http.StatusInternalServerError)
		return
	}
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-tags-edit", MetadataTag: item}); err != nil {
		http.Error(w, "unable to render metadata tag form", http.StatusInternalServerError)
	}
}

func (h *Handler) CreateMetadataTag(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "createMetadataTag: parse form", "error", err)
		http.Error(w, "invalid form payload", http.StatusBadRequest)
		return
	}

	_, err := h.metadataTags.Create(r.Context(), classificationdomain.MetadataTag{
		Name:                  r.FormValue("name"),
		Description:           r.FormValue("description"),
		ApplicableEntityTypes: r.FormValue("applicable_entity_types"),
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "createMetadataTag: create", "error", err)
		http.Error(w, "unable to create metadata tag", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/metadata/tags", http.StatusSeeOther)
}

func (h *Handler) UpdateMetadataTag(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid metadata tag identifier", http.StatusBadRequest)
		return
	}
	input := classificationdomain.MetadataTag{ID: id}
	if isJSONRequest(r) {
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "invalid json payload", http.StatusBadRequest)
			return
		}
		input.ID = id
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form payload", http.StatusBadRequest)
			return
		}
		input.Name = r.FormValue("name")
		input.Description = r.FormValue("description")
		input.ApplicableEntityTypes = r.FormValue("applicable_entity_types")
	}
	updated, err := h.metadataTags.Update(r.Context(), input)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to update metadata tag", http.StatusInternalServerError)
		return
	}
	if r.Method == http.MethodPut || isJSONRequest(r) {
		writeJSON(w, http.StatusOK, updated)
		return
	}
	http.Redirect(w, r, "/metadata/tags", http.StatusSeeOther)
}

func (h *Handler) DeleteMetadataTag(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		slog.WarnContext(r.Context(), "deleteMetadataTag: parse id", "raw", r.PathValue("id"), "error", err)
		http.Error(w, "invalid metadata tag identifier", http.StatusBadRequest)
		return
	}

	if err := h.metadataTags.Delete(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "deleteMetadataTag: delete", "id", id, "error", err)
		http.Error(w, "unable to delete metadata tag", http.StatusInternalServerError)
		return
	}

	h.renderMetadataTagList(w, r)
}

func (h *Handler) renderMetadataTypeList(w http.ResponseWriter, r *http.Request) {
	types, err := h.metadataTypes.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "renderMetadataTypeList: list", "error", err)
		http.Error(w, "unable to load metadata types", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "metadata-type-list", pageData{Title: "Adytum", Page: "metadata-types", MetadataTypes: types}); err != nil {
			slog.ErrorContext(r.Context(), "renderMetadataTypeList: render", "error", err)
			http.Error(w, "unable to render metadata type list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/metadata/types", http.StatusSeeOther)
}

func (h *Handler) renderMetadataCategoryList(w http.ResponseWriter, r *http.Request) {
	categories, err := h.metadataCategories.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "renderMetadataCategoryList: list", "error", err)
		http.Error(w, "unable to load metadata categories", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "metadata-category-list", pageData{Title: "Adytum", Page: "metadata-categories", MetadataCategories: categories}); err != nil {
			slog.ErrorContext(r.Context(), "renderMetadataCategoryList: render", "error", err)
			http.Error(w, "unable to render metadata category list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/metadata/categories", http.StatusSeeOther)
}

func (h *Handler) renderMetadataTagList(w http.ResponseWriter, r *http.Request) {
	tags, err := h.metadataTags.List(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "renderMetadataTagList: list", "error", err)
		http.Error(w, "unable to load metadata tags", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "metadata-tag-list", pageData{Title: "Adytum", Page: "metadata-tags", MetadataTags: tags}); err != nil {
			slog.ErrorContext(r.Context(), "renderMetadataTagList: render", "error", err)
			http.Error(w, "unable to render metadata tag list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/metadata/tags", http.StatusSeeOther)
}

func parsePathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func isJSONRequest(r *http.Request) bool {
	if strings.EqualFold(r.Header.Get("Content-Type"), "application/json") {
		return true
	}
	if strings.Contains(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		return true
	}
	return strings.Contains(strings.ToLower(r.Header.Get("Accept")), "application/json")
}

func isHTMXRequest(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
