package application

import (
	"context"
	"errors"
	"strings"
	"testing"

	classificationdomain "adytum/internal/shared/classification/domain"
)

type metadataTypeRepoSvcMock struct {
	listFn          func(context.Context) ([]classificationdomain.MetadataType, error)
	listForEntityFn func(context.Context, string) ([]classificationdomain.MetadataType, error)
	createFn        func(context.Context, classificationdomain.MetadataType) (classificationdomain.MetadataType, error)
	findByIDFn      func(context.Context, int64) (classificationdomain.MetadataType, error)
	updateFn        func(context.Context, classificationdomain.MetadataType) (classificationdomain.MetadataType, error)
	deleteFn        func(context.Context, int64) error
}

func (m metadataTypeRepoSvcMock) List(ctx context.Context) ([]classificationdomain.MetadataType, error) {
	if m.listFn != nil {
		return m.listFn(ctx)
	}
	return nil, nil
}
func (m metadataTypeRepoSvcMock) ListForEntity(ctx context.Context, e string) ([]classificationdomain.MetadataType, error) {
	if m.listForEntityFn != nil {
		return m.listForEntityFn(ctx, e)
	}
	return nil, nil
}
func (m metadataTypeRepoSvcMock) Create(ctx context.Context, mt classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
	if m.createFn != nil {
		return m.createFn(ctx, mt)
	}
	return classificationdomain.MetadataType{}, nil
}
func (m metadataTypeRepoSvcMock) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataType, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return classificationdomain.MetadataType{}, nil
}
func (m metadataTypeRepoSvcMock) Update(ctx context.Context, in classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, in)
	}
	return classificationdomain.MetadataType{}, nil
}
func (m metadataTypeRepoSvcMock) Delete(ctx context.Context, id int64) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

type metadataCategoryRepoSvcMock struct {
	listFn          func(context.Context) ([]classificationdomain.MetadataCategory, error)
	listForEntityFn func(context.Context, string) ([]classificationdomain.MetadataCategory, error)
	createFn        func(context.Context, classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error)
	findByIDFn      func(context.Context, int64) (classificationdomain.MetadataCategory, error)
	updateFn        func(context.Context, classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error)
	deleteFn        func(context.Context, int64) error
}

func (m metadataCategoryRepoSvcMock) List(ctx context.Context) ([]classificationdomain.MetadataCategory, error) {
	if m.listFn != nil {
		return m.listFn(ctx)
	}
	return nil, nil
}
func (m metadataCategoryRepoSvcMock) ListForEntity(ctx context.Context, e string) ([]classificationdomain.MetadataCategory, error) {
	if m.listForEntityFn != nil {
		return m.listForEntityFn(ctx, e)
	}
	return nil, nil
}
func (m metadataCategoryRepoSvcMock) Create(ctx context.Context, mc classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error) {
	if m.createFn != nil {
		return m.createFn(ctx, mc)
	}
	return classificationdomain.MetadataCategory{}, nil
}
func (m metadataCategoryRepoSvcMock) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataCategory, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return classificationdomain.MetadataCategory{}, nil
}
func (m metadataCategoryRepoSvcMock) Update(ctx context.Context, in classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, in)
	}
	return classificationdomain.MetadataCategory{}, nil
}
func (m metadataCategoryRepoSvcMock) Delete(ctx context.Context, id int64) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

type metadataTagRepoSvcMock struct {
	listFn                func(context.Context) ([]classificationdomain.MetadataTag, error)
	listForEntityFn       func(context.Context, string) ([]classificationdomain.MetadataTag, error)
	createFn              func(context.Context, classificationdomain.MetadataTag) (classificationdomain.MetadataTag, error)
	findByIDFn            func(context.Context, int64) (classificationdomain.MetadataTag, error)
	updateFn              func(context.Context, classificationdomain.MetadataTag) (classificationdomain.MetadataTag, error)
	deleteFn              func(context.Context, int64) error
	addTagToEntityFn      func(context.Context, string, int64, int64) error
	removeTagFromEntityFn func(context.Context, string, int64, int64) error
	findEntityTagsFn      func(context.Context, string, int64) ([]classificationdomain.MetadataTag, error)
	findEntitiesWithTagFn func(context.Context, string, int64) ([]int64, error)
}

