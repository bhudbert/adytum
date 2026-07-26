package services

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"adytum/internal/domain"
)

type projectRepoMock struct {
	listFn     func(context.Context) ([]domain.Project, error)
	createFn   func(context.Context, domain.Project) (domain.Project, error)
	findByIDFn func(context.Context, int64) (domain.Project, error)
	updateFn   func(context.Context, domain.Project) (domain.Project, error)
	deleteFn   func(context.Context, int64) error
}

func (m projectRepoMock) List(ctx context.Context) ([]domain.Project, error) {
	if m.listFn == nil {
		return nil, nil
	}
	return m.listFn(ctx)
}

func (m projectRepoMock) Create(ctx context.Context, in domain.Project) (domain.Project, error) {
	if m.createFn == nil {
		return domain.Project{}, nil
	}
	return m.createFn(ctx, in)
}

func (m projectRepoMock) FindByID(ctx context.Context, id int64) (domain.Project, error) {
	if m.findByIDFn == nil {
		return domain.Project{}, nil
	}
	return m.findByIDFn(ctx, id)
}

func (m projectRepoMock) Update(ctx context.Context, in domain.Project) (domain.Project, error) {
	if m.updateFn == nil {
		return domain.Project{}, nil
	}
	return m.updateFn(ctx, in)
}

func (m projectRepoMock) Delete(ctx context.Context, id int64) error {
	if m.deleteFn == nil {
		return nil
	}
	return m.deleteFn(ctx, id)
}

func TestProjectServiceList(t *testing.T) {
	expected := []domain.Project{{ID: 1, Name: "Project A"}}
	svc := NewProjectService(projectRepoMock{
		listFn: func(context.Context) ([]domain.Project, error) {
			return expected, nil
		},
	})

	projects, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if !reflect.DeepEqual(projects, expected) {
		t.Fatalf("unexpected projects: %#v", projects)
	}
}

func TestProjectServiceCreate(t *testing.T) {
	input := domain.Project{Name: "New Project", Description: "A test project"}
	svc := NewProjectService(projectRepoMock{
		createFn: func(_ context.Context, got domain.Project) (domain.Project, error) {
			if !reflect.DeepEqual(got, input) {
				t.Fatalf("unexpected create input: %#v", got)
			}
			got.ID = 5
			return got, nil
		},
	})

	created, err := svc.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if created.ID != 5 || created.Name != "New Project" {
		t.Fatalf("unexpected project: %#v", created)
	}
}

