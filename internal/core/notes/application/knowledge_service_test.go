package application_test

import (
	"context"
	"strings"
	"testing"

	"adytum/internal/core/notes/application"
	"adytum/internal/core/notes/domain"
)

type inMemoryEntryRepo struct {
	entries map[int64]domain.KnowledgeEntry
	seq     int64
}

func newInMemoryEntryRepo() *inMemoryEntryRepo {
	return &inMemoryEntryRepo{entries: make(map[int64]domain.KnowledgeEntry)}
}

func (r *inMemoryEntryRepo) Create(ctx context.Context, entry *domain.KnowledgeEntry) error {
	r.seq++
	entry.ID = r.seq
	r.entries[entry.ID] = *entry
	return nil
}

func (r *inMemoryEntryRepo) GetByID(ctx context.Context, id int64) (*domain.KnowledgeEntry, error) {
	e, ok := r.entries[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &e, nil
}

func (r *inMemoryEntryRepo) GetBySlug(ctx context.Context, slug string) (*domain.KnowledgeEntry, error) {
	for _, e := range r.entries {
		if e.Slug == slug {
			return &e, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *inMemoryEntryRepo) List(ctx context.Context) ([]domain.KnowledgeEntry, error) {
	var list []domain.KnowledgeEntry
	for _, e := range r.entries {
		list = append(list, e)
	}
	return list, nil
}

func (r *inMemoryEntryRepo) ListByCategory(ctx context.Context, catID int64) ([]domain.KnowledgeEntry, error) {
	var list []domain.KnowledgeEntry
	for _, e := range r.entries {
		if e.CategoryID == catID {
			list = append(list, e)
		}
	}
	return list, nil
}

func (r *inMemoryEntryRepo) ListByType(ctx context.Context, entryType domain.EntryType) ([]domain.KnowledgeEntry, error) {
	var list []domain.KnowledgeEntry
	for _, e := range r.entries {
		if e.EntryType == entryType {
			list = append(list, e)
		}
	}
	return list, nil
}

func (r *inMemoryEntryRepo) ListPublished(ctx context.Context) ([]domain.KnowledgeEntry, error) {
	var list []domain.KnowledgeEntry
	for _, e := range r.entries {
		if e.IsPublished {
			list = append(list, e)
		}
	}
	return list, nil
}

func (r *inMemoryEntryRepo) Update(ctx context.Context, entry *domain.KnowledgeEntry) error {
	if _, ok := r.entries[entry.ID]; !ok {
		return domain.ErrNotFound
	}
	r.entries[entry.ID] = *entry
	return nil
}

func (r *inMemoryEntryRepo) Delete(ctx context.Context, id int64) error {
	delete(r.entries, id)
	return nil
}

type inMemoryFieldDefRepo struct {
	defs map[int64]domain.CategoryFieldDefinition
	seq  int64
}

func newInMemoryFieldDefRepo() *inMemoryFieldDefRepo {
	return &inMemoryFieldDefRepo{defs: make(map[int64]domain.CategoryFieldDefinition)}
}

func (r *inMemoryFieldDefRepo) ListByCategoryID(ctx context.Context, categoryID int64) ([]domain.CategoryFieldDefinition, error) {
	var list []domain.CategoryFieldDefinition
	for _, d := range r.defs {
		if d.CategoryID == categoryID {
			list = append(list, d)
		}
	}
	return list, nil
}

func (r *inMemoryFieldDefRepo) GetByID(ctx context.Context, id int64) (*domain.CategoryFieldDefinition, error) {
	d, ok := r.defs[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &d, nil
}

func (r *inMemoryFieldDefRepo) GetByCategoryAndKey(ctx context.Context, categoryID int64, key string) (*domain.CategoryFieldDefinition, error) {
	for _, d := range r.defs {
		if d.CategoryID == categoryID && d.Key == key {
			return &d, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *inMemoryFieldDefRepo) Save(ctx context.Context, fd *domain.CategoryFieldDefinition) error {
	if fd.ID == 0 {
		r.seq++
		fd.ID = r.seq
	}
	r.defs[fd.ID] = *fd
	return nil
}

func (r *inMemoryFieldDefRepo) Delete(ctx context.Context, id int64) error {
	delete(r.defs, id)
	return nil
}

func (r *inMemoryFieldDefRepo) DeleteByCategoryID(ctx context.Context, categoryID int64) error {
	for id, d := range r.defs {
		if d.CategoryID == categoryID {
			delete(r.defs, id)
		}
	}
	return nil
}

type inMemoryPropertyRepo struct {
	props map[int64]domain.EntryPropertyValue
	seq   int64
}

func newInMemoryPropertyRepo() *inMemoryPropertyRepo {
	return &inMemoryPropertyRepo{props: make(map[int64]domain.EntryPropertyValue)}
}

func (r *inMemoryPropertyRepo) ListByEntryID(ctx context.Context, entryID int64) ([]domain.EntryPropertyValue, error) {
	var list []domain.EntryPropertyValue
	for _, p := range r.props {
		if p.EntryID == entryID {
			list = append(list, p)
		}
	}
	return list, nil
}

func (r *inMemoryPropertyRepo) GetByID(ctx context.Context, id int64) (*domain.EntryPropertyValue, error) {
	p, ok := r.props[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &p, nil
}

func (r *inMemoryPropertyRepo) Save(ctx context.Context, prop *domain.EntryPropertyValue) error {
	if prop.ID == 0 {
		r.seq++
		prop.ID = r.seq
	}
	r.props[prop.ID] = *prop
	return nil
}

func (r *inMemoryPropertyRepo) BatchSave(ctx context.Context, entryID int64, props []domain.EntryPropertyValue) error {
	for _, p := range props {
		p.EntryID = entryID
		if err := r.Save(ctx, &p); err != nil {
			return err
		}
	}
	return nil
}

func (r *inMemoryPropertyRepo) Delete(ctx context.Context, id int64) error {
	delete(r.props, id)
	return nil
}

func (r *inMemoryPropertyRepo) DeleteByEntryID(ctx context.Context, entryID int64) error {
	for id, p := range r.props {
		if p.EntryID == entryID {
			delete(r.props, id)
		}
	}
	return nil
}

type inMemoryLinkRepo struct {
	links map[int64]domain.KnowledgeLink
	seq   int64
}

func newInMemoryLinkRepo() *inMemoryLinkRepo {
	return &inMemoryLinkRepo{links: make(map[int64]domain.KnowledgeLink)}
}

func (r *inMemoryLinkRepo) Create(ctx context.Context, link *domain.KnowledgeLink) error {
	r.seq++
	link.ID = r.seq
	r.links[link.ID] = *link
	return nil
}

func (r *inMemoryLinkRepo) GetByID(ctx context.Context, id int64) (*domain.KnowledgeLink, error) {
	l, ok := r.links[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &l, nil
}

func (r *inMemoryLinkRepo) ListBySourceID(ctx context.Context, sourceID int64) ([]domain.KnowledgeLink, error) {
	var list []domain.KnowledgeLink
	for _, l := range r.links {
		if l.SourceID == sourceID {
			list = append(list, l)
		}
	}
	return list, nil
}

func (r *inMemoryLinkRepo) ListByTarget(ctx context.Context, targetType string, targetID int64) ([]domain.KnowledgeLink, error) {
	var list []domain.KnowledgeLink
	for _, l := range r.links {
		if l.TargetType == targetType && l.TargetID == targetID {
			list = append(list, l)
		}
	}
	return list, nil
}

func (r *inMemoryLinkRepo) Delete(ctx context.Context, id int64) error {
	delete(r.links, id)
	return nil
}

func (r *inMemoryLinkRepo) DeleteBySourceID(ctx context.Context, sourceID int64) error {
	for id, l := range r.links {
		if l.SourceID == sourceID {
			delete(r.links, id)
		}
	}
	return nil
}

type inMemoryCourseRepo struct {
	chapters map[int64][]domain.CourseChapter
	entries  map[int64]domain.KnowledgeEntry
}

func newInMemoryCourseRepo(entries map[int64]domain.KnowledgeEntry) *inMemoryCourseRepo {
	return &inMemoryCourseRepo{
		chapters: make(map[int64][]domain.CourseChapter),
		entries:  entries,
	}
}

func (r *inMemoryCourseRepo) AddChapter(ctx context.Context, courseID int64, chapterEntryID int64, sectionTitle string, chapterOrder int) error {
	list := r.chapters[courseID]
	list = append(list, domain.CourseChapter{
		CourseID:       courseID,
		ChapterEntryID: chapterEntryID,
		SectionTitle:   sectionTitle,
		ChapterOrder:   chapterOrder,
	})
	r.chapters[courseID] = list
	return nil
}

func (r *inMemoryCourseRepo) RemoveChapter(ctx context.Context, courseID int64, chapterEntryID int64) error {
	var updated []domain.CourseChapter
	for _, ch := range r.chapters[courseID] {
		if ch.ChapterEntryID != chapterEntryID {
			updated = append(updated, ch)
		}
	}
	r.chapters[courseID] = updated
	return nil
}

func (r *inMemoryCourseRepo) UpdateChapterOrder(ctx context.Context, courseID int64, chapterEntryID int64, sectionTitle string, chapterOrder int) error {
	for i, ch := range r.chapters[courseID] {
		if ch.ChapterEntryID == chapterEntryID {
			r.chapters[courseID][i].SectionTitle = sectionTitle
			r.chapters[courseID][i].ChapterOrder = chapterOrder
		}
	}
	return nil
}

func (r *inMemoryCourseRepo) ReorderChapters(ctx context.Context, courseID int64, chapterIDs []int64) error {
	return nil
}

func (r *inMemoryCourseRepo) GetCourseHierarchy(ctx context.Context, courseID int64) (*domain.CourseHierarchy, error) {
	course, ok := r.entries[courseID]
	if !ok {
		return nil, domain.ErrNotFound
	}

	var allChapters []domain.CourseChapterItem
	var sections []domain.CourseSection
	secMap := make(map[string][]domain.CourseChapterItem)

	for _, ch := range r.chapters[courseID] {
		item := domain.CourseChapterItem{
			ChapterID:    ch.ChapterEntryID,
			CourseID:     courseID,
			Title:        r.entries[ch.ChapterEntryID].Title,
			Slug:         r.entries[ch.ChapterEntryID].Slug,
			SectionTitle: ch.SectionTitle,
			ChapterOrder: ch.ChapterOrder,
		}
		allChapters = append(allChapters, item)
		secMap[ch.SectionTitle] = append(secMap[ch.SectionTitle], item)
	}

	for secTitle, chs := range secMap {
		sections = append(sections, domain.CourseSection{
			SectionTitle: secTitle,
			Chapters:     chs,
		})
	}

	return &domain.CourseHierarchy{
		Course:      course,
		Sections:    sections,
		AllChapters: allChapters,
	}, nil
}

func (r *inMemoryCourseRepo) GetCourseForChapter(ctx context.Context, chapterID int64) (*domain.KnowledgeEntry, error) {
	for courseID, list := range r.chapters {
		for _, ch := range list {
			if ch.ChapterEntryID == chapterID {
				course := r.entries[courseID]
				return &course, nil
			}
		}
	}
	return nil, domain.ErrNotFound
}

func TestKnowledgeService_CourseAndMarkdown(t *testing.T) {
	ctx := context.Background()
	entryRepo := newInMemoryEntryRepo()
	fieldDefRepo := newInMemoryFieldDefRepo()
	propRepo := newInMemoryPropertyRepo()
	linkRepo := newInMemoryLinkRepo()
	courseRepo := newInMemoryCourseRepo(entryRepo.entries)
	svc := application.NewKnowledgeService(entryRepo, fieldDefRepo, propRepo, linkRepo, courseRepo)

	// 1. Create a Course
	course := &domain.KnowledgeEntry{
		Title:           "Formation Diva Synth",
		EntryType:       domain.EntryTypeCourse,
		Summary:         "Manuel complet pour u-he Diva",
		ContentMarkdown: "# Introduction au cours\n\nBienvenue dans ce **cours**.",
		IsPublished:     true,
	}
	if err := svc.CreateEntry(ctx, course); err != nil {
		t.Fatalf("Create course failed: %v", err)
	}

	// 2. Create Chapters
	ch1 := &domain.KnowledgeEntry{
		Title:           "Les Oscillateurs",
		EntryType:       domain.EntryTypeChapter,
		ContentMarkdown: "## Oscillateurs\n\nVoici le premier chapitre.",
		IsPublished:     true,
	}
	ch2 := &domain.KnowledgeEntry{
		Title:           "Les Filtres Ladder",
		EntryType:       domain.EntryTypeChapter,
		ContentMarkdown: "## Filtres\n\nVoici le second chapitre.",
		IsPublished:     true,
	}
	_ = svc.CreateEntry(ctx, ch1)
	_ = svc.CreateEntry(ctx, ch2)

	// 3. Add Chapters to Course
	if err := svc.AddChapterToCourse(ctx, course.ID, ch1.ID, "Synthèse", 1); err != nil {
		t.Fatalf("AddChapterToCourse 1 failed: %v", err)
	}
	if err := svc.AddChapterToCourse(ctx, course.ID, ch2.ID, "Synthèse", 2); err != nil {
		t.Fatalf("AddChapterToCourse 2 failed: %v", err)
	}

	// 4. Test Course Hierarchy & Reader Navigation
	readerData, err := svc.GetCourseReaderData(ctx, course.ID, ch1.ID)
	if err != nil {
		t.Fatalf("GetCourseReaderData failed: %v", err)
	}
	if readerData.CurrentChapter.Title != "Les Oscillateurs" {
		t.Errorf("expected current chapter 'Les Oscillateurs', got %s", readerData.CurrentChapter.Title)
	}
	if !strings.Contains(string(readerData.CurrentChapter.ContentHTML), "Oscillateurs</h2>") {
		t.Errorf("expected compiled html in current chapter, got %s", readerData.CurrentChapter.ContentHTML)
	}

	// 5. Test Markdown Rendering
	mdOutput, err := application.RenderMarkdown("# Mon Titre\n\n- item 1\n- item 2")
	if err != nil {
		t.Fatalf("RenderMarkdown failed: %v", err)
	}
	if !strings.Contains(mdOutput, "Mon Titre</h1>") {
		t.Errorf("expected h1 tag in output, got %s", mdOutput)
	}
}

func TestKnowledgeService_SlugDeduplication(t *testing.T) {
	ctx := context.Background()
	entryRepo := newInMemoryEntryRepo()
	fieldDefRepo := newInMemoryFieldDefRepo()
	propRepo := newInMemoryPropertyRepo()
	linkRepo := newInMemoryLinkRepo()
	courseRepo := newInMemoryCourseRepo(entryRepo.entries)
	svc := application.NewKnowledgeService(entryRepo, fieldDefRepo, propRepo, linkRepo, courseRepo)

	// Create first entry with title "Ma Note"
	entry1 := &domain.KnowledgeEntry{
		Title: "Ma Note",
	}
	if err := svc.CreateEntry(ctx, entry1); err != nil {
		t.Fatalf("CreateEntry 1 failed: %v", err)
	}
	if entry1.Slug != "ma-note" {
		t.Errorf("expected slug 'ma-note', got '%s'", entry1.Slug)
	}

	// Create second entry with same title "Ma Note"
	entry2 := &domain.KnowledgeEntry{
		Title: "Ma Note",
	}
	if err := svc.CreateEntry(ctx, entry2); err != nil {
		t.Fatalf("CreateEntry 2 failed: %v", err)
	}
	if entry2.Slug != "ma-note-2" {
		t.Errorf("expected deduplicated slug 'ma-note-2', got '%s'", entry2.Slug)
	}

	// Create third entry with same title
	entry3 := &domain.KnowledgeEntry{
		Title: "Ma Note",
	}
	if err := svc.CreateEntry(ctx, entry3); err != nil {
		t.Fatalf("CreateEntry 3 failed: %v", err)
	}
	if entry3.Slug != "ma-note-3" {
		t.Errorf("expected deduplicated slug 'ma-note-3', got '%s'", entry3.Slug)
	}

	// Update entry1 without changing title shouldn't change its slug
	if err := svc.UpdateEntry(ctx, entry1); err != nil {
		t.Fatalf("UpdateEntry 1 failed: %v", err)
	}
	if entry1.Slug != "ma-note" {
		t.Errorf("expected slug 'ma-note' after update, got '%s'", entry1.Slug)
	}
}
