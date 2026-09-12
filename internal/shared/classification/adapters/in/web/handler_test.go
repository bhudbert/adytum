package web_test

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	classificationweb "adytum/internal/shared/classification/adapters/in/web"
	classificationapp "adytum/internal/shared/classification/application"
	classificationdomain "adytum/internal/shared/classification/domain"
	"adytum/internal/view"
)

type memCatRepo struct {
	cats   map[int64]classificationdomain.MetadataCategory
	nextID int64
}

func newMemCatRepo() *memCatRepo {
	return &memCatRepo{
		cats:   make(map[int64]classificationdomain.MetadataCategory),
		nextID: 1,
	}
}

func (r *memCatRepo) List(ctx context.Context) ([]classificationdomain.MetadataCategory, error) {
	var res []classificationdomain.MetadataCategory
	for _, c := range r.cats {
		res = append(res, c)
	}
	return res, nil
}

func (r *memCatRepo) ListForEntity(ctx context.Context, entityType string) ([]classificationdomain.MetadataCategory, error) {
	return r.List(ctx)
}

func (r *memCatRepo) ListByParent(ctx context.Context, parentID int64) ([]classificationdomain.MetadataCategory, error) {
	pStr := strconv.FormatInt(parentID, 10)
	return r.ListChildren(ctx, &pStr, "")
}

func (r *memCatRepo) ListChildren(ctx context.Context, parentID *string, entityType string) ([]classificationdomain.MetadataCategory, error) {
	var res []classificationdomain.MetadataCategory
	for _, c := range r.cats {
		if parentID == nil || *parentID == "" {
			if c.ParentID == nil || *c.ParentID == "" {
				res = append(res, c)
			}
		} else {
			if c.ParentID != nil && *c.ParentID == *parentID {
				res = append(res, c)
			}
		}
	}
	return res, nil
}

func (r *memCatRepo) Create(ctx context.Context, mc classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error) {
	mc.ID = r.nextID
	r.nextID++
	r.cats[mc.ID] = mc
	return mc, nil
}

func (r *memCatRepo) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataCategory, error) {
	c, ok := r.cats[id]
	if !ok {
		return classificationdomain.MetadataCategory{}, sql.ErrNoRows
	}
	return c, nil
}

func (r *memCatRepo) Update(ctx context.Context, mc classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error) {
	if _, ok := r.cats[mc.ID]; !ok {
		return classificationdomain.MetadataCategory{}, sql.ErrNoRows
	}
	r.cats[mc.ID] = mc
	return mc, nil
}

func (r *memCatRepo) Delete(ctx context.Context, id int64) error {
	delete(r.cats, id)
	return nil
}

type memTypeRepo struct {
	types  map[int64]classificationdomain.MetadataType
	nextID int64
}

func newMemTypeRepo() *memTypeRepo {
	return &memTypeRepo{
		types:  make(map[int64]classificationdomain.MetadataType),
		nextID: 1,
	}
}

func (r *memTypeRepo) List(ctx context.Context) ([]classificationdomain.MetadataType, error) {
	var res []classificationdomain.MetadataType
	for _, t := range r.types {
		res = append(res, t)
	}
	return res, nil
}

func (r *memTypeRepo) ListForEntity(ctx context.Context, entityType string) ([]classificationdomain.MetadataType, error) {
	return r.List(ctx)
}

func (r *memTypeRepo) ListChildren(ctx context.Context, parentID *string, entityType string) ([]classificationdomain.MetadataType, error) {
	var res []classificationdomain.MetadataType
	for _, t := range r.types {
		if parentID == nil || *parentID == "" {
			if t.ParentID == nil || *t.ParentID == "" {
				res = append(res, t)
			}
		} else {
			if t.ParentID != nil && *t.ParentID == *parentID {
				res = append(res, t)
			}
		}
	}
	return res, nil
}

func (r *memTypeRepo) Create(ctx context.Context, mt classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
	mt.ID = r.nextID
	r.nextID++
	r.types[mt.ID] = mt
	return mt, nil
}

func (r *memTypeRepo) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataType, error) {
	t, ok := r.types[id]
	if !ok {
		return classificationdomain.MetadataType{}, sql.ErrNoRows
	}
	return t, nil
}

