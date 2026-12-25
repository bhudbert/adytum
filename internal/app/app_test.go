package app

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	agendaapp "adytum/internal/core/agenda/application"
	agendadomain "adytum/internal/core/agenda/domain"
	documentsaudio "adytum/internal/core/documents/adapters/out/audio"
	documentsapp "adytum/internal/core/documents/application"
	documentsdomain "adytum/internal/core/documents/domain"
	notesapp "adytum/internal/core/notes/application"
	notesdomain "adytum/internal/core/notes/domain"
	knowledgeapp "adytum/internal/core/knowledge/application"
	knowledgesqlite "adytum/internal/core/knowledge/adapters/out/sqlite"
	"adytum/internal/shared/sqlite"
	projectsapp "adytum/internal/core/projects/application"
	projectsdomain "adytum/internal/core/projects/domain"
	classificationapp "adytum/internal/shared/classification/application"
	classificationdomain "adytum/internal/shared/classification/domain"
	contactsapp "adytum/internal/shared/contacts/application"
	contactsdomain "adytum/internal/shared/contacts/domain"
	identityapp "adytum/internal/shared/identity/application"
	identitydomain "adytum/internal/shared/identity/domain"
	syncapp "adytum/internal/core/sync/application"
	syncdomain "adytum/internal/core/sync/domain"
	practicalapp "adytum/internal/core/practical/application"
	practicaldomain "adytum/internal/core/practical/domain"
	authapp "adytum/internal/shared/auth/application"
	authdomain "adytum/internal/shared/auth/domain"
	"adytum/internal/view"
)

// --- Mock Repositories for Handler Testing ---

type mockTimeBlockRepo struct {
	tbs []agendadomain.TimeBlock
}

func (m *mockTimeBlockRepo) Create(ctx context.Context, tb *agendadomain.TimeBlock) error {
	tb.ID = int64(len(m.tbs) + 1)
	m.tbs = append(m.tbs, *tb)
	return nil
}
func (m *mockTimeBlockRepo) GetByID(ctx context.Context, id int64) (*agendadomain.TimeBlock, error) {
	for _, tb := range m.tbs {
		if tb.ID == id {
			return &tb, nil
		}
	}
	return &agendadomain.TimeBlock{ID: id, Title: "Sample Timeblock", StartTime: time.Now(), EndTime: time.Now().Add(time.Hour)}, nil
}
func (m *mockTimeBlockRepo) List(ctx context.Context) ([]agendadomain.TimeBlock, error) {
	return m.tbs, nil
}
func (m *mockTimeBlockRepo) ListByDateRange(ctx context.Context, start, end time.Time) ([]agendadomain.TimeBlock, error) {
	return m.tbs, nil
}
func (m *mockTimeBlockRepo) Update(ctx context.Context, tb *agendadomain.TimeBlock) error {
	return nil
}
func (m *mockTimeBlockRepo) Delete(ctx context.Context, id int64) error {
	return nil
}

type mockKnowledgeEntryRepo struct {
	entries []notesdomain.KnowledgeEntry
}

func (m *mockKnowledgeEntryRepo) Create(ctx context.Context, entry *notesdomain.KnowledgeEntry) error {
	entry.ID = int64(len(m.entries) + 1)
	m.entries = append(m.entries, *entry)
	return nil
}
func (m *mockKnowledgeEntryRepo) GetByID(ctx context.Context, id int64) (*notesdomain.KnowledgeEntry, error) {
	for _, e := range m.entries {
		if e.ID == id {
			return &e, nil
		}
	}
	return &notesdomain.KnowledgeEntry{ID: id, Title: "Knowledge 1", Summary: "Summary 1", EntryType: notesdomain.EntryTypeCourse}, nil
}
func (m *mockKnowledgeEntryRepo) GetBySlug(ctx context.Context, slug string) (*notesdomain.KnowledgeEntry, error) {
	for _, e := range m.entries {
		if e.Slug == slug {
			return &e, nil
		}
	}
	return nil, sql.ErrNoRows
}
func (m *mockKnowledgeEntryRepo) List(ctx context.Context) ([]notesdomain.KnowledgeEntry, error) {
	return m.entries, nil
}
func (m *mockKnowledgeEntryRepo) ListByCategory(ctx context.Context, catID int64) ([]notesdomain.KnowledgeEntry, error) {
	return m.entries, nil
}
func (m *mockKnowledgeEntryRepo) ListByType(ctx context.Context, entryType notesdomain.EntryType) ([]notesdomain.KnowledgeEntry, error) {
	return m.entries, nil
}
func (m *mockKnowledgeEntryRepo) ListPublished(ctx context.Context) ([]notesdomain.KnowledgeEntry, error) {
	return m.entries, nil
}
func (m *mockKnowledgeEntryRepo) Update(ctx context.Context, entry *notesdomain.KnowledgeEntry) error {
	return nil
}
func (m *mockKnowledgeEntryRepo) Delete(ctx context.Context, id int64) error {
	return nil
}

type mockKnowledgeCourseRepo struct{}

func (m *mockKnowledgeCourseRepo) AddChapter(ctx context.Context, courseID int64, chapterEntryID int64, sectionTitle string, chapterOrder int) error {
	return nil
}
func (m *mockKnowledgeCourseRepo) RemoveChapter(ctx context.Context, courseID int64, chapterEntryID int64) error {
	return nil
}
func (m *mockKnowledgeCourseRepo) UpdateChapterOrder(ctx context.Context, courseID int64, chapterEntryID int64, sectionTitle string, chapterOrder int) error {
	return nil
}
func (m *mockKnowledgeCourseRepo) ReorderChapters(ctx context.Context, courseID int64, chapterIDs []int64) error {
	return nil
}
func (m *mockKnowledgeCourseRepo) GetCourseHierarchy(ctx context.Context, courseID int64) (*notesdomain.CourseHierarchy, error) {
	return &notesdomain.CourseHierarchy{
		Course: notesdomain.KnowledgeEntry{ID: courseID, Title: "Formation Diva", EntryType: notesdomain.EntryTypeCourse},
		Sections: []notesdomain.CourseSection{
			{
				SectionTitle: "Partie 1",
				Chapters: []notesdomain.CourseChapterItem{
					{ChapterID: 1, Title: "Chapitre 1", ChapterOrder: 1},
				},
			},
		},
		AllChapters: []notesdomain.CourseChapterItem{
			{ChapterID: 1, Title: "Chapitre 1", ChapterOrder: 1},
		},
	}, nil
}
func (m *mockKnowledgeCourseRepo) GetCourseForChapter(ctx context.Context, chapterID int64) (*notesdomain.KnowledgeEntry, error) {
	return &notesdomain.KnowledgeEntry{ID: 1, Title: "Formation Diva", EntryType: notesdomain.EntryTypeCourse}, nil
}

type mockKnowledgeFieldDefRepo struct {
	defs []notesdomain.CategoryFieldDefinition
}

func (m *mockKnowledgeFieldDefRepo) ListByCategoryID(ctx context.Context, categoryID int64) ([]notesdomain.CategoryFieldDefinition, error) {
	return m.defs, nil
}
func (m *mockKnowledgeFieldDefRepo) GetByID(ctx context.Context, id int64) (*notesdomain.CategoryFieldDefinition, error) {
	return &notesdomain.CategoryFieldDefinition{ID: id, CategoryID: 1, Key: "power", Label: "Power", DataType: notesdomain.DataTypeInt}, nil
}
func (m *mockKnowledgeFieldDefRepo) GetByCategoryAndKey(ctx context.Context, categoryID int64, key string) (*notesdomain.CategoryFieldDefinition, error) {
	for _, d := range m.defs {
		if d.CategoryID == categoryID && d.Key == key {
			return &d, nil
		}
	}
	return nil, nil
}
func (m *mockKnowledgeFieldDefRepo) Save(ctx context.Context, fd *notesdomain.CategoryFieldDefinition) error {
	fd.ID = int64(len(m.defs) + 1)
	m.defs = append(m.defs, *fd)
	return nil
}
func (m *mockKnowledgeFieldDefRepo) Delete(ctx context.Context, id int64) error {
	return nil
}
func (m *mockKnowledgeFieldDefRepo) DeleteByCategoryID(ctx context.Context, categoryID int64) error {
	return nil
}

type mockKnowledgePropertyRepo struct {
	props []notesdomain.EntryPropertyValue
}

func (m *mockKnowledgePropertyRepo) ListByEntryID(ctx context.Context, entryID int64) ([]notesdomain.EntryPropertyValue, error) {
	return m.props, nil
}
func (m *mockKnowledgePropertyRepo) GetByID(ctx context.Context, id int64) (*notesdomain.EntryPropertyValue, error) {
	return &notesdomain.EntryPropertyValue{ID: id, EntryID: 1, Key: "power", Value: "100", DataType: notesdomain.DataTypeInt}, nil
}
func (m *mockKnowledgePropertyRepo) Save(ctx context.Context, prop *notesdomain.EntryPropertyValue) error {
	prop.ID = int64(len(m.props) + 1)
	m.props = append(m.props, *prop)
	return nil
}
func (m *mockKnowledgePropertyRepo) BatchSave(ctx context.Context, entryID int64, props []notesdomain.EntryPropertyValue) error {
	for _, p := range props {
		p.EntryID = entryID
		_ = m.Save(ctx, &p)
	}
	return nil
}
func (m *mockKnowledgePropertyRepo) Delete(ctx context.Context, id int64) error {
	return nil
}
func (m *mockKnowledgePropertyRepo) DeleteByEntryID(ctx context.Context, entryID int64) error {
	return nil
}

type mockKnowledgeLinkRepo struct {
	links []notesdomain.KnowledgeLink
}

func (m *mockKnowledgeLinkRepo) Create(ctx context.Context, link *notesdomain.KnowledgeLink) error {
	link.ID = int64(len(m.links) + 1)
	m.links = append(m.links, *link)
	return nil
}
func (m *mockKnowledgeLinkRepo) GetByID(ctx context.Context, id int64) (*notesdomain.KnowledgeLink, error) {
	return &notesdomain.KnowledgeLink{ID: id, SourceID: 1, TargetType: "person", TargetID: 1, RelationType: "used_by"}, nil
}
func (m *mockKnowledgeLinkRepo) ListBySourceID(ctx context.Context, sourceID int64) ([]notesdomain.KnowledgeLink, error) {
	return m.links, nil
}
func (m *mockKnowledgeLinkRepo) ListByTarget(ctx context.Context, targetType string, targetID int64) ([]notesdomain.KnowledgeLink, error) {
	return m.links, nil
}
func (m *mockKnowledgeLinkRepo) Delete(ctx context.Context, id int64) error {
	return nil
}
func (m *mockKnowledgeLinkRepo) DeleteBySourceID(ctx context.Context, sourceID int64) error {
	return nil
}

type mockTaskRepo struct {
	tasks []projectsdomain.Task
}