func TestProjectServiceCreateWrapsError(t *testing.T) {
	repoErr := domain.ErrInvalidProject
	svc := NewProjectService(projectRepoMock{
		createFn: func(context.Context, domain.Project) (domain.Project, error) {
			return domain.Project{}, repoErr
		},
	})

	_, err := svc.Create(context.Background(), domain.Project{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, domain.ErrInvalidProject) {
		t.Fatalf("expected wrapped domain.ErrInvalidProject, got: %v", err)
	}
	if !strings.Contains(err.Error(), "project service create") {
		t.Fatalf("expected contextual message, got: %v", err)
	}
}

func TestProjectServiceFindByID(t *testing.T) {
	svc := NewProjectService(projectRepoMock{
		findByIDFn: func(_ context.Context, id int64) (domain.Project, error) {
			if id != 10 {
				t.Fatalf("unexpected id: %d", id)
			}
			return domain.Project{ID: 10, Name: "Project B"}, nil
		},
	})

	project, err := svc.FindByID(context.Background(), 10)
	if err != nil {
		t.Fatalf("FindByID returned error: %v", err)
	}
	if project.ID != 10 || project.Name != "Project B" {
		t.Fatalf("unexpected project: %#v", project)
	}
}

func TestProjectServiceUpdate(t *testing.T) {
	input := domain.Project{ID: 3, Name: "Updated", Description: "Updated desc"}
	svc := NewProjectService(projectRepoMock{
		updateFn: func(_ context.Context, got domain.Project) (domain.Project, error) {
			if got.ID != 3 {
				t.Fatalf("unexpected id: %d", got.ID)
			}
			return got, nil
		},
	})

	updated, err := svc.Update(context.Background(), input)
	if err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if updated.ID != 3 {
		t.Fatalf("unexpected project: %#v", updated)
	}
}

func TestProjectServiceDelete(t *testing.T) {
	var gotID int64
	svc := NewProjectService(projectRepoMock{
		deleteFn: func(_ context.Context, id int64) error {
			gotID = id
			return nil
		},
	})

	if err := svc.Delete(context.Background(), 20); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
	if gotID != 20 {
		t.Fatalf("expected id 20, got %d", gotID)
	}
}

// ProjectTypeService tests

type metadataTypeRepoMock struct {
	listFn     func(context.Context) ([]domain.MetadataType, error)
	listForEntityFn func(context.Context, string) ([]domain.MetadataType, error)
	createFn   func(context.Context, domain.MetadataType) (domain.MetadataType, error)
	findByIDFn func(context.Context, int64) (domain.MetadataType, error)
	deleteFn   func(context.Context, int64) error
}


// ProjectTagService tests

type metadataTagRepoMock struct {
	listFn                  func(context.Context) ([]domain.MetadataTag, error)
	listForEntityFn         func(context.Context, string) ([]domain.MetadataTag, error)
	createFn                func(context.Context, domain.MetadataTag) (domain.MetadataTag, error)
	findByIDFn              func(context.Context, int64) (domain.MetadataTag, error)
	updateFn                func(context.Context, domain.MetadataTag) (domain.MetadataTag, error)
	deleteFn                func(context.Context, int64) error
	addTagToEntityFn        func(context.Context, string, int64, int64) error
	removeTagFromEntityFn   func(context.Context, string, int64, int64) error
	findEntityTagsFn        func(context.Context, string, int64) ([]domain.MetadataTag, error)
	findEntitiesWithTagFn   func(context.Context, string, int64) ([]int64, error)
}

func (m metadataTagRepoMock) List(ctx context.Context) ([]domain.MetadataTag, error) {
	if m.listFn == nil {
		return nil, nil
	}
	return m.listFn(ctx)
}

func (m metadataTagRepoMock) ListForEntity(ctx context.Context, entityType string) ([]domain.MetadataTag, error) {
	if m.listForEntityFn == nil {
		return nil, nil
	}
	return m.listForEntityFn(ctx, entityType)
}

func (m metadataTagRepoMock) Create(ctx context.Context, in domain.MetadataTag) (domain.MetadataTag, error) {
	if m.createFn == nil {
		return domain.MetadataTag{}, nil
	}
	return m.createFn(ctx, in)
}

func (m metadataTagRepoMock) FindByID(ctx context.Context, id int64) (domain.MetadataTag, error) {
	if m.findByIDFn == nil {
		return domain.MetadataTag{}, nil
	}
	return m.findByIDFn(ctx, id)
}

func (m metadataTagRepoMock) Update(ctx context.Context, in domain.MetadataTag) (domain.MetadataTag, error) {
	if m.updateFn == nil {
		return domain.MetadataTag{}, nil
	}
	return m.updateFn(ctx, in)
}

func (m metadataTagRepoMock) Delete(ctx context.Context, id int64) error {
	if m.deleteFn == nil {
		return nil
	}
	return m.deleteFn(ctx, id)
}

func (m metadataTagRepoMock) AddTagToEntity(ctx context.Context, entityType string, eID, tID int64) error {
	if m.addTagToEntityFn == nil {
		return nil
	}
	return m.addTagToEntityFn(ctx, entityType, eID, tID)
}

func (m metadataTagRepoMock) RemoveTagFromEntity(ctx context.Context, entityType string, eID, tID int64) error {
	if m.removeTagFromEntityFn == nil {
		return nil
	}
	return m.removeTagFromEntityFn(ctx, entityType, eID, tID)
}

func (m metadataTagRepoMock) FindEntityTags(ctx context.Context, entityType string, eID int64) ([]domain.MetadataTag, error) {
	if m.findEntityTagsFn == nil {
		return nil, nil
	}
	return m.findEntityTagsFn(ctx, entityType, eID)
}

func (m metadataTagRepoMock) FindEntitiesWithTag(ctx context.Context, entityType string, tID int64) ([]int64, error) {
	if m.findEntitiesWithTagFn == nil {
		return nil, nil
	}
	return m.findEntitiesWithTagFn(ctx, entityType, tID)
}

func TestProjectTagServiceAddTagToEntity(t *testing.T) {
	var gotEntityType string
	var gotEntityID, gotTagID int64
	svc := NewMetadataTagService(metadataTagRepoMock{
		addTagToEntityFn: func(_ context.Context, eType string, eID, tID int64) error {
			gotEntityType = eType
			gotEntityID = eID
			gotTagID = tID
			return nil
		},
	})

	if err := svc.AddTagToEntity(context.Background(), "project", 5, 3); err != nil {
		t.Fatalf("AddTagToEntity returned error: %v", err)
	}
	if gotEntityType != "project" || gotEntityID != 5 || gotTagID != 3 {
		t.Fatalf("expected project/5/3, got %s/%d/%d", gotEntityType, gotEntityID, gotTagID)
	}
}

func TestProjectTagServiceFindEntityTags(t *testing.T) {
	expected := []domain.MetadataTag{{ID: 1, Name: "urgent"}}
	svc := NewMetadataTagService(metadataTagRepoMock{
		findEntityTagsFn: func(_ context.Context, eType string, eID int64) ([]domain.MetadataTag, error) {
			if eType != "project" || eID != 7 {
				t.Fatalf("unexpected entity type/id: %s/%d", eType, eID)
			}
			return expected, nil
		},
	})

	tags, err := svc.FindEntityTags(context.Background(), "project", 7)
	if err != nil {
		t.Fatalf("FindEntityTags returned error: %v", err)
	}
	if !reflect.DeepEqual(tags, expected) {
		t.Fatalf("unexpected tags: %#v", tags)
	}
}