func (r *memTypeRepo) Update(ctx context.Context, mt classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
	if _, ok := r.types[mt.ID]; !ok {
		return classificationdomain.MetadataType{}, sql.ErrNoRows
	}
	r.types[mt.ID] = mt
	return mt, nil
}

func (r *memTypeRepo) Delete(ctx context.Context, id int64) error {
	delete(r.types, id)
	return nil
}

func setupTestHandler(t *testing.T) (*classificationweb.Handler, *memCatRepo, *memTypeRepo) {
	catRepo := newMemCatRepo()
	typeRepo := newMemTypeRepo()
	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("failed to init renderer: %v", err)
	}

	catSvc := classificationapp.NewMetadataCategoryService(catRepo)
	typeSvc := classificationapp.NewMetadataTypeService(typeRepo)
	tagSvc := classificationapp.NewMetadataTagService(nil)
	fieldSvc := classificationapp.NewCategoryFieldService(nil)

	h := classificationweb.NewHandler(typeSvc, catSvc, tagSvc, fieldSvc, renderer)
	return h, catRepo, typeRepo
}

func TestCategoryChain(t *testing.T) {
	h, catRepo, _ := setupTestHandler(t)

	// Seed hierarchy:
	// 1: Informatique (root)
	//   2: Développement (parent 1)
	//     3: Go (parent 2)
	// 4: Musique (root)
	p1 := "1"
	p2 := "2"
	catRepo.cats[1] = classificationdomain.MetadataCategory{ID: 1, Name: "Informatique"}
	catRepo.cats[2] = classificationdomain.MetadataCategory{ID: 2, Name: "Développement", ParentID: &p1}
	catRepo.cats[3] = classificationdomain.MetadataCategory{ID: 3, Name: "Go", ParentID: &p2}
	catRepo.cats[4] = classificationdomain.MetadataCategory{ID: 4, Name: "Musique"}
	catRepo.nextID = 5

	t.Run("Root chain without selection", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/classification/categories/chain?entity_type=knowledge&name=category_id", nil)
		rec := httptest.NewRecorder()

		h.CategoryChain(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, `name="category_id"`) {
			t.Errorf("expected hidden input with name category_id, got %s", body)
		}
		if !strings.Contains(body, `value=""`) {
			t.Errorf("expected empty value for selected_id in hidden input, got %s", body)
		}
		if !strings.Contains(body, "Informatique") || !strings.Contains(body, "Musique") {
			t.Errorf("expected root categories Informatique and Musique in body, got %s", body)
		}
		if strings.Contains(body, "Développement") {
			t.Errorf("did not expect child Développement at root level, got %s", body)
		}
	})

	t.Run("Chain with selected_id=1 (root node with children)", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/classification/categories/chain?entity_type=knowledge&name=category_id&selected_id=1", nil)
		rec := httptest.NewRecorder()

		h.CategoryChain(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, `value="1"`) {
			t.Errorf("expected value=\"1\" in hidden input, got %s", body)
		}
		if !strings.Contains(body, "Informatique") {
			t.Errorf("expected Informatique in body, got %s", body)
		}
		// Should display children dropdown (Level 1) containing "Développement"
		if !strings.Contains(body, "Développement") {
			t.Errorf("expected child Développement in level 1, got %s", body)
		}
	})

	t.Run("Chain with selected_id=2 (intermediate node with children)", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/classification/categories/chain?entity_type=knowledge&name=category_id&selected_id=2", nil)
		rec := httptest.NewRecorder()

		h.CategoryChain(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, `value="2"`) {
			t.Errorf("expected value=\"2\" in hidden input, got %s", body)
		}
		// Ancestor 1, node 2, and child 3 should all be present in selects
		if !strings.Contains(body, "Informatique") || !strings.Contains(body, "Développement") || !strings.Contains(body, "Go") {
			t.Errorf("expected Informatique, Développement and Go in body, got %s", body)
		}
	})

	t.Run("Chain with selected_id=3 (leaf node with no children)", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/classification/categories/chain?entity_type=knowledge&name=category_id&selected_id=3", nil)
		rec := httptest.NewRecorder()

		h.CategoryChain(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, `value="3"`) {
			t.Errorf("expected value=\"3\" in hidden input, got %s", body)
		}
		if !strings.Contains(body, "Go") {
			t.Errorf("expected Go in body, got %s", body)
		}
	})
}

