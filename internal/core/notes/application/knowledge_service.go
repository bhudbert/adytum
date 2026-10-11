package application

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"strings"
	"time"

	"adytum/internal/core/notes/domain"
)

type KnowledgeService struct {
	entryRepo    domain.KnowledgeEntryRepository
	fieldDefRepo domain.CategoryFieldDefinitionRepository
	propertyRepo domain.EntryPropertyValueRepository
	linkRepo     domain.KnowledgeLinkRepository
	courseRepo   domain.CourseRepository
}

func NewKnowledgeService(
	entryRepo domain.KnowledgeEntryRepository,
	fieldDefRepo domain.CategoryFieldDefinitionRepository,
	propertyRepo domain.EntryPropertyValueRepository,
	linkRepo domain.KnowledgeLinkRepository,
	courseRepo domain.CourseRepository,
) *KnowledgeService {
	return &KnowledgeService{
		entryRepo:    entryRepo,
		fieldDefRepo: fieldDefRepo,
		propertyRepo: propertyRepo,
		linkRepo:     linkRepo,
		courseRepo:   courseRepo,
	}
}

// --- Category Field Definitions (Gabarits) ---

func (s *KnowledgeService) CreateFieldDefinition(ctx context.Context, fd *domain.CategoryFieldDefinition) error {
	fd.Key = strings.TrimSpace(fd.Key)
	fd.Label = strings.TrimSpace(fd.Label)
	if fd.CategoryID <= 0 {
		return fmt.Errorf("knowledge service create field def: category_id is required")
	}
	if fd.Key == "" {
		return fmt.Errorf("knowledge service create field def: key is required")
	}
	if fd.Label == "" {
		fd.Label = fd.Key
	}
	if !fd.DataType.IsValid() {
		return fmt.Errorf("knowledge service create field def: invalid data type '%s'", fd.DataType)
	}

	if err := s.fieldDefRepo.Save(ctx, fd); err != nil {
		return fmt.Errorf("knowledge service create field def: %w", err)
	}
	return nil
}

func (s *KnowledgeService) UpdateFieldDefinition(ctx context.Context, fd *domain.CategoryFieldDefinition) error {
	if fd.ID <= 0 {
		return fmt.Errorf("knowledge service update field def: id is required")
	}
	return s.CreateFieldDefinition(ctx, fd)
}

func (s *KnowledgeService) DeleteFieldDefinition(ctx context.Context, id int64) error {
	if err := s.fieldDefRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("knowledge service delete field def: %w", err)
	}
	return nil
}

func (s *KnowledgeService) ListFieldDefinitionsByCategory(ctx context.Context, categoryID int64) ([]domain.CategoryFieldDefinition, error) {
	defs, err := s.fieldDefRepo.ListByCategoryID(ctx, categoryID)
	if err != nil {
		return nil, fmt.Errorf("knowledge service list field defs: %w", err)
	}
	return defs, nil
}

// --- Knowledge Entries & Property Values ---

func (s *KnowledgeService) ensureUniqueSlug(ctx context.Context, entry *domain.KnowledgeEntry) error {
	if entry.Slug == "" {
		return nil
	}
	baseSlug := entry.Slug
	candidate := baseSlug
	counter := 1
	for counter <= 50 {
		existing, err := s.entryRepo.GetBySlug(ctx, candidate)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) || errors.Is(err, domain.ErrNotFound) || strings.Contains(err.Error(), "not found") {
				entry.Slug = candidate
				return nil
			}
			return fmt.Errorf("knowledge service check unique slug: %w", err)
		}
		if entry.ID > 0 && existing.ID == entry.ID {
			entry.Slug = candidate
			return nil
		}
		counter++
		candidate = fmt.Sprintf("%s-%d", baseSlug, counter)
	}
	entry.Slug = fmt.Sprintf("%s-%d", baseSlug, time.Now().Unix())
	return nil
}

