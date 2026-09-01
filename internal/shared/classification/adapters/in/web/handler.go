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
	Title                    string
	Page                     string
	MetadataTypes            []classificationdomain.MetadataType
	MetadataCategories       []classificationdomain.MetadataCategory
	MetadataTags             []classificationdomain.MetadataTag
	MetadataType             classificationdomain.MetadataType
	MetadataCategory         classificationdomain.MetadataCategory
	MetadataTag              classificationdomain.MetadataTag
	CategoryFieldDefinitions []classificationdomain.FieldDefinition
	CategoryFieldDefinition  classificationdomain.FieldDefinition
}

type Handler struct {
	metadataTypes      *classificationapp.MetadataTypeService
	metadataCategories *classificationapp.MetadataCategoryService
	metadataTags       *classificationapp.MetadataTagService
	categoryFields     *classificationapp.CategoryFieldService
	renderer           *view.Renderer
}

func NewHandler(
	metadataTypes *classificationapp.MetadataTypeService,
	metadataCategories *classificationapp.MetadataCategoryService,
	metadataTags *classificationapp.MetadataTagService,
	categoryFields *classificationapp.CategoryFieldService,
	renderer *view.Renderer,
) *Handler {
	return &Handler{
		metadataTypes:      metadataTypes,
		metadataCategories: metadataCategories,
		metadataTags:       metadataTags,
		categoryFields:     categoryFields,
		renderer:           renderer,
	}
}

// --- Metadata Types ---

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
		slog.ErrorContext(r.Context(), "metadataTypeEditPage: render", "error", err)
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
		ApplicableEntityTypes: parseApplicableEntityTypes(r),
	})
	if err != nil {
		slog.WarnContext(r.Context(), "createMetadataType: create", "error", err)
		http.Error(w, "unable to create metadata type: "+err.Error(), http.StatusUnprocessableEntity)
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

	var req classificationdomain.MetadataType
	if isJSONRequest(r) {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON payload", http.StatusBadRequest)
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form payload", http.StatusBadRequest)
			return
		}
		req.Name = r.FormValue("name")
		req.Description = r.FormValue("description")
		req.ApplicableEntityTypes = parseApplicableEntityTypes(r)
	}

	req.ID = id
	item, err := h.metadataTypes.Update(r.Context(), req)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.WarnContext(r.Context(), "updateMetadataType: update", "error", err)
		http.Error(w, "unable to update metadata type: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}

	if isJSONRequest(r) {
		writeJSON(w, http.StatusOK, item)
		return
	}

	http.Redirect(w, r, "/metadata/types", http.StatusSeeOther)
}

func (h *Handler) DeleteMetadataType(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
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

// --- Metadata Categories ---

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

	var fieldDefs []classificationdomain.FieldDefinition
	if h.categoryFields != nil {
		fieldDefs, _ = h.categoryFields.ListFieldsByCategory(r.Context(), id)
	}

	if err := h.renderer.Render(w, "home", pageData{
		Title:                    "Adytum",
		Page:                     "metadata-categories-edit",
		MetadataCategory:         item,
		CategoryFieldDefinitions: fieldDefs,
	}); err != nil {
		slog.ErrorContext(r.Context(), "metadataCategoryEditPage: render", "error", err)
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
		ApplicableEntityTypes: parseApplicableEntityTypes(r),
	})
	if err != nil {
		slog.WarnContext(r.Context(), "createMetadataCategory: create", "error", err)
		http.Error(w, "unable to create metadata category: "+err.Error(), http.StatusUnprocessableEntity)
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

	var req classificationdomain.MetadataCategory
	if isJSONRequest(r) {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON payload", http.StatusBadRequest)
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form payload", http.StatusBadRequest)
			return
		}
		req.Name = r.FormValue("name")
		req.Description = r.FormValue("description")
		req.ApplicableEntityTypes = parseApplicableEntityTypes(r)
	}

	req.ID = id
	item, err := h.metadataCategories.Update(r.Context(), req)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.WarnContext(r.Context(), "updateMetadataCategory: update", "error", err)
		http.Error(w, "unable to update metadata category: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}

	if isJSONRequest(r) {
		writeJSON(w, http.StatusOK, item)
		return
	}

	http.Redirect(w, r, "/metadata/categories", http.StatusSeeOther)
}