func TestTypeChain(t *testing.T) {
	h, _, typeRepo := setupTestHandler(t)

	p1 := "1"
	typeRepo.types[1] = classificationdomain.MetadataType{ID: 1, Name: "Documentation"}
	typeRepo.types[2] = classificationdomain.MetadataType{ID: 2, Name: "Architecture", ParentID: &p1}
	typeRepo.nextID = 3

	t.Run("Root chain without selection", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/classification/types/chain?name=type_id", nil)
		rec := httptest.NewRecorder()

		h.TypeChain(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, `name="type_id"`) {
			t.Errorf("expected hidden input with name type_id, got %s", body)
		}
		if !strings.Contains(body, "Documentation") {
			t.Errorf("expected Documentation in body, got %s", body)
		}
	})

	t.Run("Chain with selected_id=1", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/classification/types/chain?name=type_id&selected_id=1", nil)
		rec := httptest.NewRecorder()

		h.TypeChain(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, `value="1"`) {
			t.Errorf("expected value=\"1\" in hidden input, got %s", body)
		}
		if !strings.Contains(body, "Architecture") {
			t.Errorf("expected Architecture child in body, got %s", body)
		}
	})
}

func TestMetadataFormParentID(t *testing.T) {
	h, catRepo, typeRepo := setupTestHandler(t)

	t.Run("Create and Update Category with parent_id", func(t *testing.T) {
		catRepo.cats[1] = classificationdomain.MetadataCategory{ID: 1, Name: "RootCat", ApplicableEntityTypes: "knowledge,tasks"}
		catRepo.nextID = 2

		form := "name=SubCat&description=Desc&parent_id=1&applicable_entity_types=knowledge"
		req := httptest.NewRequest(http.MethodPost, "/metadata/categories", strings.NewReader(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		h.CreateMetadataCategory(rec, req)
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("expected 303 redirect, got %d: %s", rec.Code, rec.Body.String())
		}

		subCat, ok := catRepo.cats[2]
		if !ok || subCat.ParentID == nil || *subCat.ParentID != "1" {
			t.Fatalf("expected subCat with parent_id=1, got: %#v", subCat)
		}

		// Update parent_id to empty
		updateForm := "name=SubCatUpdated&description=Desc&parent_id=&applicable_entity_types=knowledge"
		reqUpdate := httptest.NewRequest(http.MethodPost, "/metadata/categories/2/update", strings.NewReader(updateForm))
		reqUpdate.SetPathValue("id", "2")
		reqUpdate.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		recUpdate := httptest.NewRecorder()

		h.UpdateMetadataCategory(recUpdate, reqUpdate)
		if recUpdate.Code != http.StatusSeeOther {
			t.Fatalf("expected 303 redirect, got %d: %s", recUpdate.Code, recUpdate.Body.String())
		}
		if catRepo.cats[2].ParentID != nil {
			t.Fatalf("expected parent_id to be cleared, got: %#v", catRepo.cats[2].ParentID)
		}
	})

	t.Run("Create and Update Type with parent_id", func(t *testing.T) {
		typeRepo.types[1] = classificationdomain.MetadataType{ID: 1, Name: "RootType", ApplicableEntityTypes: "knowledge,tasks"}
		typeRepo.nextID = 2

		form := "name=SubType&description=Desc&parent_id=1&applicable_entity_types=knowledge"
		req := httptest.NewRequest(http.MethodPost, "/metadata/types", strings.NewReader(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		h.CreateMetadataType(rec, req)
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("expected 303 redirect, got %d: %s", rec.Code, rec.Body.String())
		}

		subType, ok := typeRepo.types[2]
		if !ok || subType.ParentID == nil || *subType.ParentID != "1" {
			t.Fatalf("expected subType with parent_id=1, got: %#v", subType)
		}

		// Update parent_id
		updateForm := "name=SubTypeUpdated&description=Desc&parent_id=&applicable_entity_types=knowledge"
		reqUpdate := httptest.NewRequest(http.MethodPost, "/metadata/types/2/update", strings.NewReader(updateForm))
		reqUpdate.SetPathValue("id", "2")
		reqUpdate.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		recUpdate := httptest.NewRecorder()

		h.UpdateMetadataType(recUpdate, reqUpdate)
		if recUpdate.Code != http.StatusSeeOther {
			t.Fatalf("expected 303 redirect, got %d: %s", recUpdate.Code, recUpdate.Body.String())
		}
		if typeRepo.types[2].ParentID != nil {
			t.Fatalf("expected parent_id to be cleared, got: %#v", typeRepo.types[2].ParentID)
		}
	})

	t.Run("Reject incompatible parent (Project type under Knowledge parent)", func(t *testing.T) {
		typeRepo.types[10] = classificationdomain.MetadataType{ID: 10, Name: "KnowledgeParent", ApplicableEntityTypes: "knowledge"}
		typeRepo.nextID = 11

		// Attempt to create a Project type with Knowledge parent (ID 10)
		form := "name=ProjectChild&description=Desc&parent_id=10&applicable_entity_types=projects"
		req := httptest.NewRequest(http.MethodPost, "/metadata/types", strings.NewReader(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		h.CreateMetadataType(rec, req)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("expected 422 Unprocessable Entity for incompatible parent, got %d: %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "pas compatible") {
			t.Fatalf("expected incompatibility error message, got: %s", rec.Body.String())
		}
	})

	t.Run("Reject incompatible parent category (Project category under Knowledge parent)", func(t *testing.T) {
		catRepo.cats[10] = classificationdomain.MetadataCategory{ID: 10, Name: "KnowledgeParent", ApplicableEntityTypes: "knowledge"}
		catRepo.nextID = 11

		form := "name=ProjectChild&description=Desc&parent_id=10&applicable_entity_types=projects"
		req := httptest.NewRequest(http.MethodPost, "/metadata/categories", strings.NewReader(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		h.CreateMetadataCategory(rec, req)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("expected 422 Unprocessable Entity for incompatible parent, got %d: %s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "pas compatible") {
			t.Fatalf("expected incompatibility error message, got: %s", rec.Body.String())
		}
	})
}

func TestEligibleParentsHTMXEndpoints(t *testing.T) {
	h, catRepo, typeRepo := setupTestHandler(t)

	catRepo.cats[1] = classificationdomain.MetadataCategory{ID: 1, Name: "KnowledgeCat", ApplicableEntityTypes: "knowledge"}
	catRepo.cats[2] = classificationdomain.MetadataCategory{ID: 2, Name: "ProjectCat", ApplicableEntityTypes: "projects"}
	catRepo.cats[3] = classificationdomain.MetadataCategory{ID: 3, Name: "MultiCat", ApplicableEntityTypes: "projects,knowledge"}

	typeRepo.types[1] = classificationdomain.MetadataType{ID: 1, Name: "KnowledgeType", ApplicableEntityTypes: "knowledge"}
	typeRepo.types[2] = classificationdomain.MetadataType{ID: 2, Name: "ProjectType", ApplicableEntityTypes: "projects"}

	t.Run("CategoryEligibleParents filtered by knowledge", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/metadata/categories/eligible-parents?applicable_entity_types=knowledge", nil)
		rec := httptest.NewRecorder()

		h.CategoryEligibleParents(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, "KnowledgeCat") || !strings.Contains(body, "MultiCat") {
			t.Errorf("expected KnowledgeCat and MultiCat in eligible parents, got %s", body)
		}
		if strings.Contains(body, "ProjectCat") {
			t.Errorf("did not expect ProjectCat in knowledge eligible parents, got %s", body)
		}
	})

	t.Run("CategoryEligibleParents filtered by projects", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/metadata/categories/eligible-parents?applicable_entity_types=projects", nil)
		rec := httptest.NewRecorder()

		h.CategoryEligibleParents(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, "ProjectCat") || !strings.Contains(body, "MultiCat") {
			t.Errorf("expected ProjectCat and MultiCat in eligible parents, got %s", body)
		}
		if strings.Contains(body, "KnowledgeCat") {
			t.Errorf("did not expect KnowledgeCat in projects eligible parents, got %s", body)
		}
	})

	t.Run("TypeEligibleParents filtered by projects and excluding current_id", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/metadata/types/eligible-parents?applicable_entity_types=projects&current_id=2", nil)
		rec := httptest.NewRecorder()

		h.TypeEligibleParents(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if strings.Contains(body, "ProjectType") {
			t.Errorf("did not expect current_id=2 ProjectType to be listed as eligible parent for itself, got %s", body)
		}
	})
}


