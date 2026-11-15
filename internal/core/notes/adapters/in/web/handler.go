package web

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	documentsapp "adytum/internal/core/documents/application"
	documentsdomain "adytum/internal/core/documents/domain"
	knowledgeapp "adytum/internal/core/notes/application"
	knowledgedomain "adytum/internal/core/notes/domain"
	projectsapp "adytum/internal/core/projects/application"
	projectsdomain "adytum/internal/core/projects/domain"
	classificationapp "adytum/internal/shared/classification/application"
	classificationdomain "adytum/internal/shared/classification/domain"
	contactsapp "adytum/internal/shared/contacts/application"
	contactsdomain "adytum/internal/shared/contacts/domain"
	"adytum/internal/view"
)

type FieldWithValue struct {
	Definition knowledgedomain.CategoryFieldDefinition
	Value      string
}

type pageData struct {
	Title                    string
	Page                     string
	KnowledgeEntries         []knowledgedomain.KnowledgeEntry
	KnowledgeEntry           knowledgedomain.KnowledgeEntry
	KnowledgeProperties      []knowledgedomain.EntryPropertyValue
	KnowledgeLinks           []knowledgedomain.KnowledgeLink
	CategoryFieldDefinitions []knowledgedomain.CategoryFieldDefinition
	FieldsWithValues         []FieldWithValue
	CourseHierarchy          *knowledgedomain.CourseHierarchy
	CourseNavigation         knowledgedomain.CourseNavigation
	MarkdownHTML             template.HTML
	MetadataTypes            []classificationdomain.MetadataType
	MetadataCategories       []classificationdomain.MetadataCategory
	MetadataCategory         classificationdomain.MetadataCategory
	Persons                  []contactsdomain.Person
	Projects                 []projectsdomain.Project
	Tasks                    []projectsdomain.Task
	SelectedCategoryID       int64
	AudioAttachments         []documentsdomain.EntryAudioAttachment
	AvailableAudioTracks     []documentsdomain.AudioTrack
	ErrorMessage             string
}

type Handler struct {
	knowledge          *knowledgeapp.KnowledgeService
	metadataTypes      *classificationapp.MetadataTypeService
	metadataCategories *classificationapp.MetadataCategoryService
	persons            *contactsapp.PersonService
	projects           *projectsapp.ProjectService
	tasks              *projectsapp.TaskService
	audioService       *documentsapp.AudioService
	renderer           *view.Renderer
}

func NewHandler(
	knowledge *knowledgeapp.KnowledgeService,
	metadataTypes *classificationapp.MetadataTypeService,
	metadataCategories *classificationapp.MetadataCategoryService,
	persons *contactsapp.PersonService,
	projects *projectsapp.ProjectService,
	tasks *projectsapp.TaskService,
	audioService *documentsapp.AudioService,
	renderer *view.Renderer,
) *Handler {
	return &Handler{
		knowledge:          knowledge,
		metadataTypes:      metadataTypes,
		metadataCategories: metadataCategories,
		persons:            persons,
		projects:           projects,
		tasks:              tasks,
		audioService:       audioService,
		renderer:           renderer,
	}
}

func (h *Handler) getKnowledgeTypes(ctx context.Context) []classificationdomain.MetadataType {
	if h.metadataTypes == nil {
		return nil
	}
	types, err := h.metadataTypes.ListForEntity(ctx, "knowledge")
	if err == nil && len(types) > 0 {
		return types
	}
	allTypes, err := h.metadataTypes.List(ctx)
	if err == nil {
		return allTypes
	}
	return nil
}

// PreviewMarkdown renders Markdown content in real-time for HTMX preview
func (h *Handler) PreviewMarkdown(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}

	raw := r.FormValue("content_markdown")
	htmlStr, err := knowledgeapp.RenderMarkdown(raw)
	if err != nil {
		htmlStr = "<p class=\"text-xs text-rose-500\">Erreur de parsing Markdown: " + err.Error() + "</p>"
	}

	data := pageData{
		MarkdownHTML: template.HTML(htmlStr),
	}

	if err := h.renderer.Render(w, "knowledge-markdown-preview", data); err != nil {
		slog.ErrorContext(r.Context(), "previewMarkdown: render", "error", err)
		http.Error(w, "unable to render preview", http.StatusInternalServerError)
	}
}