func (h *Handler) DeleteMetadataCategory(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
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

// --- Category Field Definitions (Gabarits par catégorie) ---

func (h *Handler) CategoryFieldsAdmin(w http.ResponseWriter, r *http.Request) {
	categoryID, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid category identifier", http.StatusBadRequest)
		return
	}

	category, err := h.metadataCategories.FindByID(r.Context(), categoryID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to load category", http.StatusInternalServerError)
		return
	}

	fields, err := h.categoryFields.ListFieldsByCategory(r.Context(), categoryID)
	if err != nil {
		slog.ErrorContext(r.Context(), "categoryFieldsAdmin: list fields", "error", err)
		http.Error(w, "unable to load category fields", http.StatusInternalServerError)
		return
	}

	data := pageData{
		Title:                    "Gabarits d'attributs - " + category.Name,
		Page:                     "category-fields-admin",
		MetadataCategory:         category,
		CategoryFieldDefinitions: fields,
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "category-fields-admin", data); err != nil {
			slog.ErrorContext(r.Context(), "categoryFieldsAdmin: render partial", "error", err)
			http.Error(w, "unable to render category fields", http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(r.Context(), "categoryFieldsAdmin: render page", "error", err)
		http.Error(w, "unable to render category fields admin page", http.StatusInternalServerError)
	}
}

func (h *Handler) CreateCategoryField(w http.ResponseWriter, r *http.Request) {
	categoryID, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid category identifier", http.StatusBadRequest)
		return
	}

	var fd classificationdomain.FieldDefinition
	if isJSONRequest(r) {
		if err := json.NewDecoder(r.Body).Decode(&fd); err != nil {
			http.Error(w, "invalid JSON payload", http.StatusBadRequest)
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form data", http.StatusBadRequest)
			return
		}
		fd.FieldKey = r.FormValue("field_key")
		fd.Label = r.FormValue("label")
		fd.FieldType = classificationdomain.FieldType(strings.ToUpper(r.FormValue("field_type")))
		fd.IsRequired = r.FormValue("is_required") == "true" || r.FormValue("is_required") == "on" || r.FormValue("is_required") == "1"
		order, _ := strconv.Atoi(r.FormValue("display_order"))
		fd.DisplayOrder = order

		// Options parsing from comma-separated string
		rawOptions := r.FormValue("options")
		if rawOptions != "" {
			parts := strings.Split(rawOptions, ",")
			for _, p := range parts {
				trimmed := strings.TrimSpace(p)
				if trimmed != "" {
					fd.Options = append(fd.Options, trimmed)
				}
			}
		}
	}
	fd.CategoryID = categoryID

	if err := h.categoryFields.CreateField(r.Context(), &fd); err != nil {
		slog.ErrorContext(r.Context(), "createCategoryField: create", "error", err)
		http.Error(w, "unable to create category field: "+err.Error(), http.StatusBadRequest)
		return
	}

	if isJSONRequest(r) {
		writeJSON(w, http.StatusCreated, fd)
		return
	}

	h.renderCategoryFieldsAdmin(w, r, categoryID)
}

func (h *Handler) DeleteCategoryField(w http.ResponseWriter, r *http.Request) {
	categoryID, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid category identifier", http.StatusBadRequest)
		return
	}

	fieldIDStr := r.PathValue("field_id")
	if fieldIDStr == "" {
		fieldIDStr = r.PathValue("fieldID")
	}
	fieldID, err := strconv.ParseInt(fieldIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid field identifier", http.StatusBadRequest)
		return
	}

	if err := h.categoryFields.DeleteField(r.Context(), fieldID); err != nil {
		slog.ErrorContext(r.Context(), "deleteCategoryField: delete", "error", err)
		http.Error(w, "unable to delete category field", http.StatusInternalServerError)
		return
	}

	if isJSONRequest(r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	h.renderCategoryFieldsAdmin(w, r, categoryID)
}