func (m metadataTagRepoSvcMock) List(ctx context.Context) ([]classificationdomain.MetadataTag, error) {
	if m.listFn != nil {
		return m.listFn(ctx)
	}
	return nil, nil
}
func (m metadataTagRepoSvcMock) ListForEntity(ctx context.Context, e string) ([]classificationdomain.MetadataTag, error) {
	if m.listForEntityFn != nil {
		return m.listForEntityFn(ctx, e)
	}
	return nil, nil
}
func (m metadataTagRepoSvcMock) Create(ctx context.Context, tag classificationdomain.MetadataTag) (classificationdomain.MetadataTag, error) {
	if m.createFn != nil {
		return m.createFn(ctx, tag)
	}
	return classificationdomain.MetadataTag{}, nil
}
func (m metadataTagRepoSvcMock) FindByID(ctx context.Context, id int64) (classificationdomain.MetadataTag, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return classificationdomain.MetadataTag{}, nil
}
func (m metadataTagRepoSvcMock) Update(ctx context.Context, in classificationdomain.MetadataTag) (classificationdomain.MetadataTag, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, in)
	}
	return classificationdomain.MetadataTag{}, nil
}
func (m metadataTagRepoSvcMock) Delete(ctx context.Context, id int64) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}
func (m metadataTagRepoSvcMock) AddTagToEntity(ctx context.Context, e string, entityID, tagID int64) error {
	if m.addTagToEntityFn != nil {
		return m.addTagToEntityFn(ctx, e, entityID, tagID)
	}
	return nil
}
func (m metadataTagRepoSvcMock) RemoveTagFromEntity(ctx context.Context, e string, entityID, tagID int64) error {
	if m.removeTagFromEntityFn != nil {
		return m.removeTagFromEntityFn(ctx, e, entityID, tagID)
	}
	return nil
}
func (m metadataTagRepoSvcMock) FindEntityTags(ctx context.Context, e string, entityID int64) ([]classificationdomain.MetadataTag, error) {
	if m.findEntityTagsFn != nil {
		return m.findEntityTagsFn(ctx, e, entityID)
	}
	return nil, nil
}
func (m metadataTagRepoSvcMock) FindEntitiesWithTag(ctx context.Context, e string, tagID int64) ([]int64, error) {
	if m.findEntitiesWithTagFn != nil {
		return m.findEntitiesWithTagFn(ctx, e, tagID)
	}
	return nil, nil
}

// --- MetadataTypeService Tests ---