// FieldsTemplate handles dynamic HTMX rendering of category fields
func (h *Handler) FieldsTemplate(w http.ResponseWriter, r *http.Request) {
	categoryIDStr := r.URL.Query().Get("category_id")
	entryIDStr := r.URL.Query().Get("entry_id")

	categoryID, _ := strconv.ParseInt(categoryIDStr, 10, 64)
	entryID, _ := strconv.ParseInt(entryIDStr, 10, 64)

	var fieldDefs []knowledgedomain.CategoryFieldDefinition
	var propValues []knowledgedomain.EntryPropertyValue

	if categoryID > 0 {
		fieldDefs, _ = h.knowledge.ListFieldDefinitionsByCategory(r.Context(), categoryID)
	}

	if entryID > 0 {
		if entry, err := h.knowledge.GetEntry(r.Context(), entryID, false); err == nil {
			propValues = entry.PropertyValues
		}
	}

	var fieldsWithVals []FieldWithValue
	valMap := make(map[string]string)
	for _, p := range propValues {
		valMap[p.Key] = p.Value
	}
	for _, def := range fieldDefs {
		fieldsWithVals = append(fieldsWithVals, FieldWithValue{
			Definition: def,
			Value:      valMap[def.Key],
		})
	}

	data := pageData{
		CategoryFieldDefinitions: fieldDefs,
		FieldsWithValues:         fieldsWithVals,
		KnowledgeProperties:      propValues,
		SelectedCategoryID:       categoryID,
	}

	if err := h.renderer.Render(w, "knowledge-fields-template", data); err != nil {
		slog.ErrorContext(r.Context(), "fieldsTemplate: render", "error", err)
		http.Error(w, "unable to render fields template", http.StatusInternalServerError)
	}
}

func (h *Handler) KnowledgePage(w http.ResponseWriter, r *http.Request) {
	categoryIDStr := r.URL.Query().Get("category_id")
	var entries []knowledgedomain.KnowledgeEntry
	var selectedCatID int64
	var err error

	if categoryIDStr != "" {
		selectedCatID, _ = strconv.ParseInt(categoryIDStr, 10, 64)
	}

	if selectedCatID > 0 {
		entries, err = h.knowledge.ListEntriesByCategory(r.Context(), selectedCatID)
	} else {
		entries, err = h.knowledge.ListEntries(r.Context())
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "knowledgePage: list entries", "error", err)
		http.Error(w, "unable to load knowledge entries", http.StatusInternalServerError)
		return
	}

	categories, _ := h.metadataCategories.List(r.Context())
	types := h.getKnowledgeTypes(r.Context())

	data := pageData{
		Title:              "Base de connaissances - Adytum",
		Page:               "knowledge",
		KnowledgeEntries:   entries,
		MetadataTypes:      types,
		MetadataCategories: categories,
		SelectedCategoryID: selectedCatID,
	}

	if isHTMXRequest(r) && r.Header.Get("HX-Target") == "knowledge-list" {
		if err := h.renderer.Render(w, "knowledge-list", data); err != nil {
			slog.ErrorContext(r.Context(), "knowledgePage: render list fragment", "error", err)
			http.Error(w, "unable to render knowledge list", http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(r.Context(), "knowledgePage: render", "error", err)
		http.Error(w, "unable to render knowledge page", http.StatusInternalServerError)
	}
}

func (h *Handler) KnowledgeNewPage(w http.ResponseWriter, r *http.Request) {
	categories, _ := h.metadataCategories.List(r.Context())
	types := h.getKnowledgeTypes(r.Context())

	categoryIDStr := r.URL.Query().Get("category_id")
	var selectedCatID int64
	var fieldDefs []knowledgedomain.CategoryFieldDefinition
	var fieldsWithVals []FieldWithValue

	if categoryIDStr != "" {
		selectedCatID, _ = strconv.ParseInt(categoryIDStr, 10, 64)
		if selectedCatID > 0 {
			fieldDefs, _ = h.knowledge.ListFieldDefinitionsByCategory(r.Context(), selectedCatID)
			for _, def := range fieldDefs {
				fieldsWithVals = append(fieldsWithVals, FieldWithValue{Definition: def})
			}
		}
	}

	data := pageData{
		Title:                    "Nouvelle fiche de connaissance - Adytum",
		Page:                     "knowledge-new",
		MetadataTypes:            types,
		MetadataCategories:       categories,
		SelectedCategoryID:       selectedCatID,
		CategoryFieldDefinitions: fieldDefs,
		FieldsWithValues:         fieldsWithVals,
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(r.Context(), "knowledgeNewPage: render", "error", err)
		http.Error(w, "unable to render knowledge new form", http.StatusInternalServerError)
	}
}

func (h *Handler) KnowledgeDetailPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid knowledge identifier", http.StatusBadRequest)
		return
	}

	entry, err := h.knowledge.GetEntry(r.Context(), id, true)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not found") {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "knowledgeDetailPage: get entry", "error", err)
		http.Error(w, "unable to load knowledge entry", http.StatusInternalServerError)
		return
	}

	otherEntries, _ := h.knowledge.ListEntries(r.Context())
	persons, _ := h.persons.List(r.Context())
	projects, _ := h.projects.List(r.Context())
	tasks, _ := h.tasks.List(r.Context())
	types := h.getKnowledgeTypes(r.Context())

	var audioAttachments []documentsdomain.EntryAudioAttachment
	var availableTracks []documentsdomain.AudioTrack
	if h.audioService != nil {
		audioAttachments, _ = h.audioService.ListEntryAttachments(r.Context(), id)
		availableTracks, _ = h.audioService.ListTracks(r.Context(), "")
	}

	data := pageData{
		Title:                entry.Title + " - Connaissance - Adytum",
		Page:                 "knowledge-detail",
		KnowledgeEntry:       *entry,
		KnowledgeProperties:  entry.PropertyValues,
		KnowledgeLinks:       entry.Links,
		KnowledgeEntries:     otherEntries,
		MetadataTypes:        types,
		Persons:              persons,
		Projects:             projects,
		Tasks:                tasks,
		AudioAttachments:     audioAttachments,
		AvailableAudioTracks: availableTracks,
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(r.Context(), "knowledgeDetailPage: render", "error", err)
		http.Error(w, "unable to render knowledge detail page", http.StatusInternalServerError)
	}
}