func (h *Handler) ReorderCategoryFields(w http.ResponseWriter, r *http.Request) {
	categoryID, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid category identifier", http.StatusBadRequest)
		return
	}

	var fieldIDs []int64
	if isJSONRequest(r) {
		var payload struct {
			FieldIDs []int64 `json:"field_ids"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "invalid JSON payload", http.StatusBadRequest)
			return
		}
		fieldIDs = payload.FieldIDs
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form data", http.StatusBadRequest)
			return
		}
		rawIDs := r.Form["field_id"]
		for _, idStr := range rawIDs {
			if id, err := strconv.ParseInt(idStr, 10, 64); err == nil {
				fieldIDs = append(fieldIDs, id)
			}
		}
	}

	if err := h.categoryFields.ReorderFields(r.Context(), categoryID, fieldIDs); err != nil {
		slog.ErrorContext(r.Context(), "reorderCategoryFields: reorder", "error", err)
		http.Error(w, "unable to reorder category fields", http.StatusInternalServerError)
		return
	}

	if isJSONRequest(r) {
		w.WriteHeader(http.StatusOK)
		return
	}

	h.renderCategoryFieldsAdmin(w, r, categoryID)
}

func (h *Handler) CategoryFormFields(w http.ResponseWriter, r *http.Request) {
	categoryID, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid category identifier", http.StatusBadRequest)
		return
	}

	fields, err := h.categoryFields.ListFieldsByCategory(r.Context(), categoryID)
	if err != nil {
		slog.ErrorContext(r.Context(), "categoryFormFields: list fields", "error", err)
		http.Error(w, "unable to load category fields", http.StatusInternalServerError)
		return
	}

	data := pageData{
		CategoryFieldDefinitions: fields,
	}

	if err := h.renderer.Render(w, "category-form-fields", data); err != nil {
		slog.ErrorContext(r.Context(), "categoryFormFields: render fragment", "error", err)
		http.Error(w, "unable to render category form fields", http.StatusInternalServerError)
	}
}

func (h *Handler) renderCategoryFieldsAdmin(w http.ResponseWriter, r *http.Request, categoryID int64) {
	if isHTMXRequest(r) {
		fields, err := h.categoryFields.ListFieldsByCategory(r.Context(), categoryID)
		if err != nil {
			http.Error(w, "unable to list category fields", http.StatusInternalServerError)
			return
		}
		category, _ := h.metadataCategories.FindByID(r.Context(), categoryID)
		data := pageData{
			MetadataCategory:         category,
			CategoryFieldDefinitions: fields,
		}
		if err := h.renderer.Render(w, "category-fields-admin", data); err != nil {
			slog.ErrorContext(r.Context(), "renderCategoryFieldsAdmin: render fragment", "error", err)
			http.Error(w, "unable to render category fields admin", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/admin/categories/"+strconv.FormatInt(categoryID, 10)+"/fields", http.StatusSeeOther)
}

// --- Metadata Tags ---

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
		slog.ErrorContext(r.Context(), "metadataTagEditPage: render", "error", err)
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
		ApplicableEntityTypes: parseApplicableEntityTypes(r),
	})
	if err != nil {
		slog.WarnContext(r.Context(), "createMetadataTag: create", "error", err)
		http.Error(w, "unable to create metadata tag: "+err.Error(), http.StatusUnprocessableEntity)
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

	var req classificationdomain.MetadataTag
	if isJSONRequest(r) {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON payload", http.StatusBadRequest)
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form payload", http.StatusBadRequest)
			return
		}
		req.Name = r.FormValue("name")
		req.Description = r.FormValue("description")
		req.ApplicableEntityTypes = parseApplicableEntityTypes(r)
	}

	req.ID = id
	item, err := h.metadataTags.Update(r.Context(), req)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		slog.WarnContext(r.Context(), "updateMetadataTag: update", "error", err)
		http.Error(w, "unable to update metadata tag: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}

	if isJSONRequest(r) {
		writeJSON(w, http.StatusOK, item)
		return
	}

	http.Redirect(w, r, "/metadata/tags", http.StatusSeeOther)
}

func (h *Handler) DeleteMetadataTag(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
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

func parseApplicableEntityTypes(r *http.Request) string {
	vals := r.Form["applicable_entity_types"]
	if len(vals) == 0 {
		return strings.TrimSpace(r.FormValue("applicable_entity_types"))
	}
	var cleaned []string
	for _, v := range vals {
		v = strings.TrimSpace(v)
		if v != "" {
			cleaned = append(cleaned, v)
		}
	}
	return strings.Join(cleaned, ",")
}