func (m *mockTaskRepo) List(ctx context.Context) ([]projectsdomain.Task, error) {
	return m.tasks, nil
}
func (m *mockTaskRepo) ListByProject(ctx context.Context, pid int64) ([]projectsdomain.Task, error) {
	return m.tasks, nil
}
func (m *mockTaskRepo) Create(ctx context.Context, title string, pid int64) (projectsdomain.Task, error) {
	if strings.TrimSpace(title) == "" {
		return projectsdomain.Task{}, projectsdomain.ErrInvalidTitle
	}
	t := projectsdomain.Task{ID: int64(len(m.tasks) + 1), Title: title, ProjectID: pid}
	m.tasks = append(m.tasks, t)
	return t, nil
}
func (m *mockTaskRepo) FindByID(ctx context.Context, id int64) (projectsdomain.Task, error) {
	for _, t := range m.tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return projectsdomain.Task{}, projectsdomain.ErrInvalidTitle
}
func (m *mockTaskRepo) Update(ctx context.Context, task projectsdomain.Task) (projectsdomain.Task, error) {
	if strings.TrimSpace(task.Title) == "" {
		return projectsdomain.Task{}, projectsdomain.ErrInvalidTitle
	}
	return task, nil
}
func (m *mockTaskRepo) Delete(ctx context.Context, id int64) error {
	return nil
}

type mockPersonRepo struct {
	persons []contactsdomain.Person
}

func (m *mockPersonRepo) List(ctx context.Context) ([]contactsdomain.Person, error) {
	return m.persons, nil
}
func (m *mockPersonRepo) ListByOrganization(ctx context.Context, orgID string) ([]contactsdomain.Person, error) {
	var res []contactsdomain.Person
	for _, p := range m.persons {
		if p.OrganizationID == orgID {
			res = append(res, p)
		}
	}
	return res, nil
}
func (m *mockPersonRepo) Create(ctx context.Context, u contactsdomain.Person) (contactsdomain.Person, error) {
	if u.FirstName == "" || u.LastName == "" {
		return contactsdomain.Person{}, contactsdomain.ErrInvalidPersonInput
	}
	u.ID = int64(len(m.persons) + 1)
	m.persons = append(m.persons, u)
	return u, nil
}
func (m *mockPersonRepo) FindByID(ctx context.Context, id int64) (contactsdomain.Person, error) {
	for _, u := range m.persons {
		if u.ID == id {
			return u, nil
		}
	}
	return contactsdomain.Person{}, contactsdomain.ErrInvalidPersonInput
}
func (m *mockPersonRepo) Update(ctx context.Context, u contactsdomain.Person) (contactsdomain.Person, error) {
	if u.FirstName == "" || u.LastName == "" {
		return contactsdomain.Person{}, contactsdomain.ErrInvalidPersonInput
	}
	return u, nil
}
func (m *mockPersonRepo) Delete(ctx context.Context, id int64) error {
	return nil
}
func (m *mockPersonRepo) GetAffiliationsByPerson(ctx context.Context, personID int64) ([]contactsdomain.PersonAffiliation, error) {
	return nil, nil
}
func (m *mockPersonRepo) GetMembersByOrganization(ctx context.Context, orgID string, currentOnly bool) ([]contactsdomain.OrganizationMember, error) {
	return nil, nil
}
func (m *mockPersonRepo) AddAffiliation(ctx context.Context, aff contactsdomain.PersonAffiliation) error {
	return nil
}
func (m *mockPersonRepo) UpdateAffiliation(ctx context.Context, aff contactsdomain.PersonAffiliation) error {
	return nil
}
func (m *mockPersonRepo) DeleteAffiliation(ctx context.Context, personID int64, affID string) error {
	return nil
}
func (m *mockPersonRepo) EndCurrentAffiliation(ctx context.Context, personID int64, endDate time.Time) error {
	return nil
}

type mockOrganizationRepo struct {
	orgs []contactsdomain.Organization
}

func (m *mockOrganizationRepo) List(ctx context.Context) ([]contactsdomain.Organization, error) {
	return m.orgs, nil
}
func (m *mockOrganizationRepo) Create(ctx context.Context, o contactsdomain.Organization) (contactsdomain.Organization, error) {
	if o.Name == "" {
		return contactsdomain.Organization{}, contactsdomain.ErrInvalidOrganizationInput
	}
	o.ID = int64(len(m.orgs) + 1)
	m.orgs = append(m.orgs, o)
	return o, nil
}
func (m *mockOrganizationRepo) FindByID(ctx context.Context, id int64) (contactsdomain.Organization, error) {
	for _, o := range m.orgs {
		if o.ID == id {
			return o, nil
		}
	}
	return contactsdomain.Organization{}, contactsdomain.ErrInvalidOrganizationInput
}
func (m *mockOrganizationRepo) Update(ctx context.Context, o contactsdomain.Organization) (contactsdomain.Organization, error) {
	if o.Name == "" {
		return contactsdomain.Organization{}, contactsdomain.ErrInvalidOrganizationInput
	}
	return o, nil
}
func (m *mockOrganizationRepo) Delete(ctx context.Context, id int64) error {
	return nil
}

type mockIdentityOrgRepo struct {
	orgs []identitydomain.Organization
}

func (m *mockIdentityOrgRepo) List(ctx context.Context) ([]identitydomain.Organization, error) {
	return m.orgs, nil
}
func (m *mockIdentityOrgRepo) ListParentsEligible(ctx context.Context, currentOrgID string) ([]identitydomain.Organization, error) {
	var result []identitydomain.Organization
	for _, o := range m.orgs {
		if o.ID != currentOrgID {
			result = append(result, o)
		}
	}
	return result, nil
}
func (m *mockIdentityOrgRepo) Create(ctx context.Context, o identitydomain.Organization) (identitydomain.Organization, error) {
	m.orgs = append(m.orgs, o)
	return o, nil
}
func (m *mockIdentityOrgRepo) FindByID(ctx context.Context, id string) (identitydomain.Organization, error) {
	for _, o := range m.orgs {
		if o.ID == id {
			return o, nil
		}
	}
	return identitydomain.Organization{}, identitydomain.ErrOrganizationNotFound
}
func (m *mockIdentityOrgRepo) Update(ctx context.Context, o identitydomain.Organization) (identitydomain.Organization, error) {
	return o, nil
}
func (m *mockIdentityOrgRepo) Delete(ctx context.Context, id string) error {
	return nil
}
func (m *mockIdentityOrgRepo) GetBreadcrumb(ctx context.Context, id string) (identitydomain.OrgBreadcrumb, error) {
	var target *identitydomain.Organization
	byID := make(map[string]identitydomain.Organization)
	for i := range m.orgs {
		byID[m.orgs[i].ID] = m.orgs[i]
		if m.orgs[i].ID == id {
			target = &m.orgs[i]
		}
	}
	if target == nil {
		return nil, identitydomain.ErrOrganizationNotFound
	}
	var chain identitydomain.OrgBreadcrumb
	curr := target
	visited := make(map[string]bool)
	for curr != nil && !visited[curr.ID] {
		visited[curr.ID] = true
		chain = append(identitydomain.OrgBreadcrumb{{
			ID:   curr.ID,
			Name: curr.Name,
			Type: curr.Type,
		}}, chain...)
		if curr.ParentID == nil || *curr.ParentID == "" {
			break
		}
		parent, ok := byID[*curr.ParentID]
		if !ok {
			break
		}
		curr = &parent
	}
	return chain, nil
}

type mockProjectRepo struct {
	projects []projectsdomain.Project
}

func (m *mockProjectRepo) List(ctx context.Context) ([]projectsdomain.Project, error) {
	return m.projects, nil
}
func (m *mockProjectRepo) Create(ctx context.Context, p projectsdomain.Project) (projectsdomain.Project, error) {
	if strings.TrimSpace(p.Name) == "" {
		return projectsdomain.Project{}, projectsdomain.ErrInvalidProject
	}
	p.ID = int64(len(m.projects) + 1)
	m.projects = append(m.projects, p)
	return p, nil
}
func (m *mockProjectRepo) FindByID(ctx context.Context, id int64) (projectsdomain.Project, error) {
	for _, p := range m.projects {
		if p.ID == id {
			return p, nil
		}
	}
	return projectsdomain.Project{}, projectsdomain.ErrInvalidProject
}
func (m *mockProjectRepo) Update(ctx context.Context, p projectsdomain.Project) (projectsdomain.Project, error) {
	if strings.TrimSpace(p.Name) == "" {
		return projectsdomain.Project{}, projectsdomain.ErrInvalidProject
	}
	return p, nil
}
func (m *mockProjectRepo) Delete(ctx context.Context, id int64) error {
	return nil
}

type mockMetadataTypeRepo struct {
	types []classificationdomain.MetadataType
}

func (m *mockMetadataTypeRepo) List(ctx context.Context) ([]classificationdomain.MetadataType, error) {
	return m.types, nil
}
func (m *mockMetadataTypeRepo) ListForEntity(ctx context.Context, e string) ([]classificationdomain.MetadataType, error) {
	return m.types, nil
}
func (m *mockMetadataTypeRepo) ListChildren(ctx context.Context, parentID *string, entityType string) ([]classificationdomain.MetadataType, error) {
	var res []classificationdomain.MetadataType
	pVal := ""
	if parentID != nil {
		pVal = *parentID
	}
	for _, t := range m.types {
		if t.ParentIDValue() == pVal {
			res = append(res, t)
		}
	}
	return res, nil
}
func (m *mockMetadataTypeRepo) Create(ctx context.Context, mt classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
	mt.ID = int64(len(m.types) + 1)
	m.types = append(m.types, mt)
	return mt, nil
}
func (m *mockMetadataTypeRepo) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataType, error) {
	for _, t := range m.types {
		if t.ID == id {
			return t, nil
		}
	}
	return classificationdomain.MetadataType{}, nil
}
func (m *mockMetadataTypeRepo) Update(ctx context.Context, mt classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
	return mt, nil
}
func (m *mockMetadataTypeRepo) Delete(ctx context.Context, id int64) error {
	return nil
}

type mockMetadataCategoryRepo struct {
	categories []classificationdomain.MetadataCategory
}

func (m *mockMetadataCategoryRepo) List(ctx context.Context) ([]classificationdomain.MetadataCategory, error) {
	return m.categories, nil
}
func (m *mockMetadataCategoryRepo) ListForEntity(ctx context.Context, e string) ([]classificationdomain.MetadataCategory, error) {
	return m.categories, nil
}
func (m *mockMetadataCategoryRepo) ListByParent(ctx context.Context, parentID int64) ([]classificationdomain.MetadataCategory, error) {
	var res []classificationdomain.MetadataCategory
	for _, c := range m.categories {
		if c.ParentIDInt64() == parentID {
			res = append(res, c)
		}
	}
	return res, nil
}
func (m *mockMetadataCategoryRepo) ListChildren(ctx context.Context, parentID *string, entityType string) ([]classificationdomain.MetadataCategory, error) {
	var res []classificationdomain.MetadataCategory
	pVal := ""
	if parentID != nil {
		pVal = *parentID
	}
	for _, c := range m.categories {
		if c.ParentIDValue() == pVal {
			res = append(res, c)
		}
	}
	return res, nil
}
func (m *mockMetadataCategoryRepo) Create(ctx context.Context, mc classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error) {
	mc.ID = int64(len(m.categories) + 1)
	m.categories = append(m.categories, mc)
	return mc, nil
}
func (m *mockMetadataCategoryRepo) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataCategory, error) {
	for _, c := range m.categories {
		if c.ID == id {
			return c, nil
		}
	}
	return classificationdomain.MetadataCategory{}, nil
}
func (m *mockMetadataCategoryRepo) Update(ctx context.Context, mc classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error) {
	return mc, nil
}
func (m *mockMetadataCategoryRepo) Delete(ctx context.Context, id int64) error {
	return nil
}

type mockMetadataTagRepo struct {
	tags []classificationdomain.MetadataTag
}