func (h *Handler) KnowledgeEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid knowledge identifier", http.StatusBadRequest)
		return
	}

	entry, err := h.knowledge.GetEntry(r.Context(), id, true)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not found") {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "knowledgeEditPage: get entry", "error", err)
		http.Error(w, "unable to load knowledge entry", http.StatusInternalServerError)
		return
	}

	categories, _ := h.metadataCategories.List(r.Context())
	types := h.getKnowledgeTypes(r.Context())

	var fieldsWithVals []FieldWithValue
	if entry.CategoryID > 0 {
		fieldDefs, _ := h.knowledge.ListFieldDefinitionsByCategory(r.Context(), entry.CategoryID)
		valMap := make(map[string]string)
		for _, p := range entry.PropertyValues {
			valMap[p.Key] = p.Value
		}
		for _, def := range fieldDefs {
			fieldsWithVals = append(fieldsWithVals, FieldWithValue{
				Definition: def,
				Value:      valMap[def.Key],
			})
		}
	}

	var audioAttachments []documentsdomain.EntryAudioAttachment
	var availableTracks []documentsdomain.AudioTrack
	if h.audioService != nil {
		audioAttachments, _ = h.audioService.ListEntryAttachments(r.Context(), id)
		availableTracks, _ = h.audioService.ListTracks(r.Context(), "")
	}

	data := pageData{
		Title:                "Modifier fiche - Adytum",
		Page:                 "knowledge-edit",
		KnowledgeEntry:       *entry,
		MetadataTypes:        types,
		MetadataCategories:   categories,
		FieldsWithValues:     fieldsWithVals,
		KnowledgeProperties:  entry.PropertyValues,
		AudioAttachments:     audioAttachments,
		AvailableAudioTracks: availableTracks,
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(r.Context(), "knowledgeEditPage: render", "error", err)
		http.Error(w, "unable to render knowledge edit form", http.StatusInternalServerError)
	}
}