func TestMetadataTypeService_AllMethods(t *testing.T) {
	dummyErr := errors.New("db error")

	t.Run("List", func(t *testing.T) {
		svc := NewMetadataTypeService(metadataTypeRepoSvcMock{
			listFn: func(ctx context.Context) ([]classificationdomain.MetadataType, error) {
				return []classificationdomain.MetadataType{{ID: 1, Name: "Type1"}}, nil
			},
		})
		res, err := svc.List(context.Background())
		if err != nil || len(res) != 1 || res[0].Name != "Type1" {
			t.Fatalf("unexpected result: %#v, err: %v", res, err)
		}

		svcErr := NewMetadataTypeService(metadataTypeRepoSvcMock{
			listFn: func(ctx context.Context) ([]classificationdomain.MetadataType, error) {
				return nil, dummyErr
			},
		})
		_, err = svcErr.List(context.Background())
		if err == nil || !strings.Contains(err.Error(), "metadata type service list") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
	})

	t.Run("ListForEntity", func(t *testing.T) {
		svc := NewMetadataTypeService(metadataTypeRepoSvcMock{
			listForEntityFn: func(ctx context.Context, e string) ([]classificationdomain.MetadataType, error) {
				return []classificationdomain.MetadataType{{ID: 2, ApplicableEntityTypes: e}}, nil
			},
		})
		res, err := svc.ListForEntity(context.Background(), "task")
		if err != nil || len(res) != 1 || res[0].ApplicableEntityTypes != "task" {
			t.Fatalf("unexpected result: %#v, err: %v", res, err)
		}

		svcErr := NewMetadataTypeService(metadataTypeRepoSvcMock{
			listForEntityFn: func(ctx context.Context, e string) ([]classificationdomain.MetadataType, error) {
				return nil, dummyErr
			},
		})
		_, err = svcErr.ListForEntity(context.Background(), "task")
		if err == nil || !strings.Contains(err.Error(), "metadata type service list for entity") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
	})

	t.Run("Create", func(t *testing.T) {
		svc := NewMetadataTypeService(metadataTypeRepoSvcMock{
			createFn: func(ctx context.Context, mt classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
				mt.ID = 10
				return mt, nil
			},
		})
		res, err := svc.Create(context.Background(), classificationdomain.MetadataType{Name: "New"})
		if err != nil || res.ID != 10 {
			t.Fatalf("unexpected result: %#v, err: %v", res, err)
		}

		svcErr := NewMetadataTypeService(metadataTypeRepoSvcMock{
			createFn: func(ctx context.Context, mt classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
				return classificationdomain.MetadataType{}, dummyErr
			},
		})
		_, err = svcErr.Create(context.Background(), classificationdomain.MetadataType{})
		if err == nil || !strings.Contains(err.Error(), "metadata type service create") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
	})

	t.Run("FindByID", func(t *testing.T) {
		svc := NewMetadataTypeService(metadataTypeRepoSvcMock{
			findByIDFn: func(ctx context.Context, id int64) (classificationdomain.MetadataType, error) {
				return classificationdomain.MetadataType{ID: id, Name: "Found"}, nil
			},
		})
		res, err := svc.FindByID(context.Background(), 5)
		if err != nil || res.ID != 5 {
			t.Fatalf("unexpected result: %#v, err: %v", res, err)
		}

		svcErr := NewMetadataTypeService(metadataTypeRepoSvcMock{
			findByIDFn: func(ctx context.Context, id int64) (classificationdomain.MetadataType, error) {
				return classificationdomain.MetadataType{}, dummyErr
			},
		})
		_, err = svcErr.FindByID(context.Background(), 5)
		if err == nil || !strings.Contains(err.Error(), "metadata type service find by id") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
	})

	t.Run("Update & Delete", func(t *testing.T) {
		svc := NewMetadataTypeService(metadataTypeRepoSvcMock{
			updateFn: func(ctx context.Context, mt classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
				return mt, nil
			},
			deleteFn: func(ctx context.Context, id int64) error {
				return nil
			},
		})
		res, err := svc.Update(context.Background(), classificationdomain.MetadataType{ID: 5, Name: "Up"})
		if err != nil || res.Name != "Up" {
			t.Fatalf("unexpected update result: %#v, err: %v", res, err)
		}
		if err := svc.Delete(context.Background(), 5); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		svcErr := NewMetadataTypeService(metadataTypeRepoSvcMock{
			updateFn: func(ctx context.Context, mt classificationdomain.MetadataType) (classificationdomain.MetadataType, error) {
				return classificationdomain.MetadataType{}, dummyErr
			},
			deleteFn: func(ctx context.Context, id int64) error { return dummyErr },
		})
		if _, err := svcErr.Update(context.Background(), classificationdomain.MetadataType{}); err == nil || !strings.Contains(err.Error(), "metadata type service update") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
		if err := svcErr.Delete(context.Background(), 5); err == nil || !strings.Contains(err.Error(), "metadata type service delete") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
	})
}

// --- MetadataCategoryService Tests ---