func (s *KnowledgeService) CreateEntry(ctx context.Context, entry *domain.KnowledgeEntry) error {
	if err := entry.Validate(); err != nil {
		return fmt.Errorf("knowledge service create: validation: %w", err)
	}

	if err := s.ensureUniqueSlug(ctx, entry); err != nil {
		return fmt.Errorf("knowledge service create: %w", err)
	}

	// Validate properties if category has field definitions
	if entry.CategoryID > 0 && len(entry.PropertyValues) > 0 {
		validated, err := s.ValidateProperties(ctx, entry.CategoryID, entry.PropertyValues)
		if err != nil {
			return fmt.Errorf("knowledge service create: %w", err)
		}
		entry.PropertyValues = validated
	}

	if err := s.entryRepo.Create(ctx, entry); err != nil {
		return fmt.Errorf("knowledge service create: %w", err)
	}

	// Save property values if present
	if len(entry.PropertyValues) > 0 {
		if err := s.propertyRepo.BatchSave(ctx, entry.ID, entry.PropertyValues); err != nil {
			return fmt.Errorf("knowledge service create batch properties: %w", err)
		}
	}

	return nil
}

func (s *KnowledgeService) GetEntry(ctx context.Context, id int64, withDetails bool) (*domain.KnowledgeEntry, error) {
	entry, err := s.entryRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("knowledge service get: %w", err)
	}

	// Render Markdown to HTML
	if entry.ContentMarkdown != "" {
		html, err := RenderMarkdown(entry.ContentMarkdown)
		if err == nil {
			entry.ContentHTML = template.HTML(html)
		}
	}

	if withDetails {
		props, err := s.propertyRepo.ListByEntryID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("knowledge service get properties: %w", err)
		}
		entry.PropertyValues = props

		links, err := s.linkRepo.ListBySourceID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("knowledge service get links: %w", err)
		}
		entry.Links = links
	}

	return entry, nil
}

func (s *KnowledgeService) GetEntryBySlug(ctx context.Context, slug string, withDetails bool) (*domain.KnowledgeEntry, error) {
	entry, err := s.entryRepo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("knowledge service get by slug: %w", err)
	}

	if entry.ContentMarkdown != "" {
		html, err := RenderMarkdown(entry.ContentMarkdown)
		if err == nil {
			entry.ContentHTML = template.HTML(html)
		}
	}

	if withDetails {
		props, err := s.propertyRepo.ListByEntryID(ctx, entry.ID)
		if err == nil {
			entry.PropertyValues = props
		}
		links, err := s.linkRepo.ListBySourceID(ctx, entry.ID)
		if err == nil {
			entry.Links = links
		}
	}

	return entry, nil
}

func (s *KnowledgeService) ListEntries(ctx context.Context) ([]domain.KnowledgeEntry, error) {
	entries, err := s.entryRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("knowledge service list: %w", err)
	}
	return entries, nil
}

func (s *KnowledgeService) ListEntriesByCategory(ctx context.Context, categoryID int64) ([]domain.KnowledgeEntry, error) {
	entries, err := s.entryRepo.ListByCategory(ctx, categoryID)
	if err != nil {
		return nil, fmt.Errorf("knowledge service list by category: %w", err)
	}
	return entries, nil
}

func (s *KnowledgeService) ListEntriesByType(ctx context.Context, entryType domain.EntryType) ([]domain.KnowledgeEntry, error) {
	entries, err := s.entryRepo.ListByType(ctx, entryType)
	if err != nil {
		return nil, fmt.Errorf("knowledge service list by type: %w", err)
	}
	return entries, nil
}

func (s *KnowledgeService) UpdateEntry(ctx context.Context, entry *domain.KnowledgeEntry) error {
	if err := entry.Validate(); err != nil {
		return fmt.Errorf("knowledge service update: validation: %w", err)
	}

	if err := s.ensureUniqueSlug(ctx, entry); err != nil {
		return fmt.Errorf("knowledge service update: %w", err)
	}

	if entry.CategoryID > 0 && len(entry.PropertyValues) > 0 {
		validated, err := s.ValidateProperties(ctx, entry.CategoryID, entry.PropertyValues)
		if err != nil {
			return fmt.Errorf("knowledge service update: %w", err)
		}
		entry.PropertyValues = validated
	}

	if err := s.entryRepo.Update(ctx, entry); err != nil {
		return fmt.Errorf("knowledge service update: %w", err)
	}

	if len(entry.PropertyValues) > 0 {
		if err := s.propertyRepo.BatchSave(ctx, entry.ID, entry.PropertyValues); err != nil {
			return fmt.Errorf("knowledge service update batch properties: %w", err)
		}
	}

	return nil
}

func (s *KnowledgeService) DeleteEntry(ctx context.Context, id int64) error {
	if err := s.entryRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("knowledge service delete: %w", err)
	}
	return nil
}