func (h *Handler) CreateKnowledgeEntry(w http.ResponseWriter, r *http.Request) {
	var entry knowledgedomain.KnowledgeEntry

	if isJSONRequest(r) {
		if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
			http.Error(w, "invalid JSON payload", http.StatusBadRequest)
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form data", http.StatusBadRequest)
			return
		}
		entry.Title = r.FormValue("title")
		entry.Slug = r.FormValue("slug")
		entry.Summary = r.FormValue("summary")
		entry.ContentMarkdown = r.FormValue("content_markdown")

		entryTypeStr := r.FormValue("entry_type")
		if entryTypeStr != "" {
			entry.EntryType = knowledgedomain.EntryType(entryTypeStr)
		} else {
			entry.EntryType = knowledgedomain.EntryTypeSpecSheet
		}

		entry.IsPublished = r.FormValue("is_published") == "true" || r.FormValue("is_published") == "on" || r.FormValue("is_published") == "1"

		catID, _ := strconv.ParseInt(r.FormValue("category_id"), 10, 64)
		entry.CategoryID = catID

		typeID, _ := strconv.ParseInt(r.FormValue("type_id"), 10, 64)
		entry.TypeID = typeID

		// Extract dynamic properties prefixed with "prop_"
		for key, vals := range r.PostForm {
			if strings.HasPrefix(key, "prop_") && len(vals) > 0 {
				propKey := strings.TrimPrefix(key, "prop_")
				entry.PropertyValues = append(entry.PropertyValues, knowledgedomain.EntryPropertyValue{
					Key:   propKey,
					Value: vals[0],
				})
			}
		}
	}

	if err := h.knowledge.CreateEntry(r.Context(), &entry); err != nil {
		slog.ErrorContext(r.Context(), "createKnowledgeEntry: create", "error", err)
		http.Error(w, "unable to create knowledge entry: "+err.Error(), http.StatusBadRequest)
		return
	}

	if isJSONRequest(r) {
		writeJSON(w, http.StatusCreated, entry)
		return
	}

	http.Redirect(w, r, "/knowledge/"+strconv.FormatInt(entry.ID, 10), http.StatusSeeOther)
}

func (h *Handler) UpdateKnowledgeEntry(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid knowledge identifier", http.StatusBadRequest)
		return
	}

	var entry knowledgedomain.KnowledgeEntry
	if isJSONRequest(r) {
		if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
			http.Error(w, "invalid JSON payload", http.StatusBadRequest)
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form data", http.StatusBadRequest)
			return
		}
		entry.Title = r.FormValue("title")
		entry.Slug = r.FormValue("slug")
		entry.Summary = r.FormValue("summary")
		entry.ContentMarkdown = r.FormValue("content_markdown")

		entryTypeStr := r.FormValue("entry_type")
		if entryTypeStr != "" {
			entry.EntryType = knowledgedomain.EntryType(entryTypeStr)
		} else {
			entry.EntryType = knowledgedomain.EntryTypeSpecSheet
		}

		entry.IsPublished = r.FormValue("is_published") == "true" || r.FormValue("is_published") == "on" || r.FormValue("is_published") == "1"

		catID, _ := strconv.ParseInt(r.FormValue("category_id"), 10, 64)
		entry.CategoryID = catID

		typeID, _ := strconv.ParseInt(r.FormValue("type_id"), 10, 64)
		entry.TypeID = typeID

		for key, vals := range r.PostForm {
			if strings.HasPrefix(key, "prop_") && len(vals) > 0 {
				propKey := strings.TrimPrefix(key, "prop_")
				entry.PropertyValues = append(entry.PropertyValues, knowledgedomain.EntryPropertyValue{
					Key:   propKey,
					Value: vals[0],
				})
			}
		}
	}
	entry.ID = id

	if err := h.knowledge.UpdateEntry(r.Context(), &entry); err != nil {
		slog.ErrorContext(r.Context(), "updateKnowledgeEntry: update", "error", err)
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not found") {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to update knowledge entry: "+err.Error(), http.StatusBadRequest)
		return
	}

	if isJSONRequest(r) {
		writeJSON(w, http.StatusOK, entry)
		return
	}

	http.Redirect(w, r, "/knowledge/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (h *Handler) DeleteKnowledgeEntry(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid knowledge identifier", http.StatusBadRequest)
		return
	}

	if err := h.knowledge.DeleteEntry(r.Context(), id); err != nil {
		slog.ErrorContext(r.Context(), "deleteKnowledgeEntry: delete", "error", err)
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not found") {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "unable to delete knowledge entry", http.StatusInternalServerError)
		return
	}

	if isJSONRequest(r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if isHTMXRequest(r) {
		h.renderKnowledgeList(w, r)
		return
	}

	http.Redirect(w, r, "/knowledge", http.StatusSeeOther)
}