func TestMetadataCategoryService_AllMethods(t *testing.T) {
	dummyErr := errors.New("db error")

	t.Run("List", func(t *testing.T) {
		svc := NewMetadataCategoryService(metadataCategoryRepoSvcMock{
			listFn: func(ctx context.Context) ([]classificationdomain.MetadataCategory, error) {
				return []classificationdomain.MetadataCategory{{ID: 1, Name: "Cat1"}}, nil
			},
		})
		res, err := svc.List(context.Background())
		if err != nil || len(res) != 1 {
			t.Fatalf("unexpected result: %#v, err: %v", res, err)
		}

		svcErr := NewMetadataCategoryService(metadataCategoryRepoSvcMock{
			listFn: func(ctx context.Context) ([]classificationdomain.MetadataCategory, error) {
				return nil, dummyErr
			},
		})
		_, err = svcErr.List(context.Background())
		if err == nil || !strings.Contains(err.Error(), "metadata category service list") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
	})

	t.Run("ListForEntity", func(t *testing.T) {
		svc := NewMetadataCategoryService(metadataCategoryRepoSvcMock{
			listForEntityFn: func(ctx context.Context, e string) ([]classificationdomain.MetadataCategory, error) {
				return []classificationdomain.MetadataCategory{{ID: 2, ApplicableEntityTypes: e}}, nil
			},
		})
		res, err := svc.ListForEntity(context.Background(), "person")
		if err != nil || len(res) != 1 {
			t.Fatalf("unexpected result: %#v, err: %v", res, err)
		}

		svcErr := NewMetadataCategoryService(metadataCategoryRepoSvcMock{
			listForEntityFn: func(ctx context.Context, e string) ([]classificationdomain.MetadataCategory, error) {
				return nil, dummyErr
			},
		})
		_, err = svcErr.ListForEntity(context.Background(), "person")
		if err == nil || !strings.Contains(err.Error(), "metadata category service list for entity") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
	})

	t.Run("Create", func(t *testing.T) {
		svc := NewMetadataCategoryService(metadataCategoryRepoSvcMock{
			createFn: func(ctx context.Context, mc classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error) {
				mc.ID = 10
				return mc, nil
			},
		})
		res, err := svc.Create(context.Background(), classificationdomain.MetadataCategory{Name: "Cat"})
		if err != nil || res.ID != 10 {
			t.Fatalf("unexpected result: %#v, err: %v", res, err)
		}

		svcErr := NewMetadataCategoryService(metadataCategoryRepoSvcMock{
			createFn: func(ctx context.Context, mc classificationdomain.MetadataCategory) (classificationdomain.MetadataCategory, error) {
				return classificationdomain.MetadataCategory{}, dummyErr
			},
		})
		_, err = svcErr.Create(context.Background(), classificationdomain.MetadataCategory{})
		if err == nil || !strings.Contains(err.Error(), "metadata category service create") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
	})

	t.Run("FindByID", func(t *testing.T) {
		svc := NewMetadataCategoryService(metadataCategoryRepoSvcMock{
			findByIDFn: func(ctx context.Context, id int64) (classificationdomain.MetadataCategory, error) {
				return classificationdomain.MetadataCategory{ID: id}, nil
			},
		})
		res, err := svc.FindByID(context.Background(), 7)
		if err != nil || res.ID != 7 {
			t.Fatalf("unexpected result: %#v, err: %v", res, err)
		}

		svcErr := NewMetadataCategoryService(metadataCategoryRepoSvcMock{
			findByIDFn: func(ctx context.Context, id int64) (classificationdomain.MetadataCategory, error) {
				return classificationdomain.MetadataCategory{}, dummyErr
			},
		})
		_, err = svcErr.FindByID(context.Background(), 7)
		if err == nil || !strings.Contains(err.Error(), "metadata category service find by id") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		svc := NewMetadataCategoryService(metadataCategoryRepoSvcMock{
			deleteFn: func(ctx context.Context, id int64) error {
				return nil
			},
		})
		if err := svc.Delete(context.Background(), 7); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		svcErr := NewMetadataCategoryService(metadataCategoryRepoSvcMock{
			deleteFn: func(ctx context.Context, id int64) error {
				return dummyErr
			},
		})
		if err := svcErr.Delete(context.Background(), 7); err == nil || !strings.Contains(err.Error(), "metadata category service delete") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
	})
}

// --- MetadataTagService Tests ---