// ValidateProperties validates and enriches a slice of EntryPropertyValue against the category's field definitions
func (s *KnowledgeService) ValidateProperties(ctx context.Context, categoryID int64, props []domain.EntryPropertyValue) ([]domain.EntryPropertyValue, error) {
	fieldDefs, err := s.fieldDefRepo.ListByCategoryID(ctx, categoryID)
	if err != nil {
		return nil, fmt.Errorf("validate properties list defs: %w", err)
	}

	fieldDefMap := make(map[string]domain.CategoryFieldDefinition, len(fieldDefs))
	for _, fd := range fieldDefs {
		fieldDefMap[fd.Key] = fd
	}

	propMap := make(map[string]domain.EntryPropertyValue, len(props))
	for _, p := range props {
		key := strings.TrimSpace(p.Key)
		if key != "" {
			propMap[key] = p
		}
	}

	for _, fd := range fieldDefs {
		if fd.Required {
			valObj, exists := propMap[fd.Key]
			if !exists || strings.TrimSpace(valObj.Value) == "" {
				return nil, fmt.Errorf("le champ obligatoire '%s' (%s) doit être renseigné", fd.Label, fd.Key)
			}
		}
	}

	var result []domain.EntryPropertyValue
	for key, p := range propMap {
		fd, hasDef := fieldDefMap[key]
		if hasDef {
			if err := fd.ValidateValue(p.Value); err != nil {
				return nil, err
			}
			p.FieldDefinitionID = fd.ID
			p.Label = fd.Label
			p.DataType = fd.DataType
			p.Required = fd.Required
			p.EnumOptions = fd.EnumOptions
		} else {
			if p.DataType == "" {
				p.DataType = domain.DataTypeString
			}
		}
		result = append(result, p)
	}

	return result, nil
}

// --- Courses & Chapters Management ---

func (s *KnowledgeService) AddChapterToCourse(ctx context.Context, courseID int64, chapterEntryID int64, sectionTitle string, chapterOrder int) error {
	if courseID <= 0 || chapterEntryID <= 0 {
		return fmt.Errorf("knowledge service add chapter: courseID and chapterEntryID are required")
	}
	if courseID == chapterEntryID {
		return fmt.Errorf("knowledge service add chapter: course cannot be a chapter of itself")
	}

	if s.courseRepo == nil {
		return fmt.Errorf("course repository not configured")
	}

	if err := s.courseRepo.AddChapter(ctx, courseID, chapterEntryID, sectionTitle, chapterOrder); err != nil {
		return fmt.Errorf("knowledge service add chapter: %w", err)
	}
	return nil
}

func (s *KnowledgeService) RemoveChapterFromCourse(ctx context.Context, courseID int64, chapterEntryID int64) error {
	if courseID <= 0 || chapterEntryID <= 0 {
		return fmt.Errorf("knowledge service remove chapter: courseID and chapterEntryID are required")
	}

	if s.courseRepo == nil {
		return fmt.Errorf("course repository not configured")
	}

	if err := s.courseRepo.RemoveChapter(ctx, courseID, chapterEntryID); err != nil {
		return fmt.Errorf("knowledge service remove chapter: %w", err)
	}
	return nil
}

func (s *KnowledgeService) ReorderCourseChapters(ctx context.Context, courseID int64, chapterIDs []int64) error {
	if courseID <= 0 {
		return fmt.Errorf("knowledge service reorder chapters: courseID is required")
	}

	if s.courseRepo == nil {
		return fmt.Errorf("course repository not configured")
	}

	if err := s.courseRepo.ReorderChapters(ctx, courseID, chapterIDs); err != nil {
		return fmt.Errorf("knowledge service reorder chapters: %w", err)
	}
	return nil
}

func (s *KnowledgeService) GetCourseHierarchy(ctx context.Context, courseID int64) (*domain.CourseHierarchy, error) {
	if courseID <= 0 {
		return nil, fmt.Errorf("knowledge service course hierarchy: courseID is required")
	}

	if s.courseRepo == nil {
		return nil, fmt.Errorf("course repository not configured")
	}

	hierarchy, err := s.courseRepo.GetCourseHierarchy(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("knowledge service course hierarchy: %w", err)
	}
	return hierarchy, nil
}