// --- Courses, TOC & Reader Endpoints ---

func (h *Handler) CourseTOCPage(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid course identifier", http.StatusBadRequest)
		return
	}

	hierarchy, err := h.knowledge.GetCourseHierarchy(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not found") {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "courseTOCPage: hierarchy", "error", err)
		http.Error(w, "unable to load course hierarchy", http.StatusInternalServerError)
		return
	}

	allEntries, _ := h.knowledge.ListEntries(r.Context())

	data := pageData{
		Title:            "Sommaire - " + hierarchy.Course.Title + " - Adytum",
		Page:             "course-toc",
		CourseHierarchy:  hierarchy,
		KnowledgeEntries: allEntries,
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "course-toc-manage", data); err != nil {
			slog.ErrorContext(r.Context(), "courseTOCPage: render fragment", "error", err)
			http.Error(w, "unable to render course TOC", http.StatusInternalServerError)
		}
		return
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(r.Context(), "courseTOCPage: render", "error", err)
		http.Error(w, "unable to render course TOC page", http.StatusInternalServerError)
	}
}

func (h *Handler) AddCourseChapter(w http.ResponseWriter, r *http.Request) {
	courseID, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid course identifier", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form data", http.StatusBadRequest)
		return
	}

	sectionTitle := r.FormValue("section_title")
	chapterOrder, _ := strconv.Atoi(r.FormValue("chapter_order"))
	chapterEntryID, _ := strconv.ParseInt(r.FormValue("chapter_entry_id"), 10, 64)

	// If user typed a new chapter title, create chapter entry first
	newTitle := strings.TrimSpace(r.FormValue("new_chapter_title"))
	if newTitle != "" {
		newChapter := &knowledgedomain.KnowledgeEntry{
			Title:       newTitle,
			Summary:     r.FormValue("new_chapter_summary"),
			EntryType:   knowledgedomain.EntryTypeChapter,
			IsPublished: true,
		}
		if err := h.knowledge.CreateEntry(r.Context(), newChapter); err != nil {
			http.Error(w, "unable to create new chapter entry: "+err.Error(), http.StatusBadRequest)
			return
		}
		chapterEntryID = newChapter.ID
	}

	if chapterEntryID <= 0 {
		http.Error(w, "veuillez sélectionner une fiche existante ou renseigner le titre du nouveau chapitre", http.StatusBadRequest)
		return
	}

	if err := h.knowledge.AddChapterToCourse(r.Context(), courseID, chapterEntryID, sectionTitle, chapterOrder); err != nil {
		slog.ErrorContext(r.Context(), "addCourseChapter: add", "error", err)
		http.Error(w, "unable to add chapter to course: "+err.Error(), http.StatusBadRequest)
		return
	}

	if isHTMXRequest(r) {
		hierarchy, err := h.knowledge.GetCourseHierarchy(r.Context(), courseID)
		if err != nil {
			http.Error(w, "unable to refresh course hierarchy", http.StatusInternalServerError)
			return
		}
		allEntries, _ := h.knowledge.ListEntries(r.Context())
		data := pageData{
			CourseHierarchy:  hierarchy,
			KnowledgeEntries: allEntries,
		}
		if err := h.renderer.Render(w, "course-toc-manage", data); err != nil {
			slog.ErrorContext(r.Context(), "addCourseChapter: render fragment", "error", err)
			http.Error(w, "unable to render course TOC fragment", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/knowledge/courses/"+strconv.FormatInt(courseID, 10)+"/toc", http.StatusSeeOther)
}

func (h *Handler) RemoveCourseChapter(w http.ResponseWriter, r *http.Request) {
	courseID, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid course identifier", http.StatusBadRequest)
		return
	}

	chapterIDStr := r.PathValue("chapterID")
	chapterID, err := strconv.ParseInt(chapterIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid chapter identifier", http.StatusBadRequest)
		return
	}

	if err := h.knowledge.RemoveChapterFromCourse(r.Context(), courseID, chapterID); err != nil {
		slog.ErrorContext(r.Context(), "removeCourseChapter: remove", "error", err)
		http.Error(w, "unable to remove chapter from course", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		hierarchy, err := h.knowledge.GetCourseHierarchy(r.Context(), courseID)
		if err != nil {
			http.Error(w, "unable to refresh course hierarchy", http.StatusInternalServerError)
			return
		}
		allEntries, _ := h.knowledge.ListEntries(r.Context())
		data := pageData{
			CourseHierarchy:  hierarchy,
			KnowledgeEntries: allEntries,
		}
		if err := h.renderer.Render(w, "course-toc-manage", data); err != nil {
			slog.ErrorContext(r.Context(), "removeCourseChapter: render fragment", "error", err)
			http.Error(w, "unable to render course TOC fragment", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/knowledge/courses/"+strconv.FormatInt(courseID, 10)+"/toc", http.StatusSeeOther)
}

func (h *Handler) CourseReaderPage(w http.ResponseWriter, r *http.Request) {
	courseID, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid course identifier", http.StatusBadRequest)
		return
	}

	var currentChapterID int64
	chapterIDStr := r.PathValue("chapterID")
	if chapterIDStr != "" {
		currentChapterID, _ = strconv.ParseInt(chapterIDStr, 10, 64)
	}

	nav, err := h.knowledge.GetCourseReaderData(r.Context(), courseID, currentChapterID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not found") {
			http.NotFound(w, r)
			return
		}
		slog.ErrorContext(r.Context(), "courseReaderPage: reader data", "error", err)
		http.Error(w, "unable to load course reader: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := pageData{
		Title:            nav.CurrentChapter.Title + " - " + nav.Course.Title + " - Adytum",
		Page:             "course-reader",
		CourseNavigation: *nav,
	}

	if err := h.renderer.Render(w, "home", data); err != nil {
		slog.ErrorContext(r.Context(), "courseReaderPage: render", "error", err)
		http.Error(w, "unable to render course reader", http.StatusInternalServerError)
	}
}

// --- Category Field Definitions (Gabarits) Endpoints ---

func (h *Handler) CreateCategoryField(w http.ResponseWriter, r *http.Request) {
	categoryID, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid category identifier", http.StatusBadRequest)
		return
	}

	var fd knowledgedomain.CategoryFieldDefinition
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
		fd.Key = r.FormValue("key")
		fd.Label = r.FormValue("label")
		fd.DataType = knowledgedomain.DataType(strings.ToUpper(r.FormValue("data_type")))
		fd.EnumOptions = r.FormValue("enum_options")
		fd.Required = r.FormValue("required") == "true" || r.FormValue("required") == "on" || r.FormValue("required") == "1"
		order, _ := strconv.Atoi(r.FormValue("display_order"))
		fd.DisplayOrder = order
	}
	fd.CategoryID = categoryID

	if err := h.knowledge.CreateFieldDefinition(r.Context(), &fd); err != nil {
		slog.ErrorContext(r.Context(), "createCategoryField: create", "error", err)
		http.Error(w, "unable to create category field definition: "+err.Error(), http.StatusBadRequest)
		return
	}

	if isJSONRequest(r) {
		writeJSON(w, http.StatusCreated, fd)
		return
	}

	if isHTMXRequest(r) {
		defs, err := h.knowledge.ListFieldDefinitionsByCategory(r.Context(), categoryID)
		if err != nil {
			http.Error(w, "unable to list category fields", http.StatusInternalServerError)
			return
		}
		data := pageData{
			MetadataCategory:         classificationdomain.MetadataCategory{ID: categoryID},
			CategoryFieldDefinitions: defs,
		}
		if err := h.renderer.Render(w, "category-fields-manage", data); err != nil {
			slog.ErrorContext(r.Context(), "createCategoryField: render fragment", "error", err)
			http.Error(w, "unable to render category fields", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/metadata/categories/"+strconv.FormatInt(categoryID, 10)+"/edit", http.StatusSeeOther)
}

func (h *Handler) DeleteCategoryField(w http.ResponseWriter, r *http.Request) {
	categoryID, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid category identifier", http.StatusBadRequest)
		return
	}

	fieldIDStr := r.PathValue("fieldID")
	fieldID, err := strconv.ParseInt(fieldIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid field identifier", http.StatusBadRequest)
		return
	}

	if err := h.knowledge.DeleteFieldDefinition(r.Context(), fieldID); err != nil {
		slog.ErrorContext(r.Context(), "deleteCategoryField: delete", "error", err)
		http.Error(w, "unable to delete category field definition", http.StatusInternalServerError)
		return
	}

	if isJSONRequest(r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if isHTMXRequest(r) {
		defs, err := h.knowledge.ListFieldDefinitionsByCategory(r.Context(), categoryID)
		if err != nil {
			http.Error(w, "unable to list category fields", http.StatusInternalServerError)
			return
		}
		data := pageData{
			MetadataCategory:         classificationdomain.MetadataCategory{ID: categoryID},
			CategoryFieldDefinitions: defs,
		}
		if err := h.renderer.Render(w, "category-fields-manage", data); err != nil {
			slog.ErrorContext(r.Context(), "deleteCategoryField: render fragment", "error", err)
			http.Error(w, "unable to render category fields", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/metadata/categories/"+strconv.FormatInt(categoryID, 10)+"/edit", http.StatusSeeOther)
}

// --- Property Values Direct Endpoints ---

func (h *Handler) AddProperty(w http.ResponseWriter, r *http.Request) {
	entryID, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid knowledge identifier", http.StatusBadRequest)
		return
	}

	var prop knowledgedomain.EntryPropertyValue
	if isJSONRequest(r) {
		if err := json.NewDecoder(r.Body).Decode(&prop); err != nil {
			http.Error(w, "invalid JSON payload", http.StatusBadRequest)
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form data", http.StatusBadRequest)
			return
		}
		prop.Key = r.FormValue("key")
		prop.Value = r.FormValue("value")
		prop.DataType = knowledgedomain.DataType(strings.ToUpper(r.FormValue("data_type")))
	}
	prop.EntryID = entryID

	if err := h.knowledge.SetProperty(r.Context(), &prop); err != nil {
		slog.ErrorContext(r.Context(), "addProperty: set", "error", err)
		http.Error(w, "unable to set property: "+err.Error(), http.StatusBadRequest)
		return
	}

	if isJSONRequest(r) {
		writeJSON(w, http.StatusOK, prop)
		return
	}

	if isHTMXRequest(r) {
		props, err := h.knowledge.ListProperties(r.Context(), entryID)
		if err != nil {
			http.Error(w, "unable to list properties", http.StatusInternalServerError)
			return
		}
		data := pageData{
			KnowledgeEntry:      knowledgedomain.KnowledgeEntry{ID: entryID},
			KnowledgeProperties: props,
		}
		if err := h.renderer.Render(w, "knowledge-properties", data); err != nil {
			slog.ErrorContext(r.Context(), "addProperty: render fragment", "error", err)
			http.Error(w, "unable to render properties", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/knowledge/"+strconv.FormatInt(entryID, 10), http.StatusSeeOther)
}

func (h *Handler) DeleteProperty(w http.ResponseWriter, r *http.Request) {
	entryID, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid knowledge identifier", http.StatusBadRequest)
		return
	}

	propIDStr := r.PathValue("propID")
	propID, err := strconv.ParseInt(propIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid property identifier", http.StatusBadRequest)
		return
	}

	if err := h.knowledge.DeleteProperty(r.Context(), propID); err != nil {
		slog.ErrorContext(r.Context(), "deleteProperty: delete", "error", err)
		http.Error(w, "unable to delete property", http.StatusInternalServerError)
		return
	}

	if isJSONRequest(r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if isHTMXRequest(r) {
		props, err := h.knowledge.ListProperties(r.Context(), entryID)
		if err != nil {
			http.Error(w, "unable to list properties", http.StatusInternalServerError)
			return
		}
		data := pageData{
			KnowledgeEntry:      knowledgedomain.KnowledgeEntry{ID: entryID},
			KnowledgeProperties: props,
		}
		if err := h.renderer.Render(w, "knowledge-properties", data); err != nil {
			slog.ErrorContext(r.Context(), "deleteProperty: render fragment", "error", err)
			http.Error(w, "unable to render properties", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/knowledge/"+strconv.FormatInt(entryID, 10), http.StatusSeeOther)
}

// --- Links Endpoints ---

func (h *Handler) AddLink(w http.ResponseWriter, r *http.Request) {
	entryID, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid knowledge identifier", http.StatusBadRequest)
		return
	}

	var link knowledgedomain.KnowledgeLink
	if isJSONRequest(r) {
		if err := json.NewDecoder(r.Body).Decode(&link); err != nil {
			http.Error(w, "invalid JSON payload", http.StatusBadRequest)
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form data", http.StatusBadRequest)
			return
		}
		link.TargetType = r.FormValue("target_type")
		targetID, _ := strconv.ParseInt(r.FormValue("target_id"), 10, 64)
		link.TargetID = targetID
		link.RelationType = r.FormValue("relation_type")
		link.Notes = r.FormValue("notes")
	}
	link.SourceID = entryID

	if err := h.knowledge.CreateLink(r.Context(), &link); err != nil {
		slog.ErrorContext(r.Context(), "addLink: create", "error", err)
		http.Error(w, "unable to create link: "+err.Error(), http.StatusBadRequest)
		return
	}

	if isJSONRequest(r) {
		writeJSON(w, http.StatusCreated, link)
		return
	}

	if isHTMXRequest(r) {
		links, err := h.knowledge.ListLinksBySource(r.Context(), entryID)
		if err != nil {
			http.Error(w, "unable to list links", http.StatusInternalServerError)
			return
		}
		data := pageData{
			KnowledgeEntry: knowledgedomain.KnowledgeEntry{ID: entryID},
			KnowledgeLinks: links,
		}
		if err := h.renderer.Render(w, "knowledge-links", data); err != nil {
			slog.ErrorContext(r.Context(), "addLink: render fragment", "error", err)
			http.Error(w, "unable to render links", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/knowledge/"+strconv.FormatInt(entryID, 10), http.StatusSeeOther)
}

func (h *Handler) DeleteLink(w http.ResponseWriter, r *http.Request) {
	entryID, err := parsePathID(r)
	if err != nil {
		http.Error(w, "invalid knowledge identifier", http.StatusBadRequest)
		return
	}

	linkIDStr := r.PathValue("linkID")
	linkID, err := strconv.ParseInt(linkIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid link identifier", http.StatusBadRequest)
		return
	}

	if err := h.knowledge.DeleteLink(r.Context(), linkID); err != nil {
		slog.ErrorContext(r.Context(), "deleteLink: delete", "error", err)
		http.Error(w, "unable to delete link", http.StatusInternalServerError)
		return
	}

	if isJSONRequest(r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if isHTMXRequest(r) {
		links, err := h.knowledge.ListLinksBySource(r.Context(), entryID)
		if err != nil {
			http.Error(w, "unable to list links", http.StatusInternalServerError)
			return
		}
		data := pageData{
			KnowledgeEntry: knowledgedomain.KnowledgeEntry{ID: entryID},
			KnowledgeLinks: links,
		}
		if err := h.renderer.Render(w, "knowledge-links", data); err != nil {
			slog.ErrorContext(r.Context(), "deleteLink: render fragment", "error", err)
			http.Error(w, "unable to render links", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/knowledge/"+strconv.FormatInt(entryID, 10), http.StatusSeeOther)
}

func (h *Handler) renderKnowledgeList(w http.ResponseWriter, r *http.Request) {
	entries, err := h.knowledge.ListEntries(r.Context())
	if err != nil {
		slog.ErrorContext(r.Context(), "renderKnowledgeList: list entries", "error", err)
		http.Error(w, "unable to load knowledge entries", http.StatusInternalServerError)
		return
	}

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "knowledge-list", pageData{Title: "Adytum", Page: "knowledge", KnowledgeEntries: entries}); err != nil {
			slog.ErrorContext(r.Context(), "renderKnowledgeList: render", "error", err)
			http.Error(w, "unable to render knowledge list", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/knowledge", http.StatusSeeOther)
}

func parsePathID(r *http.Request) (int64, error) {
	idStr := r.PathValue("id")
	if idStr == "" {
		idStr = r.PathValue("course_id")
	}
	return strconv.ParseInt(idStr, 10, 64)
}

func isHTMXRequest(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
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

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