func (m *mockMetadataTagRepo) List(ctx context.Context) ([]classificationdomain.MetadataTag, error) {
	return m.tags, nil
}
func (m *mockMetadataTagRepo) ListForEntity(ctx context.Context, e string) ([]classificationdomain.MetadataTag, error) {
	return m.tags, nil
}
func (m *mockMetadataTagRepo) Create(ctx context.Context, mt classificationdomain.MetadataTag) (classificationdomain.MetadataTag, error) {
	mt.ID = int64(len(m.tags) + 1)
	m.tags = append(m.tags, mt)
	return mt, nil
}
func (m *mockMetadataTagRepo) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataTag, error) {
	for _, t := range m.tags {
		if t.ID == id {
			return t, nil
		}
	}
	return classificationdomain.MetadataTag{}, nil
}
func (m *mockMetadataTagRepo) Update(ctx context.Context, mt classificationdomain.MetadataTag) (classificationdomain.MetadataTag, error) {
	return mt, nil
}
func (m *mockMetadataTagRepo) Delete(ctx context.Context, id int64) error {
	return nil
}
func (m *mockMetadataTagRepo) AddTagToEntity(ctx context.Context, e string, eid, tid int64) error {
	return nil
}
func (m *mockMetadataTagRepo) RemoveTagFromEntity(ctx context.Context, e string, eid, tid int64) error {
	return nil
}
func (m *mockMetadataTagRepo) FindEntityTags(ctx context.Context, e string, eid int64) ([]classificationdomain.MetadataTag, error) {
	return m.tags, nil
}
func (m *mockMetadataTagRepo) FindEntitiesWithTag(ctx context.Context, e string, tid int64) ([]int64, error) {
	return []int64{1}, nil
}
type mockClassificationCategoryFieldRepo struct {
	defs []classificationdomain.FieldDefinition
}

func (m *mockClassificationCategoryFieldRepo) Create(ctx context.Context, fd *classificationdomain.FieldDefinition) error {
	fd.ID = int64(len(m.defs) + 1)
	m.defs = append(m.defs, *fd)
	return nil
}
func (m *mockClassificationCategoryFieldRepo) Update(ctx context.Context, fd *classificationdomain.FieldDefinition) error {
	return nil
}
func (m *mockClassificationCategoryFieldRepo) Delete(ctx context.Context, id int64) error {
	return nil
}
func (m *mockClassificationCategoryFieldRepo) FindByID(ctx context.Context, id int64) (*classificationdomain.FieldDefinition, error) {
	return &classificationdomain.FieldDefinition{ID: id, CategoryID: 1, FieldKey: "power_watts", Label: "Puissance", FieldType: classificationdomain.FieldTypeInt}, nil
}
func (m *mockClassificationCategoryFieldRepo) ListByCategoryID(ctx context.Context, categoryID int64) ([]classificationdomain.FieldDefinition, error) {
	return m.defs, nil
}
func (m *mockClassificationCategoryFieldRepo) Reorder(ctx context.Context, categoryID int64, fieldIDs []int64) error {
	return nil
}
type mockAppSyncRepo struct {
	logs []syncdomain.SyncLog
}

func (m *mockAppSyncRepo) Create(ctx context.Context, log *syncdomain.SyncLog) error {
	m.logs = append(m.logs, *log)
	return nil
}
func (m *mockAppSyncRepo) List(ctx context.Context, limit int) ([]syncdomain.SyncLog, error) {
	return m.logs, nil
}
func (m *mockAppSyncRepo) GetLatest(ctx context.Context) (*syncdomain.SyncLog, error) {
	if len(m.logs) == 0 {
		return nil, nil
	}
	return &m.logs[0], nil
}
func (m *mockAppSyncRepo) Get(ctx context.Context, key string) (string, error) {
	return "", nil
}
func (m *mockAppSyncRepo) Set(ctx context.Context, key, value string) error {
	return nil
}
func (m *mockAppSyncRepo) GetLastSyncedAt(ctx context.Context) (time.Time, error) {
	return time.Time{}, nil
}
func (m *mockAppSyncRepo) SetLastSyncedAt(ctx context.Context, t time.Time) error {
	return nil
}
func (m *mockAppSyncRepo) ExportChangesSince(ctx context.Context, since time.Time) (*syncdomain.SyncPayload, error) {
	return &syncdomain.SyncPayload{Timestamp: time.Now().UTC()}, nil
}
func (m *mockAppSyncRepo) ApplyIncomingChanges(ctx context.Context, payload *syncdomain.SyncPayload) (int, error) {
	return 0, nil
}

type mockRevisionSubjectRepo struct {
	subjects []notesdomain.RevisionSubject
}

func (m *mockRevisionSubjectRepo) Create(ctx context.Context, subject notesdomain.RevisionSubject) (notesdomain.RevisionSubject, error) {
	subject.ID = int64(len(m.subjects) + 1)
	m.subjects = append(m.subjects, subject)
	return subject, nil
}

func (m *mockRevisionSubjectRepo) FindByID(ctx context.Context, id int64) (notesdomain.RevisionSubject, error) {
	for _, s := range m.subjects {
		if s.ID == id {
			return s, nil
		}
	}
	return notesdomain.RevisionSubject{}, notesdomain.ErrSubjectNotFound
}

func (m *mockRevisionSubjectRepo) Update(ctx context.Context, subject notesdomain.RevisionSubject) (notesdomain.RevisionSubject, error) {
	for i, s := range m.subjects {
		if s.ID == subject.ID {
			m.subjects[i] = subject
			return subject, nil
		}
	}
	return notesdomain.RevisionSubject{}, notesdomain.ErrSubjectNotFound
}

func (m *mockRevisionSubjectRepo) Delete(ctx context.Context, id int64) error {
	for i, s := range m.subjects {
		if s.ID == id {
			now := time.Now()
			m.subjects[i].DeletedAt = &now
			return nil
		}
	}
	return notesdomain.ErrSubjectNotFound
}

func (m *mockRevisionSubjectRepo) List(ctx context.Context) ([]notesdomain.RevisionSubject, error) {
	var res []notesdomain.RevisionSubject
	for _, s := range m.subjects {
		if s.DeletedAt == nil {
			res = append(res, s)
		}
	}
	return res, nil
}

type mockRevisionCardRepo struct {
	cards []notesdomain.RevisionCard
}

func (m *mockRevisionCardRepo) Create(ctx context.Context, card notesdomain.RevisionCard) (notesdomain.RevisionCard, error) {
	card.ID = int64(len(m.cards) + 1)
	m.cards = append(m.cards, card)
	return card, nil
}

func (m *mockRevisionCardRepo) FindByID(ctx context.Context, id int64) (notesdomain.RevisionCard, error) {
	for _, c := range m.cards {
		if c.ID == id {
			return c, nil
		}
	}
	return notesdomain.RevisionCard{}, notesdomain.ErrCardNotFound
}

func (m *mockRevisionCardRepo) Update(ctx context.Context, card notesdomain.RevisionCard) (notesdomain.RevisionCard, error) {
	for i, c := range m.cards {
		if c.ID == card.ID {
			m.cards[i] = card
			return card, nil
		}
	}
	return notesdomain.RevisionCard{}, notesdomain.ErrCardNotFound
}

func (m *mockRevisionCardRepo) Delete(ctx context.Context, id int64) error {
	for i, c := range m.cards {
		if c.ID == id {
			now := time.Now()
			m.cards[i].DeletedAt = &now
			return nil
		}
	}
	return notesdomain.ErrCardNotFound
}

func (m *mockRevisionCardRepo) ListBySubject(ctx context.Context, subjectID int64) ([]notesdomain.RevisionCard, error) {
	var res []notesdomain.RevisionCard
	for _, c := range m.cards {
		if c.DeletedAt == nil && c.SubjectID == subjectID {
			res = append(res, c)
		}
	}
	return res, nil
}

func (m *mockRevisionCardRepo) ListForRevision(ctx context.Context, subjectID int64) ([]notesdomain.RevisionCard, error) {
	return m.ListBySubject(ctx, subjectID)
}

func (m *mockRevisionCardRepo) ListByBook(ctx context.Context, bookID string) ([]notesdomain.RevisionCard, error) {
	var res []notesdomain.RevisionCard
	for _, c := range m.cards {
		if c.DeletedAt == nil && c.BookID != nil && *c.BookID == bookID {
			res = append(res, c)
		}
	}
	return res, nil
}

func (m *mockRevisionCardRepo) ListForRevisionByBook(ctx context.Context, bookID string) ([]notesdomain.RevisionCard, error) {
	return m.ListByBook(ctx, bookID)
}

func (m *mockRevisionCardRepo) CountByBook(ctx context.Context, bookID string) (int, error) {
	list, _ := m.ListByBook(ctx, bookID)
	return len(list), nil
}

type mockShoppingRepo struct {
	items []practicaldomain.ShoppingItem
	runs  []practicaldomain.ShoppingRun
}

func (m *mockShoppingRepo) GetOrCreateItem(ctx context.Context, name, defaultCategory string) (*practicaldomain.ShoppingItem, error) {
	for i, it := range m.items {
		if strings.EqualFold(it.Name, name) {
			return &m.items[i], nil
		}
	}
	item := practicaldomain.ShoppingItem{
		ID:              int64(len(m.items) + 1),
		Name:            name,
		DefaultCategory: defaultCategory,
	}
	m.items = append(m.items, item)
	return &item, nil
}

func (m *mockShoppingRepo) ListItems(ctx context.Context) ([]practicaldomain.ShoppingItem, error) {
	return m.items, nil
}

func (m *mockShoppingRepo) GetOrCreateActiveRun(ctx context.Context) (*practicaldomain.ShoppingRun, error) {
	for i, r := range m.runs {
		if r.Status == practicaldomain.StatusPending {
			return &m.runs[i], nil
		}
	}
	run := practicaldomain.ShoppingRun{
		ID:     int64(len(m.runs) + 1),
		Status: practicaldomain.StatusPending,
		Items:  []practicaldomain.ShoppingRunItem{},
	}
	m.runs = append(m.runs, run)
	return &m.runs[len(m.runs)-1], nil
}

func (m *mockShoppingRepo) AddItemToActiveRun(ctx context.Context, item *practicaldomain.ShoppingRunItem) (*practicaldomain.ShoppingRunItem, error) {
	active, err := m.GetOrCreateActiveRun(ctx)
	if err != nil {
		return nil, err
	}
	item.ID = int64(len(active.Items) + 1)
	item.RunID = active.ID
	active.Items = append(active.Items, *item)
	return item, nil
}

func (m *mockShoppingRepo) ToggleRunItem(ctx context.Context, runItemID int64) (*practicaldomain.ShoppingRunItem, error) {
	active, err := m.GetOrCreateActiveRun(ctx)
	if err != nil {
		return nil, err
	}
	for i, it := range active.Items {
		if it.ID == runItemID {
			active.Items[i].IsChecked = !active.Items[i].IsChecked
			return &active.Items[i], nil
		}
	}
	return nil, practicaldomain.ErrRunItemNotFound
}

func (m *mockShoppingRepo) RemoveRunItem(ctx context.Context, runItemID int64) error {
	active, err := m.GetOrCreateActiveRun(ctx)
	if err != nil {
		return err
	}
	for i, it := range active.Items {
		if it.ID == runItemID {
			active.Items = append(active.Items[:i], active.Items[i+1:]...)
			return nil
		}
	}
	return practicaldomain.ErrRunItemNotFound
}