func TestMetadataTagService_AllMethods(t *testing.T) {
	dummyErr := errors.New("db error")

	t.Run("List & ListForEntity", func(t *testing.T) {
		svc := NewMetadataTagService(metadataTagRepoSvcMock{
			listFn: func(ctx context.Context) ([]classificationdomain.MetadataTag, error) {
				return []classificationdomain.MetadataTag{{ID: 1, Name: "Tag1"}}, nil
			},
			listForEntityFn: func(ctx context.Context, e string) ([]classificationdomain.MetadataTag, error) {
				return []classificationdomain.MetadataTag{{ID: 2, Name: "Tag2"}}, nil
			},
		})

		res1, err := svc.List(context.Background())
		if err != nil || len(res1) != 1 {
			t.Fatalf("unexpected list result: %#v, err: %v", res1, err)
		}

		res2, err := svc.ListForEntity(context.Background(), "task")
		if err != nil || len(res2) != 1 {
			t.Fatalf("unexpected listForEntity result: %#v, err: %v", res2, err)
		}

		svcErr := NewMetadataTagService(metadataTagRepoSvcMock{
			listFn:          func(ctx context.Context) ([]classificationdomain.MetadataTag, error) { return nil, dummyErr },
			listForEntityFn: func(ctx context.Context, e string) ([]classificationdomain.MetadataTag, error) { return nil, dummyErr },
		})
		if _, err := svcErr.List(context.Background()); err == nil || !strings.Contains(err.Error(), "metadata tag service list") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
		if _, err := svcErr.ListForEntity(context.Background(), "task"); err == nil || !strings.Contains(err.Error(), "metadata tag service list for entity") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
	})

	t.Run("Create & FindByID", func(t *testing.T) {
		svc := NewMetadataTagService(metadataTagRepoSvcMock{
			createFn: func(ctx context.Context, tag classificationdomain.MetadataTag) (classificationdomain.MetadataTag, error) {
				tag.ID = 100
				return tag, nil
			},
			findByIDFn: func(ctx context.Context, id int64) (classificationdomain.MetadataTag, error) {
				return classificationdomain.MetadataTag{ID: id, Name: "FoundTag"}, nil
			},
		})

		created, err := svc.Create(context.Background(), classificationdomain.MetadataTag{Name: "Tag"})
		if err != nil || created.ID != 100 {
			t.Fatalf("unexpected create: %#v, err: %v", created, err)
		}

		found, err := svc.FindByID(context.Background(), 100)
		if err != nil || found.Name != "FoundTag" {
			t.Fatalf("unexpected findByID: %#v, err: %v", found, err)
		}

		svcErr := NewMetadataTagService(metadataTagRepoSvcMock{
			createFn: func(ctx context.Context, tag classificationdomain.MetadataTag) (classificationdomain.MetadataTag, error) {
				return classificationdomain.MetadataTag{}, dummyErr
			},
			findByIDFn: func(ctx context.Context, id int64) (classificationdomain.MetadataTag, error) {
				return classificationdomain.MetadataTag{}, dummyErr
			},
		})
		if _, err := svcErr.Create(context.Background(), classificationdomain.MetadataTag{}); err == nil || !strings.Contains(err.Error(), "metadata tag service create") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
		if _, err := svcErr.FindByID(context.Background(), 1); err == nil || !strings.Contains(err.Error(), "metadata tag service find by id") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
	})

	t.Run("Delete & Tag Operations", func(t *testing.T) {
		svc := NewMetadataTagService(metadataTagRepoSvcMock{
			deleteFn:              func(ctx context.Context, id int64) error { return nil },
			addTagToEntityFn:      func(ctx context.Context, e string, eid, tagID int64) error { return nil },
			removeTagFromEntityFn: func(ctx context.Context, e string, eid, tagID int64) error { return nil },
			findEntityTagsFn: func(ctx context.Context, e string, eid int64) ([]classificationdomain.MetadataTag, error) {
				return []classificationdomain.MetadataTag{{ID: 99}}, nil
			},
		})

		if err := svc.Delete(context.Background(), 1); err != nil {
			t.Fatalf("unexpected delete err: %v", err)
		}
		if err := svc.AddTagToEntity(context.Background(), "task", 1, 2); err != nil {
			t.Fatalf("unexpected addTag err: %v", err)
		}
		if err := svc.RemoveTagFromEntity(context.Background(), "task", 1, 2); err != nil {
			t.Fatalf("unexpected removeTag err: %v", err)
		}
		tags, err := svc.FindEntityTags(context.Background(), "task", 1)
		if err != nil || len(tags) != 1 {
			t.Fatalf("unexpected findEntityTags: %#v, err: %v", tags, err)
		}

		svcErr := NewMetadataTagService(metadataTagRepoSvcMock{
			deleteFn:              func(ctx context.Context, id int64) error { return dummyErr },
			addTagToEntityFn:      func(ctx context.Context, e string, eid, tagID int64) error { return dummyErr },
			removeTagFromEntityFn: func(ctx context.Context, e string, eid, tagID int64) error { return dummyErr },
			findEntityTagsFn: func(ctx context.Context, e string, eid int64) ([]classificationdomain.MetadataTag, error) {
				return nil, dummyErr
			},
			findEntitiesWithTagFn: func(ctx context.Context, e string, tagID int64) ([]int64, error) { return nil, dummyErr },
		})
		if err := svcErr.Delete(context.Background(), 1); err == nil || !strings.Contains(err.Error(), "metadata tag service delete") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
		if err := svcErr.AddTagToEntity(context.Background(), "task", 1, 2); err == nil || !strings.Contains(err.Error(), "metadata tag service add tag to entity") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
		if err := svcErr.RemoveTagFromEntity(context.Background(), "task", 1, 2); err == nil || !strings.Contains(err.Error(), "metadata tag service remove tag from entity") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
		if _, err := svcErr.FindEntityTags(context.Background(), "task", 1); err == nil || !strings.Contains(err.Error(), "metadata tag service find entity tags") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
		if _, err := svcErr.FindEntitiesWithTag(context.Background(), "task", 1); err == nil || !strings.Contains(err.Error(), "metadata tag service find entities with tag") {
			t.Fatalf("expected wrapped error, got: %v", err)
		}
	})
}
