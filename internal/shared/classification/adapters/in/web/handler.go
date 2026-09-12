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
	EligibleParentCategories []classificationdomain.MetadataCategory
	EligibleParentTypes      []classificationdomain.MetadataType
	SelectedParentID         int64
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
	populateTypeParentNames(types)
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-types", MetadataTypes: types}); err != nil {
		slog.ErrorContext(r.Context(), "metadataTypesPage: render", "error", err)
		http.Error(w, "unable to render metadata types page", http.StatusInternalServerError)
	}
}

func (h *Handler) MetadataTypeNewPage(w http.ResponseWriter, r *http.Request) {
	parents, err := h.metadataTypes.ListEligibleParents(r.Context(), 0, "tasks,projects")
	if err != nil {
		slog.ErrorContext(r.Context(), "metadataTypeNewPage: list eligible parents", "error", err)
	}
	if err := h.renderer.Render(w, "home", pageData{
		Title:               "Adytum",
		Page:                "metadata-types-new",
		EligibleParentTypes: parents,
	}); err != nil {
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
	parents, err := h.metadataTypes.ListEligibleParents(r.Context(), item.ID, item.ApplicableEntityTypes)
	if err != nil {
		slog.ErrorContext(r.Context(), "metadataTypeEditPage: list eligible parents", "error", err)
	}
	if err := h.renderer.Render(w, "home", pageData{
		Title:               "Adytum",
		Page:                "metadata-types-edit",
		MetadataType:        item,
		EligibleParentTypes: parents,
		SelectedParentID:    item.ParentIDInt64(),
	}); err != nil {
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

	entityTypes := parseApplicableEntityTypes(r)
	var parentID *string
	if val := strings.TrimSpace(r.FormValue("parent_id")); val != "" && val != "0" {
		pID, err := strconv.ParseInt(val, 10, 64)
		if err != nil || pID <= 0 {
			http.Error(w, "identifiant du parent invalide", http.StatusBadRequest)
			return
		}
		eligible, err := h.metadataTypes.ListEligibleParents(r.Context(), 0, entityTypes)
		if err != nil {
			http.Error(w, "erreur lors de la validation du type parent", http.StatusInternalServerError)
			return
		}
		isEligible := false
		for _, el := range eligible {
			if el.ID == pID {
				isEligible = true
				break
			}
		}
		if !isEligible {
			http.Error(w, "le type parent sélectionné n'est pas compatible avec les entités de cet élément", http.StatusUnprocessableEntity)
			return
		}
		parentID = &val
	}
	_, err := h.metadataTypes.Create(r.Context(), classificationdomain.MetadataType{
		Name:                  r.FormValue("name"),
		Description:           r.FormValue("description"),
		ApplicableEntityTypes: entityTypes,
		ParentID:              parentID,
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
		if val := strings.TrimSpace(r.FormValue("parent_id")); val != "" && val != "0" {
			req.ParentID = &val
		} else if r.Form.Has("parent_id") {
			req.ParentID = nil
		}
	}

	if req.ParentID != nil && *req.ParentID != "" {
		pID, err := strconv.ParseInt(*req.ParentID, 10, 64)
		if err != nil || pID <= 0 {
			http.Error(w, "identifiant du parent invalide", http.StatusBadRequest)
			return
		}
		eligible, err := h.metadataTypes.ListEligibleParents(r.Context(), id, req.ApplicableEntityTypes)
		if err != nil {
			http.Error(w, "erreur lors de la validation du type parent", http.StatusInternalServerError)
			return
		}
		isEligible := false
		for _, el := range eligible {
			if el.ID == pID {
				isEligible = true
				break
			}
		}
		if !isEligible {
			http.Error(w, "le type parent sélectionné n'est pas éligible (incompatible ou boucle cyclique)", http.StatusUnprocessableEntity)
			return
		}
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
	populateCategoryParentNames(categories)
	if err := h.renderer.Render(w, "home", pageData{Title: "Adytum", Page: "metadata-categories", MetadataCategories: categories}); err != nil {
		slog.ErrorContext(r.Context(), "metadataCategoriesPage: render", "error", err)
		http.Error(w, "unable to render metadata categories page", http.StatusInternalServerError)
	}
}

func (h *Handler) MetadataCategoryNewPage(w http.ResponseWriter, r *http.Request) {
	parents, err := h.metadataCategories.ListEligibleParents(r.Context(), 0, "tasks,projects")
	if err != nil {
		slog.ErrorContext(r.Context(), "metadataCategoryNewPage: list eligible parents", "error", err)
	}
	if err := h.renderer.Render(w, "home", pageData{
		Title:                    "Adytum",
		Page:                     "metadata-categories-new",
		EligibleParentCategories: parents,
	}); err != nil {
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

	parents, err := h.metadataCategories.ListEligibleParents(r.Context(), item.ID, item.ApplicableEntityTypes)
	if err != nil {
		slog.ErrorContext(r.Context(), "metadataCategoryEditPage: list eligible parents", "error", err)
	}

	if err := h.renderer.Render(w, "home", pageData{
		Title:                    "Adytum",
		Page:                     "metadata-categories-edit",
		MetadataCategory:         item,
		CategoryFieldDefinitions: fieldDefs,
		EligibleParentCategories: parents,
		SelectedParentID:         item.ParentIDInt64(),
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

	entityTypes := parseApplicableEntityTypes(r)
	var parentID *string
	if val := strings.TrimSpace(r.FormValue("parent_id")); val != "" && val != "0" {
		pID, err := strconv.ParseInt(val, 10, 64)
		if err != nil || pID <= 0 {
			http.Error(w, "identifiant du parent invalide", http.StatusBadRequest)
			return
		}
		eligible, err := h.metadataCategories.ListEligibleParents(r.Context(), 0, entityTypes)
		if err != nil {
			http.Error(w, "erreur lors de la validation de la catégorie parente", http.StatusInternalServerError)
			return
		}
		isEligible := false
		for _, el := range eligible {
			if el.ID == pID {
				isEligible = true
				break
			}
		}
		if !isEligible {
			http.Error(w, "la catégorie parente sélectionnée n'est pas compatible avec les entités de cet élément", http.StatusUnprocessableEntity)
			return
		}
		parentID = &val
	}
	_, err := h.metadataCategories.Create(r.Context(), classificationdomain.MetadataCategory{
		Name:                  r.FormValue("name"),
		Description:           r.FormValue("description"),
		ApplicableEntityTypes: entityTypes,
		ParentID:              parentID,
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
		if val := strings.TrimSpace(r.FormValue("parent_id")); val != "" && val != "0" {
			req.ParentID = &val
		} else if r.Form.Has("parent_id") {
			req.ParentID = nil
		}
	}

	if req.ParentID != nil && *req.ParentID != "" {
		pID, err := strconv.ParseInt(*req.ParentID, 10, 64)
		if err != nil || pID <= 0 {
			http.Error(w, "identifiant du parent invalide", http.StatusBadRequest)
			return
		}
		eligible, err := h.metadataCategories.ListEligibleParents(r.Context(), id, req.ApplicableEntityTypes)
		if err != nil {
			http.Error(w, "erreur lors de la validation de la catégorie parente", http.StatusInternalServerError)
			return
		}
		isEligible := false
		for _, el := range eligible {
			if el.ID == pID {
				isEligible = true
				break
			}
		}
		if !isEligible {
			http.Error(w, "la catégorie parente sélectionnée n'est pas éligible (incompatible ou boucle cyclique)", http.StatusUnprocessableEntity)
			return
		}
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
	populateTypeParentNames(types)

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
	populateCategoryParentNames(categories)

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

// --- Cascading Dropdowns (Chain Select) ---

type ChainOption struct {
	ID       string
	Name     string
	Selected bool
}

type ChainLevel struct {
	Index       int
	Placeholder string
	ParentValue string
	Options     []ChainOption
}

type ChainSelectData struct {
	ContainerID string
	InputName   string
	Endpoint    string
	EntityType  string
	SelectedID  string
	Levels      []ChainLevel
}

func (h *Handler) CategoryChain(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "CategoryChain: parse form", "error", err)
	}

	inputName := strings.TrimSpace(r.FormValue("name"))
	if inputName == "" {
		inputName = "category_id"
	}

	selectedID := strings.TrimSpace(r.FormValue("selected_id"))
	if selectedID == "" {
		selectedID = strings.TrimSpace(r.FormValue("chain_selected_id"))
	}
	if selectedID == "" {
		selectedID = strings.TrimSpace(r.FormValue(inputName))
	}
	if selectedID == "" {
		selectedID = strings.TrimSpace(r.FormValue("parent_id"))
	}

	entityType := strings.TrimSpace(r.FormValue("entity_type"))
	containerID := strings.TrimSpace(r.FormValue("container_id"))
	if containerID == "" {
		containerID = inputName + "-chain-container"
	}

	var chain []classificationdomain.MetadataCategory
	if selectedID != "" {
		if id, err := strconv.ParseInt(selectedID, 10, 64); err == nil && id > 0 {
			if node, err := h.metadataCategories.FindByID(r.Context(), id); err == nil {
				chain = append(chain, node)
				visited := map[int64]bool{node.ID: true}
				current := node
				for current.ParentID != nil && *current.ParentID != "" {
					pID, err := strconv.ParseInt(*current.ParentID, 10, 64)
					if err != nil || pID <= 0 || visited[pID] {
						break
					}
					parent, err := h.metadataCategories.FindByID(r.Context(), pID)
					if err != nil {
						break
					}
					visited[pID] = true
					chain = append([]classificationdomain.MetadataCategory{parent}, chain...)
					current = parent
				}
			}
		}
	}

	var levels []ChainLevel
	if len(chain) == 0 {
		roots, err := h.metadataCategories.ListChildren(r.Context(), nil, entityType)
		if err != nil {
			slog.ErrorContext(r.Context(), "CategoryChain: list roots", "error", err)
		}
		opts := make([]ChainOption, len(roots))
		for i, c := range roots {
			opts[i] = ChainOption{
				ID:       strconv.FormatInt(c.ID, 10),
				Name:     c.Name,
				Selected: false,
			}
		}
		levels = append(levels, ChainLevel{
			Index:       0,
			Placeholder: "-- Sélectionner une catégorie --",
			ParentValue: "",
			Options:     opts,
		})
		selectedID = ""
	} else {
		for idx, item := range chain {
			var parentIDArg *string
			parentVal := ""
			placeholder := "-- Sélectionner une catégorie --"
			if idx > 0 {
				pIDStr := strconv.FormatInt(chain[idx-1].ID, 10)
				parentIDArg = &pIDStr
				parentVal = pIDStr
				placeholder = "-- Sélectionner une sous-catégorie --"
			}
			siblings, err := h.metadataCategories.ListChildren(r.Context(), parentIDArg, entityType)
			if err != nil {
				slog.ErrorContext(r.Context(), "CategoryChain: list siblings", "error", err)
			}
			opts := make([]ChainOption, len(siblings))
			for i, s := range siblings {
				opts[i] = ChainOption{
					ID:       strconv.FormatInt(s.ID, 10),
					Name:     s.Name,
					Selected: s.ID == item.ID,
				}
			}
			levels = append(levels, ChainLevel{
				Index:       idx,
				Placeholder: placeholder,
				ParentValue: parentVal,
				Options:     opts,
			})
		}

		leaf := chain[len(chain)-1]
		leafIDStr := strconv.FormatInt(leaf.ID, 10)
		children, err := h.metadataCategories.ListChildren(r.Context(), &leafIDStr, entityType)
		if err != nil {
			slog.ErrorContext(r.Context(), "CategoryChain: list leaf children", "error", err)
		}
		if len(children) > 0 {
			opts := make([]ChainOption, len(children))
			for i, ch := range children {
				opts[i] = ChainOption{
					ID:       strconv.FormatInt(ch.ID, 10),
					Name:     ch.Name,
					Selected: false,
				}
			}
			levels = append(levels, ChainLevel{
				Index:       len(levels),
				Placeholder: "-- Sélectionner une sous-catégorie --",
				ParentValue: leafIDStr,
				Options:     opts,
			})
		}
		selectedID = leafIDStr
	}

	data := ChainSelectData{
		ContainerID: containerID,
		InputName:   inputName,
		Endpoint:    "/classification/categories/chain",
		EntityType:  entityType,
		SelectedID:  selectedID,
		Levels:      levels,
	}

	if err := h.renderer.Render(w, "classification-chain-select", data); err != nil {
		slog.ErrorContext(r.Context(), "CategoryChain: render template", "error", err)
		http.Error(w, "unable to render category chain", http.StatusInternalServerError)
	}
}

func (h *Handler) TypeChain(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "TypeChain: parse form", "error", err)
	}

	inputName := strings.TrimSpace(r.FormValue("name"))
	if inputName == "" {
		inputName = "type_id"
	}

	selectedID := strings.TrimSpace(r.FormValue("selected_id"))
	if selectedID == "" {
		selectedID = strings.TrimSpace(r.FormValue("chain_selected_id"))
	}
	if selectedID == "" {
		selectedID = strings.TrimSpace(r.FormValue(inputName))
	}
	if selectedID == "" {
		selectedID = strings.TrimSpace(r.FormValue("parent_id"))
	}

	entityType := strings.TrimSpace(r.FormValue("entity_type"))
	containerID := strings.TrimSpace(r.FormValue("container_id"))
	if containerID == "" {
		containerID = inputName + "-chain-container"
	}

	var chain []classificationdomain.MetadataType
	if selectedID != "" {
		if id, err := strconv.ParseInt(selectedID, 10, 64); err == nil && id > 0 {
			if node, err := h.metadataTypes.FindByID(r.Context(), id); err == nil {
				chain = append(chain, node)
				visited := map[int64]bool{node.ID: true}
				current := node
				for current.ParentID != nil && *current.ParentID != "" {
					pID, err := strconv.ParseInt(*current.ParentID, 10, 64)
					if err != nil || pID <= 0 || visited[pID] {
						break
					}
					parent, err := h.metadataTypes.FindByID(r.Context(), pID)
					if err != nil {
						break
					}
					visited[pID] = true
					chain = append([]classificationdomain.MetadataType{parent}, chain...)
					current = parent
				}
			}
		}
	}

	var levels []ChainLevel
	if len(chain) == 0 {
		roots, err := h.metadataTypes.ListChildren(r.Context(), nil, entityType)
		if err != nil {
			slog.ErrorContext(r.Context(), "TypeChain: list roots", "error", err)
		}
		opts := make([]ChainOption, len(roots))
		for i, c := range roots {
			opts[i] = ChainOption{
				ID:       strconv.FormatInt(c.ID, 10),
				Name:     c.Name,
				Selected: false,
			}
		}
		levels = append(levels, ChainLevel{
			Index:       0,
			Placeholder: "-- Sélectionner un type --",
			ParentValue: "",
			Options:     opts,
		})
		selectedID = ""
	} else {
		for idx, item := range chain {
			var parentIDArg *string
			parentVal := ""
			placeholder := "-- Sélectionner un type --"
			if idx > 0 {
				pIDStr := strconv.FormatInt(chain[idx-1].ID, 10)
				parentIDArg = &pIDStr
				parentVal = pIDStr
				placeholder = "-- Sélectionner un sous-type --"
			}
			siblings, err := h.metadataTypes.ListChildren(r.Context(), parentIDArg, entityType)
			if err != nil {
				slog.ErrorContext(r.Context(), "TypeChain: list siblings", "error", err)
			}
			opts := make([]ChainOption, len(siblings))
			for i, s := range siblings {
				opts[i] = ChainOption{
					ID:       strconv.FormatInt(s.ID, 10),
					Name:     s.Name,
					Selected: s.ID == item.ID,
				}
			}
			levels = append(levels, ChainLevel{
				Index:       idx,
				Placeholder: placeholder,
				ParentValue: parentVal,
				Options:     opts,
			})
		}

		leaf := chain[len(chain)-1]
		leafIDStr := strconv.FormatInt(leaf.ID, 10)
		children, err := h.metadataTypes.ListChildren(r.Context(), &leafIDStr, entityType)
		if err != nil {
			slog.ErrorContext(r.Context(), "TypeChain: list leaf children", "error", err)
		}
		if len(children) > 0 {
			opts := make([]ChainOption, len(children))
			for i, ch := range children {
				opts[i] = ChainOption{
					ID:       strconv.FormatInt(ch.ID, 10),
					Name:     ch.Name,
					Selected: false,
				}
			}
			levels = append(levels, ChainLevel{
				Index:       len(levels),
				Placeholder: "-- Sélectionner un sous-type --",
				ParentValue: leafIDStr,
				Options:     opts,
			})
		}
		selectedID = leafIDStr
	}

	data := ChainSelectData{
		ContainerID: containerID,
		InputName:   inputName,
		Endpoint:    "/classification/types/chain",
		EntityType:  entityType,
		SelectedID:  selectedID,
		Levels:      levels,
	}

	if err := h.renderer.Render(w, "classification-chain-select", data); err != nil {
		slog.ErrorContext(r.Context(), "TypeChain: render template", "error", err)
		http.Error(w, "unable to render type chain", http.StatusInternalServerError)
	}
}

func populateTypeParentNames(types []classificationdomain.MetadataType) {
	typeMap := make(map[int64]string, len(types))
	for _, t := range types {
		typeMap[t.ID] = t.Name
	}
	for i := range types {
		if types[i].ParentID != nil {
			types[i].ParentName = typeMap[types[i].ParentIDInt64()]
		}
	}
}

func populateCategoryParentNames(categories []classificationdomain.MetadataCategory) {
	catMap := make(map[int64]string, len(categories))
	for _, c := range categories {
		catMap[c.ID] = c.Name
	}
	for i := range categories {
		if categories[i].ParentID != nil {
			categories[i].ParentName = catMap[categories[i].ParentIDInt64()]
		}
	}
}

func (h *Handler) CategoryEligibleParents(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "CategoryEligibleParents: parse form", "error", err)
	}
	var currentID int64
	if cidStr := strings.TrimSpace(r.FormValue("current_id")); cidStr != "" {
		currentID, _ = strconv.ParseInt(cidStr, 10, 64)
	}
	entityTypes := parseApplicableEntityTypes(r)
	parents, err := h.metadataCategories.ListEligibleParents(r.Context(), currentID, entityTypes)
	if err != nil {
		slog.ErrorContext(r.Context(), "CategoryEligibleParents: list eligible parents", "error", err)
		http.Error(w, "unable to load eligible parent categories", http.StatusInternalServerError)
		return
	}
	var selectedParentID int64
	if pidStr := strings.TrimSpace(r.FormValue("parent_id")); pidStr != "" {
		selectedParentID, _ = strconv.ParseInt(pidStr, 10, 64)
	}
	hasSelected := false
	for _, p := range parents {
		if p.ID == selectedParentID {
			hasSelected = true
			break
		}
	}
	if !hasSelected {
		selectedParentID = 0
	}

	data := pageData{
		EligibleParentCategories: parents,
		SelectedParentID:         selectedParentID,
	}
	if err := h.renderer.Render(w, "category-parent-select", data); err != nil {
		slog.ErrorContext(r.Context(), "CategoryEligibleParents: render", "error", err)
		http.Error(w, "unable to render category parent select", http.StatusInternalServerError)
	}
}

func (h *Handler) TypeEligibleParents(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.WarnContext(r.Context(), "TypeEligibleParents: parse form", "error", err)
	}
	var currentID int64
	if cidStr := strings.TrimSpace(r.FormValue("current_id")); cidStr != "" {
		currentID, _ = strconv.ParseInt(cidStr, 10, 64)
	}
	entityTypes := parseApplicableEntityTypes(r)
	parents, err := h.metadataTypes.ListEligibleParents(r.Context(), currentID, entityTypes)
	if err != nil {
		slog.ErrorContext(r.Context(), "TypeEligibleParents: list eligible parents", "error", err)
		http.Error(w, "unable to load eligible parent types", http.StatusInternalServerError)
		return
	}
	var selectedParentID int64
	if pidStr := strings.TrimSpace(r.FormValue("parent_id")); pidStr != "" {
		selectedParentID, _ = strconv.ParseInt(pidStr, 10, 64)
	}
	hasSelected := false
	for _, p := range parents {
		if p.ID == selectedParentID {
			hasSelected = true
			break
		}
	}
	if !hasSelected {
		selectedParentID = 0
	}

	data := pageData{
		EligibleParentTypes: parents,
		SelectedParentID:    selectedParentID,
	}
	if err := h.renderer.Render(w, "type-parent-select", data); err != nil {
		slog.ErrorContext(r.Context(), "TypeEligibleParents: render", "error", err)
		http.Error(w, "unable to render type parent select", http.StatusInternalServerError)
	}
}