func (m *mockShoppingRepo) CompleteActiveRun(ctx context.Context) (*practicaldomain.ShoppingRun, error) {
	active, err := m.GetOrCreateActiveRun(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	active.Status = practicaldomain.StatusCompleted
	active.CompletedAt = &now

	newRun := practicaldomain.ShoppingRun{
		ID:     int64(len(m.runs) + 1),
		Status: practicaldomain.StatusPending,
		Items:  []practicaldomain.ShoppingRunItem{},
	}

	var checked []practicaldomain.ShoppingRunItem
	for _, it := range active.Items {
		if it.IsChecked {
			checked = append(checked, it)
		} else {
			it.RunID = newRun.ID
			it.IsChecked = false
			newRun.Items = append(newRun.Items, it)
		}
	}
	active.Items = checked
	m.runs = append(m.runs, newRun)
	return active, nil
}

func (m *mockShoppingRepo) ListCompletedRuns(ctx context.Context) ([]practicaldomain.ShoppingRun, error) {
	var res []practicaldomain.ShoppingRun
	for _, r := range m.runs {
		if r.Status == practicaldomain.StatusCompleted {
			res = append(res, r)
		}
	}
	return res, nil
}

func (m *mockShoppingRepo) GetRunByID(ctx context.Context, id int64) (*practicaldomain.ShoppingRun, error) {
	for _, r := range m.runs {
		if r.ID == id {
			return &r, nil
		}
	}
	return nil, practicaldomain.ErrRunNotFound
}

type mockDocumentRepo struct {
	docs []documentsdomain.Document
}

func (m *mockDocumentRepo) Create(ctx context.Context, doc *documentsdomain.Document) error {
	m.docs = append(m.docs, *doc)
	return nil
}
func (m *mockDocumentRepo) Update(ctx context.Context, doc *documentsdomain.Document) error {
	for i, d := range m.docs {
		if d.ID == doc.ID {
			m.docs[i] = *doc
			return nil
		}
	}
	return documentsdomain.ErrDocumentNotFound
}
func (m *mockDocumentRepo) GetByID(ctx context.Context, id string) (*documentsdomain.Document, error) {
	for _, d := range m.docs {
		if d.ID == id {
			return &d, nil
		}
	}
	return nil, documentsdomain.ErrDocumentNotFound
}
func (m *mockDocumentRepo) ListByType(ctx context.Context, fileType documentsdomain.FileType) ([]documentsdomain.Document, error) {
	var res []documentsdomain.Document
	for _, d := range m.docs {
		if d.FileType == fileType {
			res = append(res, d)
		}
	}
	return res, nil
}
func (m *mockDocumentRepo) ListAll(ctx context.Context) ([]documentsdomain.Document, error) {
	return m.docs, nil
}
func (m *mockDocumentRepo) Delete(ctx context.Context, id string) error {
	for i, d := range m.docs {
		if d.ID == id {
			m.docs = append(m.docs[:i], m.docs[i+1:]...)
			return nil
		}
	}
	return documentsdomain.ErrDocumentNotFound
}
func (m *mockDocumentRepo) CreateVariant(ctx context.Context, variant *documentsdomain.DocumentVariant) error {
	return nil
}
func (m *mockDocumentRepo) GetVariantsByDocumentID(ctx context.Context, documentID string) ([]documentsdomain.DocumentVariant, error) {
	return nil, nil
}
func (m *mockDocumentRepo) GetVariant(ctx context.Context, documentID string, variantType documentsdomain.VariantType) (*documentsdomain.DocumentVariant, error) {
	return nil, documentsdomain.ErrDocumentVariantNotFound
}

func (m *mockDocumentRepo) CreateGallery(ctx context.Context, gallery *documentsdomain.Gallery) error {
	return nil
}
func (m *mockDocumentRepo) UpdateGallery(ctx context.Context, gallery *documentsdomain.Gallery) error {
	return nil
}
func (m *mockDocumentRepo) GetGalleryByID(ctx context.Context, id string) (*documentsdomain.Gallery, error) {
	return &documentsdomain.Gallery{ID: id, Title: "Test Gallery"}, nil
}
func (m *mockDocumentRepo) ListGalleries(ctx context.Context) ([]documentsdomain.Gallery, error) {
	return []documentsdomain.Gallery{{ID: "gal-1", Title: "Test Gallery"}}, nil
}
func (m *mockDocumentRepo) DeleteGallery(ctx context.Context, id string) error {
	return nil
}
func (m *mockDocumentRepo) SetGalleryCover(ctx context.Context, galleryID, documentID string) error {
	return nil
}
func (m *mockDocumentRepo) ListImagesByGalleryID(ctx context.Context, galleryID string) ([]documentsdomain.Document, error) {
	return nil, nil
}

type mockAudioRepo struct {
	tracks []documentsdomain.AudioTrack
}

func (m *mockAudioRepo) CreateTrack(ctx context.Context, track *documentsdomain.AudioTrack) error {
	m.tracks = append(m.tracks, *track)
	return nil
}
func (m *mockAudioRepo) GetTrackByID(ctx context.Context, id string) (*documentsdomain.AudioTrack, error) {
	for _, t := range m.tracks {
		if t.ID == id {
			return &t, nil
		}
	}
	return nil, sql.ErrNoRows
}
func (m *mockAudioRepo) GetTrackByDocumentID(ctx context.Context, docID string) (*documentsdomain.AudioTrack, error) {
	for _, t := range m.tracks {
		if t.DocumentID == docID {
			return &t, nil
		}
	}
	return nil, sql.ErrNoRows
}
func (m *mockAudioRepo) ListTracks(ctx context.Context, kind documentsdomain.AudioTrackKind) ([]documentsdomain.AudioTrack, error) {
	if kind != "" {
		var res []documentsdomain.AudioTrack
		for _, t := range m.tracks {
			if t.Kind == kind {
				res = append(res, t)
			}
		}
		return res, nil
	}
	return m.tracks, nil
}
func (m *mockAudioRepo) ListTracksByAlbum(ctx context.Context, albumID string) ([]documentsdomain.AudioTrack, error) {
	var res []documentsdomain.AudioTrack
	for _, t := range m.tracks {
		if t.AlbumID == albumID || t.Album == albumID {
			res = append(res, t)
		}
	}
	return res, nil
}
func (m *mockAudioRepo) ListTracksByArtist(ctx context.Context, artistPersonID int64) ([]documentsdomain.AudioTrack, error) {
	var res []documentsdomain.AudioTrack
	for _, t := range m.tracks {
		if t.ArtistPersonID == artistPersonID {
			res = append(res, t)
		}
	}
	return res, nil
}
func (m *mockAudioRepo) UpdateTrack(ctx context.Context, track *documentsdomain.AudioTrack) error {
	for i, t := range m.tracks {
		if t.ID == track.ID {
			m.tracks[i] = *track
			return nil
		}
	}
	return nil
}
func (m *mockAudioRepo) DeleteTrack(ctx context.Context, id string) error {
	for i, t := range m.tracks {
		if t.ID == id {
			m.tracks = append(m.tracks[:i], m.tracks[i+1:]...)
			return nil
		}
	}
	return nil
}

type mockAlbumRepo struct {
	albums []documentsdomain.MusicAlbum
}

func (m *mockAlbumRepo) CreateAlbum(ctx context.Context, album *documentsdomain.MusicAlbum) error {
	m.albums = append(m.albums, *album)
	return nil
}
func (m *mockAlbumRepo) GetAlbumByID(ctx context.Context, id string) (*documentsdomain.MusicAlbum, error) {
	for _, a := range m.albums {
		if a.ID == id {
			return &a, nil
		}
	}
	return nil, documentsdomain.ErrAlbumNotFound
}
func (m *mockAlbumRepo) FindAlbumByTitleAndArtist(ctx context.Context, title string, artistPersonID int64) (*documentsdomain.MusicAlbum, error) {
	for _, a := range m.albums {
		if strings.EqualFold(a.Title, title) && (artistPersonID == 0 || a.ArtistPersonID == artistPersonID) {
			return &a, nil
		}
	}
	return nil, documentsdomain.ErrAlbumNotFound
}
func (m *mockAlbumRepo) ListAlbums(ctx context.Context) ([]documentsdomain.MusicAlbum, error) {
	return m.albums, nil
}
func (m *mockAlbumRepo) ListAlbumsByArtist(ctx context.Context, artistPersonID int64) ([]documentsdomain.MusicAlbum, error) {
	var res []documentsdomain.MusicAlbum
	for _, a := range m.albums {
		if a.ArtistPersonID == artistPersonID {
			res = append(res, a)
		}
	}
	return res, nil
}
func (m *mockAlbumRepo) UpdateAlbum(ctx context.Context, album *documentsdomain.MusicAlbum) error {
	for i, a := range m.albums {
		if a.ID == album.ID {
			m.albums[i] = *album
			return nil
		}
	}
	return nil
}
func (m *mockAlbumRepo) DeleteAlbum(ctx context.Context, id string) error {
	for i, a := range m.albums {
		if a.ID == id {
			m.albums = append(m.albums[:i], m.albums[i+1:]...)
			return nil
		}
	}
	return nil
}

type mockEntryAudioRepo struct {
	attachments []documentsdomain.EntryAudioAttachment
}

func (m *mockEntryAudioRepo) CreateAttachment(ctx context.Context, att *documentsdomain.EntryAudioAttachment) error {
	m.attachments = append(m.attachments, *att)
	return nil
}
func (m *mockEntryAudioRepo) ListAttachmentsByEntry(ctx context.Context, entryID int64) ([]documentsdomain.EntryAudioAttachment, error) {
	var res []documentsdomain.EntryAudioAttachment
	for _, a := range m.attachments {
		if a.EntryID == entryID {
			res = append(res, a)
		}
	}
	return res, nil
}
func (m *mockEntryAudioRepo) DeleteAttachment(ctx context.Context, id string) error {
	for i, a := range m.attachments {
		if a.ID == id {
			m.attachments = append(m.attachments[:i], m.attachments[i+1:]...)
			return nil
		}
	}
	return nil
}
func (m *mockEntryAudioRepo) DeleteAttachmentByDocAndEntry(ctx context.Context, entryID int64, docID string) error {
	return nil
}

func setupTestMux(t *testing.T) http.Handler {
	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	staticH, err := staticHandler()
	if err != nil {
		t.Fatalf("failed to create staticHandler: %v", err)
	}

	taskSvc := projectsapp.NewTaskService(&mockTaskRepo{tasks: []projectsdomain.Task{{ID: 1, Title: "Existing Task"}}})
	personSvc := contactsapp.NewPersonService(&mockPersonRepo{persons: []contactsdomain.Person{{ID: 1, FirstName: "Alice", LastName: "Smith"}}})
	projSvc := projectsapp.NewProjectService(&mockProjectRepo{projects: []projectsdomain.Project{{ID: 1, Name: "Project A"}}})
	typeSvc := classificationapp.NewMetadataTypeService(&mockMetadataTypeRepo{types: []classificationdomain.MetadataType{{ID: 1, Name: "Type A"}}})
	catSvc := classificationapp.NewMetadataCategoryService(&mockMetadataCategoryRepo{categories: []classificationdomain.MetadataCategory{{ID: 1, Name: "Cat A"}}})
	tagSvc := classificationapp.NewMetadataTagService(&mockMetadataTagRepo{tags: []classificationdomain.MetadataTag{{ID: 1, Name: "Tag A"}}})
	catFieldSvc := classificationapp.NewCategoryFieldService(&mockClassificationCategoryFieldRepo{
		defs: []classificationdomain.FieldDefinition{{ID: 1, CategoryID: 1, FieldKey: "power_watts", Label: "Puissance", FieldType: classificationdomain.FieldTypeInt, Options: []string{}}},
	})
	tbSvc := agendaapp.NewTimeBlockService(&mockTimeBlockRepo{tbs: []agendadomain.TimeBlock{{ID: 1, Title: "Existing TB", StartTime: time.Now(), EndTime: time.Now().Add(time.Hour)}}})
	kEntryRepo := &mockKnowledgeEntryRepo{entries: []notesdomain.KnowledgeEntry{{ID: 1, Title: "Knowledge 1", Summary: "Summary 1"}}}
	kFieldDefRepo := &mockKnowledgeFieldDefRepo{defs: []notesdomain.CategoryFieldDefinition{{ID: 1, CategoryID: 1, Key: "power", Label: "Power", DataType: notesdomain.DataTypeInt}}}
	kPropRepo := &mockKnowledgePropertyRepo{props: []notesdomain.EntryPropertyValue{{ID: 1, EntryID: 1, Key: "power", Value: "100", DataType: notesdomain.DataTypeInt}}}
	kLinkRepo := &mockKnowledgeLinkRepo{links: []notesdomain.KnowledgeLink{{ID: 1, SourceID: 1, TargetType: "person", TargetID: 1, RelationType: "used_by"}}}
	kCourseRepo := &mockKnowledgeCourseRepo{}
	kSvc := notesapp.NewKnowledgeService(kEntryRepo, kFieldDefRepo, kPropRepo, kLinkRepo, kCourseRepo)

	subjRepo := &mockRevisionSubjectRepo{
		subjects: []notesdomain.RevisionSubject{
			{ID: 1, Title: "Sujet 1", Color: "#4f46e5", CardCount: 1},
		},
	}
	revRepo := &mockRevisionCardRepo{
		cards: []notesdomain.RevisionCard{
			{ID: 1, SubjectID: 1, Title: "Carte 1", Format: notesdomain.CardFormatTwoSteps, Step1Content: "Réponse 1"},
		},
	}
	revSvc := notesapp.NewRevisionService(subjRepo, revRepo)

	knowledgeDB, err := sqlite.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite for knowledge: %v", err)
	}
	t.Cleanup(func() { _ = knowledgeDB.Close() })
	if err := sqlite.EnsureAllSchemas(context.Background(), knowledgeDB); err != nil {
		t.Fatalf("failed to ensure all schemas: %v", err)
	}
	kEntryRepoStructured := knowledgesqlite.NewKnowledgeEntryRepository(knowledgeDB)
	kHierRepoStructured := knowledgesqlite.NewKnowledgeHierarchyRepository(knowledgeDB)
	kDomainRepoStructured := knowledgesqlite.NewKnowledgeDomainRepository(knowledgeDB)
	_, _ = knowledgeDB.ExecContext(context.Background(), `INSERT INTO knowledge_domains (id, title, slug, color) VALUES ('dom-test-1', 'Musique', 'musique', '#4f46e5')`)
	structuredKnowledgeSvc := knowledgeapp.NewKnowledgeService(kEntryRepoStructured, kHierRepoStructured).WithDomainRepository(kDomainRepoStructured)

	syncRepo := &mockAppSyncRepo{}
	syncSvc := syncapp.NewSyncService(syncRepo, syncRepo, syncRepo, nil, syncapp.SyncConfig{Mode: "hub"})

	shopRepo := &mockShoppingRepo{
		runs: []practicaldomain.ShoppingRun{
			{
				ID:     1,
				Status: practicaldomain.StatusPending,
				Items: []practicaldomain.ShoppingRunItem{
					{ID: 1, RunID: 1, ItemName: "Pain", Quantity: 1},
				},
			},
			{
				ID:     2,
				Status: practicaldomain.StatusCompleted,
				Items: []practicaldomain.ShoppingRunItem{
					{ID: 2, RunID: 2, ItemName: "Lait", Quantity: 1, IsChecked: true},
				},
			},
		},
	}
	shopSvc := practicalapp.NewShoppingService(shopRepo)

	docRepo := &mockDocumentRepo{
		docs: []documentsdomain.Document{
			{ID: "doc-1", Title: "Guide PDF", FileType: documentsdomain.FileTypePDF, OriginalFilename: "guide.pdf", FilePath: "/tmp/guide.pdf"},
			{ID: "doc-2", Title: "Image Test", FileType: documentsdomain.FileTypeImage, OriginalFilename: "test.png", FilePath: "/tmp/test.png"},
			{ID: "doc-3", Title: "Audio Track", FileType: documentsdomain.FileTypeAudio, OriginalFilename: "track.mp3", FilePath: "/tmp/track.mp3"},
		},
	}
	docResizer := documentsdomain.NewDefaultImageResizer()
	docSvc := documentsapp.NewDocumentService(docRepo, docResizer, t.TempDir())

	audioRepo := &mockAudioRepo{
		tracks: []documentsdomain.AudioTrack{
			{ID: "track-1", DocumentID: "doc-3", Kind: documentsdomain.KindMusic, Title: "Audio Track", Artist: "Test Artist", Album: "Test Album", DurationSeconds: 180},
		},
	}
	albumRepo := &mockAlbumRepo{
		albums: []documentsdomain.MusicAlbum{
			{ID: "album-1", Title: "Test Album", ReleaseYear: 2026, Genre: "Rock"},
		},
	}
	entryAudioRepo := &mockEntryAudioRepo{}
	tagExtractor := documentsaudio.NewTagExtractor()
	audioSvc := documentsapp.NewAudioService(docRepo, audioRepo, albumRepo, &mockPersonRepo{persons: []contactsdomain.Person{{ID: 1, FirstName: "Alice", LastName: "Smith"}}}, entryAudioRepo, docResizer, tagExtractor, t.TempDir())

	userRepo := &mockAppUserRepo{users: make(map[string]*authdomain.User)}
	devRepo := &mockAppDeviceRepo{devices: make(map[string]*authdomain.Device)}
	sessRepo := &mockAppSessionRepo{sessions: make(map[string]*authdomain.Session)}
	authSvc := authapp.NewAuthService(userRepo, devRepo, sessRepo)

	ctx := context.Background()
	_, _ = authSvc.BootstrapDevice(ctx, "test-device-key", "Test Device")
	_, _ = authSvc.BootstrapAdmin(ctx, "testadmin", "password123")
	sess, _, _, _ := authSvc.Authenticate(ctx, "testadmin", "password123", "test-device-key")

	identityOrgRepo := &mockIdentityOrgRepo{
		orgs: []identitydomain.Organization{
			{ID: "1", Name: "Acme Corp", Type: identitydomain.OrgTypeCompany},
		},
	}
	identityOrgSvc := identityapp.NewOrganizationService(identityOrgRepo)

	handler := buildMux(renderer, staticH, taskSvc, personSvc, identityOrgSvc, projSvc, typeSvc, catSvc, tagSvc, catFieldSvc, tbSvc, kSvc, revSvc, structuredKnowledgeSvc, shopSvc, syncSvc, docSvc, audioSvc, authSvc)

	return &authInjectingHandler{
		handler: handler,
		devKey:  "test-device-key",
		sessID:  sess.ID,
	}
}

