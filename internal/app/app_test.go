package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	projectsapp "adytum/internal/core/projects/application"
	projectsdomain "adytum/internal/core/projects/domain"
	classificationapp "adytum/internal/shared/classification/application"
	classificationdomain "adytum/internal/shared/classification/domain"
	identityapp "adytum/internal/shared/identity/application"
	identitydomain "adytum/internal/shared/identity/domain"
	"adytum/internal/view"
)

// --- Mock Repositories for Handler Testing ---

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
	persons []identitydomain.Person
}

func (m *mockPersonRepo) List(ctx context.Context) ([]identitydomain.Person, error) {
	return m.persons, nil
}
func (m *mockPersonRepo) Create(ctx context.Context, u identitydomain.Person) (identitydomain.Person, error) {
	if u.FirstName == "" {
		return identitydomain.Person{}, identitydomain.ErrInvalidPersonInput
	}
	u.ID = int64(len(m.persons) + 1)
	m.persons = append(m.persons, u)
	return u, nil
}
func (m *mockPersonRepo) FindByID(ctx context.Context, id int64) (identitydomain.Person, error) {
	for _, u := range m.persons {
		if u.ID == id {
			return u, nil
		}
	}
	return identitydomain.Person{}, identitydomain.ErrInvalidPersonInput
}
func (m *mockPersonRepo) Update(ctx context.Context, u identitydomain.Person) (identitydomain.Person, error) {
	if u.FirstName == "" {
		return identitydomain.Person{}, identitydomain.ErrInvalidPersonInput
	}
	return u, nil
}
func (m *mockPersonRepo) Delete(ctx context.Context, id int64) error {
	return nil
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

func setupTestMux(t *testing.T) *http.ServeMux {
	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	staticH, err := staticHandler()
	if err != nil {
		t.Fatalf("failed to create staticHandler: %v", err)
	}

	taskSvc := projectsapp.NewTaskService(&mockTaskRepo{tasks: []projectsdomain.Task{{ID: 1, Title: "Existing Task"}}})
	personSvc := identityapp.NewPersonService(&mockPersonRepo{persons: []identitydomain.Person{{ID: 1, FirstName: "Alice"}}})
	projSvc := projectsapp.NewProjectService(&mockProjectRepo{projects: []projectsdomain.Project{{ID: 1, Name: "Project A"}}})
	typeSvc := classificationapp.NewMetadataTypeService(&mockMetadataTypeRepo{types: []classificationdomain.MetadataType{{ID: 1, Name: "Type A"}}})
	catSvc := classificationapp.NewMetadataCategoryService(&mockMetadataCategoryRepo{categories: []classificationdomain.MetadataCategory{{ID: 1, Name: "Cat A"}}})
	tagSvc := classificationapp.NewMetadataTagService(&mockMetadataTagRepo{tags: []classificationdomain.MetadataTag{{ID: 1, Name: "Tag A"}}})

	return buildMux(renderer, staticH, taskSvc, personSvc, projSvc, typeSvc, catSvc, tagSvc)
}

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
		{"New Task Page", "GET", "/tasks/new", "", "", 200},
		{"Edit Task Page", "GET", "/tasks/1/edit", "", "", 200},
		{"Create Task Valid", "POST", "/tasks", "title=NewTask", "application/x-www-form-urlencoded", 303},
		{"Create Task Invalid", "POST", "/tasks", "title=", "application/x-www-form-urlencoded", 422},
		{"Persons List", "GET", "/persons", "", "", 200},
		{"New Person Page", "GET", "/persons/new", "", "", 200},
		{"Edit Person Page", "GET", "/persons/1/edit", "", "", 200},
		{"Create Person Invalid", "POST", "/persons", "first_name=&birth_date=1990-01-01", "application/x-www-form-urlencoded", 422},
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
		{"Metadata Tags List", "GET", "/metadata/tags", "", "", 200},
		{"New Metadata Tag Page", "GET", "/metadata/tags/new", "", "", 200},
		{"Edit Metadata Tag Page", "GET", "/metadata/tags/1/edit", "", "", 200},
		{"Create Metadata Tag", "POST", "/metadata/tags", "name=urgent&applicable_entity_types=task", "application/x-www-form-urlencoded", 303},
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

	// Update Person JSON & Delete Person HTMX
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
	personForm.Set("password", "secret")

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
}