func (s *KnowledgeService) GetCourseReaderData(ctx context.Context, courseID int64, currentChapterID int64) (*domain.CourseNavigation, error) {
	hierarchy, err := s.GetCourseHierarchy(ctx, courseID)
	if err != nil {
		return nil, err
	}

	if len(hierarchy.AllChapters) == 0 {
		return &domain.CourseNavigation{
			Course:   hierarchy.Course,
			Sections: hierarchy.Sections,
		}, nil
	}

	// If no chapter selected, default to first chapter
	if currentChapterID <= 0 {
		currentChapterID = hierarchy.AllChapters[0].ChapterID
	}

	nav := hierarchy.GetNavigation(currentChapterID)

	chapterEntry, err := s.GetEntry(ctx, currentChapterID, false)
	if err != nil {
		return nil, fmt.Errorf("knowledge service reader get chapter: %w", err)
	}

	nav.CurrentChapter = *chapterEntry
	return nav, nil
}

// --- Property Values Direct CRUD ---

func (s *KnowledgeService) SetProperty(ctx context.Context, prop *domain.EntryPropertyValue) error {
	prop.Key = strings.TrimSpace(prop.Key)
	if prop.Key == "" {
		return fmt.Errorf("knowledge service set property: key is required")
	}

	entry, err := s.entryRepo.GetByID(ctx, prop.EntryID)
	if err == nil && entry.CategoryID > 0 {
		fd, err := s.fieldDefRepo.GetByCategoryAndKey(ctx, entry.CategoryID, prop.Key)
		if err == nil && fd != nil {
			if err := fd.ValidateValue(prop.Value); err != nil {
				return fmt.Errorf("knowledge service set property: %w", err)
			}
			prop.FieldDefinitionID = fd.ID
		}
	}

	if err := s.propertyRepo.Save(ctx, prop); err != nil {
		return fmt.Errorf("knowledge service set property: %w", err)
	}
	return nil
}

func (s *KnowledgeService) ListProperties(ctx context.Context, entryID int64) ([]domain.EntryPropertyValue, error) {
	props, err := s.propertyRepo.ListByEntryID(ctx, entryID)
	if err != nil {
		return nil, fmt.Errorf("knowledge service list properties: %w", err)
	}
	return props, nil
}

func (s *KnowledgeService) DeleteProperty(ctx context.Context, id int64) error {
	if err := s.propertyRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("knowledge service delete property: %w", err)
	}
	return nil
}

// --- Knowledge Links (Graphe de relations) ---

func (s *KnowledgeService) CreateLink(ctx context.Context, link *domain.KnowledgeLink) error {
	link.TargetType = strings.TrimSpace(link.TargetType)
	if link.TargetType == "" {
		link.TargetType = domain.TargetTypeKnowledgeEntry
	}
	link.RelationType = strings.TrimSpace(link.RelationType)
	if link.RelationType == "" {
		return fmt.Errorf("knowledge service create link: relation_type is required")
	}
	if link.TargetID <= 0 {
		return fmt.Errorf("knowledge service create link: target_id is required")
	}
	if link.SourceID <= 0 {
		return fmt.Errorf("knowledge service create link: source_id is required")
	}

	if link.TargetType == domain.TargetTypeKnowledgeEntry && link.SourceID == link.TargetID {
		return fmt.Errorf("knowledge service create link: cannot link an entry to itself")
	}

	if err := s.linkRepo.Create(ctx, link); err != nil {
		return fmt.Errorf("knowledge service create link: %w", err)
	}
	return nil
}

func (s *KnowledgeService) ListLinksBySource(ctx context.Context, sourceID int64) ([]domain.KnowledgeLink, error) {
	links, err := s.linkRepo.ListBySourceID(ctx, sourceID)
	if err != nil {
		return nil, fmt.Errorf("knowledge service list links by source: %w", err)
	}
	return links, nil
}

func (s *KnowledgeService) ListLinksByTarget(ctx context.Context, targetType string, targetID int64) ([]domain.KnowledgeLink, error) {
	links, err := s.linkRepo.ListByTarget(ctx, targetType, targetID)
	if err != nil {
		return nil, fmt.Errorf("knowledge service list links by target: %w", err)
	}
	return links, nil
}

func (s *KnowledgeService) DeleteLink(ctx context.Context, id int64) error {
	if err := s.linkRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("knowledge service delete link: %w", err)
	}
	return nil
}