type authInjectingHandler struct {
	handler http.Handler
	devKey  string
	sessID  string
}

func (a *authInjectingHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Test-No-Auth") != "true" {
		if _, err := r.Cookie("adytum_device"); err != nil {
			r.AddCookie(&http.Cookie{Name: "adytum_device", Value: a.devKey})
		}
		if _, err := r.Cookie("adytum_session"); err != nil {
			r.AddCookie(&http.Cookie{Name: "adytum_session", Value: a.sessID})
		}
	}
	a.handler.ServeHTTP(w, r)
}

type mockAppUserRepo struct {
	users map[string]*authdomain.User
}

func (r *mockAppUserRepo) Create(ctx context.Context, u *authdomain.User) error { r.users[u.ID] = u; return nil }
func (r *mockAppUserRepo) GetByID(ctx context.Context, id string) (*authdomain.User, error) {
	if u, ok := r.users[id]; ok { return u, nil }
	return nil, authdomain.ErrUserNotFound
}
func (r *mockAppUserRepo) GetByUsername(ctx context.Context, un string) (*authdomain.User, error) {
	for _, u := range r.users {
		if u.Username == un { return u, nil }
	}
	return nil, authdomain.ErrUserNotFound
}
func (r *mockAppUserRepo) Update(ctx context.Context, u *authdomain.User) error { r.users[u.ID] = u; return nil }
func (r *mockAppUserRepo) Count(ctx context.Context) (int, error) { return len(r.users), nil }

type mockAppDeviceRepo struct {
	devices map[string]*authdomain.Device
}

func (r *mockAppDeviceRepo) Create(ctx context.Context, d *authdomain.Device) error { r.devices[d.ID] = d; return nil }
func (r *mockAppDeviceRepo) GetByID(ctx context.Context, id string) (*authdomain.Device, error) {
	if d, ok := r.devices[id]; ok { return d, nil }
	return nil, authdomain.ErrDeviceNotFound
}
func (r *mockAppDeviceRepo) GetByKeyHash(ctx context.Context, kh string) (*authdomain.Device, error) {
	for _, d := range r.devices {
		if d.DeviceKeyHash == kh { return d, nil }
	}
	return nil, authdomain.ErrDeviceNotFound
}
func (r *mockAppDeviceRepo) Update(ctx context.Context, d *authdomain.Device) error { r.devices[d.ID] = d; return nil }
func (r *mockAppDeviceRepo) UpdateLastSeen(ctx context.Context, id string, ls time.Time) error { return nil }
func (r *mockAppDeviceRepo) Count(ctx context.Context) (int, error) { return len(r.devices), nil }
func (r *mockAppDeviceRepo) List(ctx context.Context) ([]authdomain.Device, error) {
	var l []authdomain.Device
	for _, d := range r.devices { l = append(l, *d) }
	return l, nil
}

type mockAppSessionRepo struct {
	sessions map[string]*authdomain.Session
}

func (r *mockAppSessionRepo) Create(ctx context.Context, s *authdomain.Session) error { r.sessions[s.ID] = s; return nil }
func (r *mockAppSessionRepo) GetByID(ctx context.Context, id string) (*authdomain.Session, error) {
	if s, ok := r.sessions[id]; ok { return s, nil }
	return nil, authdomain.ErrSessionNotFound
}
func (r *mockAppSessionRepo) Delete(ctx context.Context, id string) error { delete(r.sessions, id); return nil }
func (r *mockAppSessionRepo) DeleteExpired(ctx context.Context, now time.Time) error { return nil }
func (r *mockAppSessionRepo) DeleteByUserID(ctx context.Context, uid string) error { return nil }

func TestHealthzEndpoint(t *testing.T) {
	req := httptest.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()
	healthz(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if w.Body.String() != "ok" {
		t.Errorf("expected 'ok', got %q", w.Body.String())
	}
}

func TestAppRoutes(t *testing.T) {
	mux := setupTestMux(t)

	tests := []struct {
		name           string
		method         string
		path           string
		body           string
		contentType    string
		expectedStatus int
	}{
		{"Dashboard", "GET", "/", "", "", 200},
		{"Tasks List", "GET", "/tasks", "", "", 200},
		{"Tasks List Filtered", "GET", "/tasks?project_id=1", "", "", 200},
		{"New Task Page", "GET", "/tasks/new", "", "", 200},
		{"Edit Task Page", "GET", "/tasks/1/edit", "", "", 200},
		{"Create Task Valid", "POST", "/tasks", "title=NewTask", "application/x-www-form-urlencoded", 303},
		{"Create Task Invalid", "POST", "/tasks", "title=", "application/x-www-form-urlencoded", 422},
		{"Persons List", "GET", "/persons", "", "", 200},
		{"Persons List Filtered", "GET", "/persons?organization_id=1", "", "", 200},
		{"New Person Page", "GET", "/persons/new", "", "", 200},
		{"Edit Person Page", "GET", "/persons/1/edit", "", "", 200},
		{"Person Detail Page", "GET", "/persons/1", "", "", 200},
		{"Person Affiliations Fragment", "GET", "/persons/1/affiliations", "", "", 200},
		{"Add Person Affiliation", "POST", "/persons/1/affiliations", "organization_id=1&role_or_title=Dev", "application/x-www-form-urlencoded", 303},
		{"Create Person Invalid", "POST", "/persons", "first_name=&birth_date=1990-01-01", "application/x-www-form-urlencoded", 422},
		{"Create Person Valid Only Names", "POST", "/persons", "first_name=John&last_name=Doe", "application/x-www-form-urlencoded", 303},
		{"Organizations List", "GET", "/organizations", "", "", 200},
		{"New Organization Page", "GET", "/organizations/new", "", "", 200},
		{"Edit Organization Page", "GET", "/organizations/1/edit", "", "", 200},
		{"Organization Detail Page", "GET", "/organizations/1", "", "", 200},
		{"Organization Members Fragment", "GET", "/organizations/1/members", "", "", 200},
		{"Add Organization Member", "POST", "/organizations/1/members", "person_id=1&role_or_title=Lead", "application/x-www-form-urlencoded", 303},
		{"Organization Breadcrumb", "GET", "/identity/organizations/1/breadcrumb", "", "", 200},
		{"Organization Breadcrumb Alias", "GET", "/organizations/1/breadcrumb", "", "", 200},
		{"Organization Breadcrumb Query", "GET", "/identity/organizations/breadcrumb?organization_id=1", "", "", 200},
		{"Create Organization Valid", "POST", "/organizations", "name=Corp&kind=COMPANY", "application/x-www-form-urlencoded", 303},
		{"Create Organization Invalid", "POST", "/organizations", "name=", "application/x-www-form-urlencoded", 422},
		{"Projects List", "GET", "/projects", "", "", 200},
		{"New Project Page", "GET", "/projects/new", "", "", 200},
		{"Edit Project Page", "GET", "/projects/1/edit", "", "", 200},
		{"Create Project Valid", "POST", "/projects", "name=NewProj", "application/x-www-form-urlencoded", 303},
		{"Project Detail Page", "GET", "/projects/1", "", "", 200},
		{"Project Tasks Page", "GET", "/projects/1/tasks", "", "", 200},
		{"Metadata Types List", "GET", "/metadata/types", "", "", 200},
		{"New Metadata Type Page", "GET", "/metadata/types/new", "", "", 200},
		{"Edit Metadata Type Page", "GET", "/metadata/types/1/edit", "", "", 200},
		{"Create Metadata Type", "POST", "/metadata/types", "name=Web&applicable_entity_types=task", "application/x-www-form-urlencoded", 303},
		{"Metadata Categories List", "GET", "/metadata/categories", "", "", 200},
		{"New Metadata Category Page", "GET", "/metadata/categories/new", "", "", 200},
		{"Edit Metadata Category Page", "GET", "/metadata/categories/1/edit", "", "", 200},
		{"Create Metadata Category", "POST", "/metadata/categories", "name=Ops&applicable_entity_types=task", "application/x-www-form-urlencoded", 303},
		{"Admin Category Fields", "GET", "/admin/categories/1/fields", "", "", 200},
		{"Category Form Fields Fragment", "GET", "/categories/1/form-fields", "", "", 200},
		{"Metadata Tags List", "GET", "/metadata/tags", "", "", 200},
		{"New Metadata Tag Page", "GET", "/metadata/tags/new", "", "", 200},
		{"Edit Metadata Tag Page", "GET", "/metadata/tags/1/edit", "", "", 200},
		{"Create Metadata Tag", "POST", "/metadata/tags", "name=urgent&applicable_entity_types=task", "application/x-www-form-urlencoded", 303},
		{"Notes List", "GET", "/notes", "", "", 200},
		{"New Notes Page", "GET", "/notes/new", "", "", 200},
		{"Notes Fields Template", "GET", "/notes/fields-template?category_id=1", "", "", 200},
		{"Notes Detail Page", "GET", "/notes/1", "", "", 200},
		{"Edit Notes Page", "GET", "/notes/1/edit", "", "", 200},
		{"Create Note Entry", "POST", "/notes", "title=TestDoc&summary=SomeSummary", "application/x-www-form-urlencoded", 303},
		{"Notes Markdown Preview", "POST", "/notes/preview-markdown", "content_markdown=#+Test", "application/x-www-form-urlencoded", 200},
		{"Notes Course TOC Page", "GET", "/notes/courses/1/toc", "", "", 200},
		{"Notes Course Reader Page", "GET", "/notes/courses/1/read", "", "", 200},
		{"Notes Revision Hub", "GET", "/notes/revisions", "", "", 200},
		{"Knowledge Sidebar Drawer", "GET", "/knowledge/sidebar", "", "", 200},
		{"Create Knowledge Book Without Domain Fails", "POST", "/knowledge/books", "title=Notebook+Sans+Domaine&summary=Test", "application/x-www-form-urlencoded", 400},
		{"Create Knowledge Book", "POST", "/knowledge/books", "title=Manuel+de+Guitare&summary=Apprendre+la+guitare&domain_id=dom-test-1", "application/x-www-form-urlencoded", 303},
		{"Knowledge List", "GET", "/knowledge", "", "", 200},
		{"New Knowledge Page", "GET", "/knowledge/new", "", "", 200},
		{"Knowledge Fields Template", "GET", "/knowledge/fields-template?category_id=1", "", "", 200},
		{"Knowledge Detail Page", "GET", "/knowledge/1", "", "", 200},
		{"Edit Knowledge Page", "GET", "/knowledge/1/edit", "", "", 200},
		{"Create Knowledge Entry", "POST", "/knowledge", "title=TestDoc&summary=SomeSummary", "application/x-www-form-urlencoded", 303},
		{"Knowledge Markdown Preview", "POST", "/knowledge/preview-markdown", "content_markdown=#+Test", "application/x-www-form-urlencoded", 200},
		{"Course TOC Page", "GET", "/knowledge/courses/1/toc", "", "", 200},
		{"Course Reader Page", "GET", "/knowledge/courses/1/read", "", "", 200},
		{"Course Reader Chapter Page", "GET", "/knowledge/courses/1/read/1", "", "", 200},
		{"Settings Sync Page", "GET", "/settings/sync", "", "", 200},
		{"Sync API Status", "GET", "/api/v1/sync/status", "", "", 200},
		{"TimeBlocks List", "GET", "/timeblocks", "", "", 200},
		{"Agenda Page", "GET", "/agenda", "", "", 200},
		{"API TimeBlocks", "GET", "/api/timeblocks", "", "", 200},
		{"New TimeBlock Page", "GET", "/timeblocks/new", "", "", 200},
		{"Edit TimeBlock Page", "GET", "/timeblocks/1/edit", "", "", 200},
		{"Create TimeBlock Valid", "POST", "/timeblocks", "title=NewTB&start_time=2026-09-02T10:00&end_time=2026-09-02T11:00&is_all_day=on&is_completed=on", "application/x-www-form-urlencoded", 303},
		{"Toggle Complete TimeBlock", "POST", "/timeblocks/1/toggle-complete", "", "application/x-www-form-urlencoded", 303},
		{"Move TimeBlock API", "POST", "/api/timeblocks/1/move", `{"start":"2026-10-10T14:00:00","end":"2026-10-10T15:00:00","allDay":false}`, "application/json", 200},
		{"Revision Hub", "GET", "/knowledge/revisions", "", "", 200},
		{"New Revision Subject Page", "GET", "/knowledge/revisions/subjects/new", "", "", 200},
		{"Create Revision Subject", "POST", "/knowledge/revisions/subjects", "title=NewSubj&color=%234f46e5", "application/x-www-form-urlencoded", 303},
		{"Edit Revision Subject Page", "GET", "/knowledge/revisions/subjects/1/edit", "", "", 200},
		{"Manage Revision Cards Page", "GET", "/knowledge/revisions/subjects/1/cards", "", "", 200},
		{"Create Revision Card", "POST", "/knowledge/revisions/subjects/1/cards", "title=NewCard&format=TWO_STEPS&step1_content=Answer1", "application/x-www-form-urlencoded", 303},
		{"Edit Revision Card Page", "GET", "/knowledge/revisions/cards/1/edit", "", "", 200},
		{"Play Revision Subject", "GET", "/knowledge/revisions/play?subject_id=1", "", "", 200},
		{"Step Revision Card", "GET", "/knowledge/revisions/step?subject_id=1&deck_index=0&step=0", "", "", 200},
		{"Shopping Active Page", "GET", "/practical/shopping", "", "", 200},
		{"Shopping Add Item", "POST", "/practical/shopping/items", "name=Pommes&quantity=2", "application/x-www-form-urlencoded", 303},
		{"Shopping Toggle Item", "POST", "/practical/shopping/items/1/toggle", "", "", 303},
		{"Shopping Delete Item", "POST", "/practical/shopping/items/1/delete", "", "", 303},
		{"Shopping Complete Run", "POST", "/practical/shopping/complete", "", "", 303},
		{"Shopping History Page", "GET", "/practical/shopping/history", "", "", 200},
		{"Shopping History Detail Page", "GET", "/practical/shopping/history/2", "", "", 200},
		{"Documents PDF Page", "GET", "/documents/pdf", "", "", 200},
		{"Documents PDF Detail Page", "GET", "/documents/pdf?selected_id=doc-1", "", "", 200},
		{"Documents PDF Update", "POST", "/documents/doc-1/update", "title=Nouveau+Titre&description=Nouvelle+desc", "application/x-www-form-urlencoded", 303},
		{"Documents PDF Delete", "POST", "/documents/doc-1/delete", "", "", 303},
		{"Documents Images Page", "GET", "/documents/images", "", "", 200},
		{"Documents Gallery Detail Page", "GET", "/galleries/gal-1", "", "", 200},
		{"Documents Create Gallery", "POST", "/documents/galleries", "title=Nouvelle+Galerie&description=Test", "application/x-www-form-urlencoded", 303},
		{"Documents Update Gallery", "POST", "/galleries/gal-1/update", "title=Galerie+Maj&description=Maj", "application/x-www-form-urlencoded", 303},
		{"Documents Delete Gallery", "POST", "/galleries/gal-1/delete", "", "", 303},
		{"Documents Picker Fragment", "GET", "/documents/picker", "", "", 200},
		{"Documents Audio Music Page", "GET", "/documents/audio", "", "", 200},
		{"Documents Audio Samples Page", "GET", "/documents/audio?tab=samples", "", "", 200},
		{"Documents Create Album", "POST", "/documents/albums/create", "title=Nouvel+Album&genre=Jazz", "application/x-www-form-urlencoded", 303},
		{"Documents Delete Album", "POST", "/documents/albums/album-1/delete", "", "", 303},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req *http.Request
			if tt.body != "" {
				req = httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
				req.Header.Set("Content-Type", tt.contentType)
			} else {
				req = httptest.NewRequest(tt.method, tt.path, nil)
			}
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("%s %s expected status %d, got %d. Body: %s", tt.method, tt.path, tt.expectedStatus, w.Code, w.Body.String())
			}
		})
	}
}

func TestUpdateAndDeleteEndpoints(t *testing.T) {
	mux := setupTestMux(t)

	// Update Task Form & JSON
	req := httptest.NewRequest("POST", "/tasks/1/update", strings.NewReader("title=UpdatedTask"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusSeeOther {
		t.Errorf("updateTask form expected 303, got %d", w.Code)
	}

	reqJSON := httptest.NewRequest("PUT", "/tasks/1", strings.NewReader(`{"title":"UpdatedTaskJSON"}`))
	reqJSON.Header.Set("Content-Type", "application/json")
	wJSON := httptest.NewRecorder()
	mux.ServeHTTP(wJSON, reqJSON)
	if wJSON.Code != http.StatusOK {
		t.Errorf("updateTask JSON expected 200, got %d", wJSON.Code)
	}

	// Delete Task Redirect & HTMX
	reqDel := httptest.NewRequest("DELETE", "/tasks/1", nil)
	wDel := httptest.NewRecorder()
	mux.ServeHTTP(wDel, reqDel)
	if wDel.Code != http.StatusSeeOther {
		t.Errorf("deleteTask redirect expected 303, got %d", wDel.Code)
	}

	reqDelHTMX := httptest.NewRequest("DELETE", "/tasks/1", nil)
	reqDelHTMX.Header.Set("HX-Request", "true")
	wDelHTMX := httptest.NewRecorder()
	mux.ServeHTTP(wDelHTMX, reqDelHTMX)
	if wDelHTMX.Code != http.StatusOK {
		t.Errorf("deleteTask HTMX expected 200, got %d", wDelHTMX.Code)
	}

	// Update Person Form & Delete Person HTMX
	personForm := url.Values{}
	personForm.Set("first_name", "Jane")
	personForm.Set("last_name", "Doe")
	personForm.Set("nick_name", "janed")
	personForm.Set("birth_date", "1992-05-15")
	personForm.Set("email", "jane@example.com")
	personForm.Set("tel", "0102030405")
	personForm.Set("adress_first_line", "Main St")
	personForm.Set("zip_code", "75000")
	personForm.Set("city", "Paris")
	personForm.Set("country", "France")
	personForm.Set("organization_id", "1")

	reqPersonUpd := httptest.NewRequest("POST", "/persons/1/update", strings.NewReader(personForm.Encode()))
	reqPersonUpd.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wPersonUpd := httptest.NewRecorder()
	mux.ServeHTTP(wPersonUpd, reqPersonUpd)
	if wPersonUpd.Code != http.StatusSeeOther {
		t.Errorf("updatePerson form expected 303, got %d", wPersonUpd.Code)
	}

	reqPersonDel := httptest.NewRequest("DELETE", "/persons/1", nil)
	reqPersonDel.Header.Set("HX-Request", "true")
	wPersonDel := httptest.NewRecorder()
	mux.ServeHTTP(wPersonDel, reqPersonDel)
	if wPersonDel.Code != http.StatusOK {
		t.Errorf("deletePerson HTMX expected 200, got %d", wPersonDel.Code)
	}

	// Test Tasks filter HTMX
	reqTaskFilterHTMX := httptest.NewRequest("GET", "/tasks?project_id=1", nil)
	reqTaskFilterHTMX.Header.Set("HX-Request", "true")
	wTaskFilterHTMX := httptest.NewRecorder()
	mux.ServeHTTP(wTaskFilterHTMX, reqTaskFilterHTMX)
	if wTaskFilterHTMX.Code != http.StatusOK {
		t.Errorf("tasks filter HTMX expected 200, got %d", wTaskFilterHTMX.Code)
	}
	if !strings.Contains(wTaskFilterHTMX.Body.String(), `id="task-list"`) {
		t.Errorf("tasks filter HTMX expected task-list partial, got %s", wTaskFilterHTMX.Body.String())
	}

	// Test Persons filter HTMX
	reqPersonFilterHTMX := httptest.NewRequest("GET", "/persons?organization_id=1", nil)
	reqPersonFilterHTMX.Header.Set("HX-Request", "true")
	wPersonFilterHTMX := httptest.NewRecorder()
	mux.ServeHTTP(wPersonFilterHTMX, reqPersonFilterHTMX)
	if wPersonFilterHTMX.Code != http.StatusOK {
		t.Errorf("persons filter HTMX expected 200, got %d", wPersonFilterHTMX.Code)
	}
	if !strings.Contains(wPersonFilterHTMX.Body.String(), `id="person-list"`) {
		t.Errorf("persons filter HTMX expected person-list partial, got %s", wPersonFilterHTMX.Body.String())
	}

	// Update Organization Form & Delete Organization HTMX
	orgForm := url.Values{}
	orgForm.Set("name", "Updated Corp")
	orgForm.Set("kind", "COMPANY")

	reqOrgUpd := httptest.NewRequest("POST", "/organizations/1/update", strings.NewReader(orgForm.Encode()))
	reqOrgUpd.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wOrgUpd := httptest.NewRecorder()
	mux.ServeHTTP(wOrgUpd, reqOrgUpd)
	if wOrgUpd.Code != http.StatusSeeOther {
		t.Errorf("updateOrganization form expected 303, got %d", wOrgUpd.Code)
	}

	reqOrgDel := httptest.NewRequest("DELETE", "/organizations/1", nil)
	reqOrgDel.Header.Set("HX-Request", "true")
	wOrgDel := httptest.NewRecorder()
	mux.ServeHTTP(wOrgDel, reqOrgDel)
	if wOrgDel.Code != http.StatusOK {
		t.Errorf("deleteOrganization HTMX expected 200, got %d", wOrgDel.Code)
	}

	// Update Project Form & Delete Project HTMX
	reqProjUpd := httptest.NewRequest("POST", "/projects/1/update", strings.NewReader("name=UpdatedProject"))
	reqProjUpd.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wProjUpd := httptest.NewRecorder()
	mux.ServeHTTP(wProjUpd, reqProjUpd)
	if wProjUpd.Code != http.StatusSeeOther {
		t.Errorf("updateProject form expected 303, got %d", wProjUpd.Code)
	}

	reqProjDel := httptest.NewRequest("DELETE", "/projects/1", nil)
	reqProjDel.Header.Set("HX-Request", "true")
	wProjDel := httptest.NewRecorder()
	mux.ServeHTTP(wProjDel, reqProjDel)
	if wProjDel.Code != http.StatusOK {
		t.Errorf("deleteProject HTMX expected 200, got %d", wProjDel.Code)
	}

	// Update & Delete Metadata Types
	reqTypeUpd := httptest.NewRequest("POST", "/metadata/types/1/update", strings.NewReader("name=WebUpdated&applicable_entity_types=task"))
	reqTypeUpd.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wTypeUpd := httptest.NewRecorder()
	mux.ServeHTTP(wTypeUpd, reqTypeUpd)
	if wTypeUpd.Code != http.StatusSeeOther {
		t.Errorf("updateMetadataType expected 303, got %d", wTypeUpd.Code)
	}

	reqTypeDel := httptest.NewRequest("DELETE", "/metadata/types/1", nil)
	reqTypeDel.Header.Set("HX-Request", "true")
	wTypeDel := httptest.NewRecorder()
	mux.ServeHTTP(wTypeDel, reqTypeDel)
	if wTypeDel.Code != http.StatusOK {
		t.Errorf("deleteMetadataType HTMX expected 200, got %d", wTypeDel.Code)
	}

	// Update & Delete Metadata Categories
	reqCatUpd := httptest.NewRequest("POST", "/metadata/categories/1/update", strings.NewReader("name=OpsUpdated&applicable_entity_types=task"))
	reqCatUpd.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wCatUpd := httptest.NewRecorder()
	mux.ServeHTTP(wCatUpd, reqCatUpd)
	if wCatUpd.Code != http.StatusSeeOther {
		t.Errorf("updateMetadataCategory expected 303, got %d", wCatUpd.Code)
	}

	reqCatDel := httptest.NewRequest("DELETE", "/metadata/categories/1", nil)
	reqCatDel.Header.Set("HX-Request", "true")
	wCatDel := httptest.NewRecorder()
	mux.ServeHTTP(wCatDel, reqCatDel)
	if wCatDel.Code != http.StatusOK {
		t.Errorf("deleteMetadataCategory HTMX expected 200, got %d", wCatDel.Code)
	}

	// Update & Delete Metadata Tags
	reqTagUpd := httptest.NewRequest("POST", "/metadata/tags/1/update", strings.NewReader("name=urgentUpdated&applicable_entity_types=task"))
	reqTagUpd.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wTagUpd := httptest.NewRecorder()
	mux.ServeHTTP(wTagUpd, reqTagUpd)
	if wTagUpd.Code != http.StatusSeeOther {
		t.Errorf("updateMetadataTag expected 303, got %d", wTagUpd.Code)
	}

	reqTagDel := httptest.NewRequest("DELETE", "/metadata/tags/1", nil)
	reqTagDel.Header.Set("HX-Request", "true")
	wTagDel := httptest.NewRecorder()
	mux.ServeHTTP(wTagDel, reqTagDel)
	if wTagDel.Code != http.StatusOK {
		t.Errorf("deleteMetadataTag HTMX expected 200, got %d", wTagDel.Code)
	}

	// Knowledge Update, Delete, Properties & Links
	reqKUpd := httptest.NewRequest("POST", "/knowledge/1/update", strings.NewReader("title=UpdatedDoc&summary=NewSummary"))
	reqKUpd.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wKUpd := httptest.NewRecorder()
	mux.ServeHTTP(wKUpd, reqKUpd)
	if wKUpd.Code != http.StatusSeeOther {
		t.Errorf("updateKnowledge expected 303, got %d", wKUpd.Code)
	}

	reqKDel := httptest.NewRequest("DELETE", "/knowledge/1", nil)
	reqKDel.Header.Set("HX-Request", "true")
	wKDel := httptest.NewRecorder()
	mux.ServeHTTP(wKDel, reqKDel)
	if wKDel.Code != http.StatusOK {
		t.Errorf("deleteKnowledge HTMX expected 200, got %d", wKDel.Code)
	}

	reqProp := httptest.NewRequest("POST", "/knowledge/1/properties", strings.NewReader("key=power_watts&value=100&property_type=INT"))
	reqProp.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqProp.Header.Set("HX-Request", "true")
	wProp := httptest.NewRecorder()
	mux.ServeHTTP(wProp, reqProp)
	if wProp.Code != http.StatusOK {
		t.Errorf("addProperty HTMX expected 200, got %d", wProp.Code)
	}

	reqPropDel := httptest.NewRequest("DELETE", "/knowledge/1/properties/1", nil)
	reqPropDel.Header.Set("HX-Request", "true")
	wPropDel := httptest.NewRecorder()
	mux.ServeHTTP(wPropDel, reqPropDel)
	if wPropDel.Code != http.StatusOK {
		t.Errorf("deleteProperty HTMX expected 200, got %d", wPropDel.Code)
	}

	reqLink := httptest.NewRequest("POST", "/knowledge/1/links", strings.NewReader("target_type=person&target_id=1&relation_type=used_by&notes=TestNote"))
	reqLink.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqLink.Header.Set("HX-Request", "true")
	wLink := httptest.NewRecorder()
	mux.ServeHTTP(wLink, reqLink)
	if wLink.Code != http.StatusOK {
		t.Errorf("addLink HTMX expected 200, got %d", wLink.Code)
	}

	reqLinkDel := httptest.NewRequest("DELETE", "/knowledge/1/links/1", nil)
	reqLinkDel.Header.Set("HX-Request", "true")
	wLinkDel := httptest.NewRecorder()
	mux.ServeHTTP(wLinkDel, reqLinkDel)
	if wLinkDel.Code != http.StatusOK {
		t.Errorf("deleteLink HTMX expected 200, got %d", wLinkDel.Code)
	}

	// Category Field Definitions CRUD (Admin)
	reqAdminCatField := httptest.NewRequest("POST", "/admin/categories/1/fields", strings.NewReader("field_key=power_watts&label=Puissance&field_type=INT&is_required=true&display_order=1"))
	reqAdminCatField.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqAdminCatField.Header.Set("HX-Request", "true")
	wAdminCatField := httptest.NewRecorder()
	mux.ServeHTTP(wAdminCatField, reqAdminCatField)
	if wAdminCatField.Code != http.StatusOK {
		t.Errorf("admin createCategoryField HTMX expected 200, got %d", wAdminCatField.Code)
	}

	reqAdminCatFieldReorder := httptest.NewRequest("POST", "/admin/categories/1/fields/reorder", strings.NewReader("field_id=1"))
	reqAdminCatFieldReorder.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqAdminCatFieldReorder.Header.Set("HX-Request", "true")
	wAdminCatFieldReorder := httptest.NewRecorder()
	mux.ServeHTTP(wAdminCatFieldReorder, reqAdminCatFieldReorder)
	if wAdminCatFieldReorder.Code != http.StatusOK {
		t.Errorf("admin reorderCategoryFields HTMX expected 200, got %d", wAdminCatFieldReorder.Code)
	}

	reqAdminCatFieldDel := httptest.NewRequest("DELETE", "/admin/categories/1/fields/1", nil)
	reqAdminCatFieldDel.Header.Set("HX-Request", "true")
	wAdminCatFieldDel := httptest.NewRecorder()
	mux.ServeHTTP(wAdminCatFieldDel, reqAdminCatFieldDel)
	if wAdminCatFieldDel.Code != http.StatusOK {
		t.Errorf("admin deleteCategoryField HTMX expected 200, got %d", wAdminCatFieldDel.Code)
	}

	// Course Chapters Add & Remove
	reqCourseChapterAdd := httptest.NewRequest("POST", "/knowledge/courses/1/chapters", strings.NewReader("new_chapter_title=Chapitre+Nouveau&section_title=Intro"))
	reqCourseChapterAdd.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqCourseChapterAdd.Header.Set("HX-Request", "true")
	wCourseChapterAdd := httptest.NewRecorder()
	mux.ServeHTTP(wCourseChapterAdd, reqCourseChapterAdd)
	if wCourseChapterAdd.Code != http.StatusOK {
		t.Errorf("addCourseChapter HTMX expected 200, got %d", wCourseChapterAdd.Code)
	}

	reqCourseChapterDel := httptest.NewRequest("DELETE", "/knowledge/courses/1/chapters/1", nil)
	reqCourseChapterDel.Header.Set("HX-Request", "true")
	wCourseChapterDel := httptest.NewRecorder()
	mux.ServeHTTP(wCourseChapterDel, reqCourseChapterDel)
	if wCourseChapterDel.Code != http.StatusOK {
		t.Errorf("removeCourseChapter HTMX expected 200, got %d", wCourseChapterDel.Code)
	}

	// Audio Library View
	reqAudio := httptest.NewRequest("GET", "/documents/audio", nil)
	wAudio := httptest.NewRecorder()
	mux.ServeHTTP(wAudio, reqAudio)
	if wAudio.Code != http.StatusOK {
		t.Errorf("documents audio expected 200, got %d", wAudio.Code)
	}
}

func TestAuthMiddlewareAndHandlers(t *testing.T) {
	mux := setupTestMux(t)

	// 1. Without device key -> 403 Forbidden
	reqNoDevice := httptest.NewRequest("GET", "/tasks", nil)
	reqNoDevice.Header.Set("X-Test-No-Auth", "true")
	wNoDevice := httptest.NewRecorder()
	mux.ServeHTTP(wNoDevice, reqNoDevice)
	if wNoDevice.Code != http.StatusForbidden {
		t.Errorf("expected 403 without device key, got %d", wNoDevice.Code)
	}

	// 2. With device key but without session -> 303 Redirect to /login
	reqNoSession := httptest.NewRequest("GET", "/tasks", nil)
	reqNoSession.Header.Set("X-Test-No-Auth", "true")
	reqNoSession.AddCookie(&http.Cookie{Name: "adytum_device", Value: "test-device-key"})
	wNoSession := httptest.NewRecorder()
	mux.ServeHTTP(wNoSession, reqNoSession)
	if wNoSession.Code != http.StatusSeeOther {
		t.Errorf("expected 303 without session, got %d", wNoSession.Code)
	}
	if loc := wNoSession.Header().Get("Location"); loc != "/login" {
		t.Errorf("expected redirect to /login, got %s", loc)
	}

	// 3. HTMX request without session -> HX-Redirect: /login
	reqHTMX := httptest.NewRequest("GET", "/tasks", nil)
	reqHTMX.Header.Set("X-Test-No-Auth", "true")
	reqHTMX.Header.Set("HX-Request", "true")
	reqHTMX.AddCookie(&http.Cookie{Name: "adytum_device", Value: "test-device-key"})
	wHTMX := httptest.NewRecorder()
	mux.ServeHTTP(wHTMX, reqHTMX)
	if wHTMX.Code != http.StatusOK {
		t.Errorf("expected 200 for HTMX redirect, got %d", wHTMX.Code)
	}
	if redir := wHTMX.Header().Get("HX-Redirect"); redir != "/login" {
		t.Errorf("expected HX-Redirect /login, got %s", redir)
	}

	// 4. GET /login with valid device -> 200 OK
	reqLogin := httptest.NewRequest("GET", "/login", nil)
	reqLogin.Header.Set("X-Test-No-Auth", "true")
	reqLogin.AddCookie(&http.Cookie{Name: "adytum_device", Value: "test-device-key"})
	wLogin := httptest.NewRecorder()
	mux.ServeHTTP(wLogin, reqLogin)
	if wLogin.Code != http.StatusOK {
		t.Errorf("expected 200 for GET /login, got %d", wLogin.Code)
	}

	// 5. POST /login valid -> 303 Redirect to / and session cookie set
	loginForm := url.Values{}
	loginForm.Set("username", "testadmin")
	loginForm.Set("password", "password123")
	reqSubmit := httptest.NewRequest("POST", "/login", strings.NewReader(loginForm.Encode()))
	reqSubmit.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqSubmit.Header.Set("X-Test-No-Auth", "true")
	reqSubmit.AddCookie(&http.Cookie{Name: "adytum_device", Value: "test-device-key"})
	wSubmit := httptest.NewRecorder()
	mux.ServeHTTP(wSubmit, reqSubmit)
	if wSubmit.Code != http.StatusSeeOther {
		t.Errorf("expected 303 on successful login, got %d", wSubmit.Code)
	}

	// Check that session cookie has no Max-Age or Expires
	cookies := wSubmit.Result().Cookies()
	var sessionCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == "adytum_session" {
			sessionCookie = c
			break
		}
	}
	if sessionCookie == nil {
		t.Errorf("expected session cookie to be set")
	} else {
		if sessionCookie.MaxAge != 0 {
			t.Errorf("expected session cookie MaxAge = 0, got %d", sessionCookie.MaxAge)
		}
		if !sessionCookie.Expires.IsZero() {
			t.Errorf("expected session cookie Expires to be zero, got %v", sessionCookie.Expires)
		}
	}

	// 6. POST /logout -> 303 Redirect to /login
	reqLogout := httptest.NewRequest("POST", "/logout", nil)
	reqLogout.Header.Set("X-Test-No-Auth", "true")
	reqLogout.AddCookie(&http.Cookie{Name: "adytum_device", Value: "test-device-key"})
	wLogout := httptest.NewRecorder()
	mux.ServeHTTP(wLogout, reqLogout)
	if wLogout.Code != http.StatusSeeOther {
		t.Errorf("expected 303 on logout, got %d", wLogout.Code)
	}
}

func TestMusicDemoRoutes(t *testing.T) {
	mux := setupTestMux(t)

	// 1. GET /nav/secondary/music -> 200 OK (renders secondary drawer partial)
	reqNav := httptest.NewRequest(http.MethodGet, "/nav/secondary/music", nil)
	wNav := httptest.NewRecorder()
	mux.ServeHTTP(wNav, reqNav)
	if wNav.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for /nav/secondary/music, got %d", wNav.Code)
	}
	bodyNav := wNav.Body.String()
	if !strings.Contains(bodyNav, "Musique") || !strings.Contains(bodyNav, "/demo/music/guitare") {
		t.Errorf("expected secondary drawer to contain 'Musique' and topic links, got: %s", bodyNav)
	}

	// 2. GET /demo/music -> 303 See Other redirecting to /demo/music/guitare
	reqIdx := httptest.NewRequest(http.MethodGet, "/demo/music", nil)
	wIdx := httptest.NewRecorder()
	mux.ServeHTTP(wIdx, reqIdx)
	if wIdx.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 See Other for /demo/music, got %d", wIdx.Code)
	}
	if loc := wIdx.Header().Get("Location"); loc != "/demo/music/guitare" {
		t.Errorf("expected redirect location /demo/music/guitare, got %q", loc)
	}

	// 3. GET /demo/music/guitare (HTMX fragment) -> 200 OK
	reqTopicHTMX := httptest.NewRequest(http.MethodGet, "/demo/music/guitare", nil)
	reqTopicHTMX.Header.Set("HX-Request", "true")
	wTopicHTMX := httptest.NewRecorder()
	mux.ServeHTTP(wTopicHTMX, reqTopicHTMX)
	if wTopicHTMX.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for /demo/music/guitare (HTMX), got %d", wTopicHTMX.Code)
	}
	bodyTopicHTMX := wTopicHTMX.Body.String()
	if !strings.Contains(bodyTopicHTMX, "Guitare") {
		t.Errorf("expected body to contain 'Guitare', got: %s", bodyTopicHTMX)
	}
	if strings.Contains(bodyTopicHTMX, "<!doctype html>") {
		t.Errorf("expected HTMX response to be a partial fragment, but got full page")
	}

	// 4. GET /demo/music/guitare (Full page) -> 200 OK
	reqTopicFull := httptest.NewRequest(http.MethodGet, "/demo/music/guitare", nil)
	wTopicFull := httptest.NewRecorder()
	mux.ServeHTTP(wTopicFull, reqTopicFull)
	if wTopicFull.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for /demo/music/guitare (Full), got %d", wTopicFull.Code)
	}
	bodyTopicFull := wTopicFull.Body.String()
	if !strings.Contains(bodyTopicFull, "<!doctype html>") {
		t.Errorf("expected full HTML page for non-HTMX request")
	}
	if !strings.Contains(bodyTopicFull, "Guitare") {
		t.Errorf("expected full HTML page to contain 'Guitare'")
	}
}
