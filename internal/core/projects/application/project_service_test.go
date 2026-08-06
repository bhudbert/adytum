package application

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	projectsdomain "adytum/internal/core/projects/domain"
)

type projectRepoMock struct {
	listFn     func(context.Context) ([]projectsdomain.Project, error)
	createFn   func(context.Context, projectsdomain.Project) (projectsdomain.Project, error)
	findByIDFn func(context.Context, int64) (projectsdomain.Project, error)
	updateFn   func(context.Context, projectsdomain.Project) (projectsdomain.Project, error)
	deleteFn   func(context.Context, int64) error
}

func (m projectRepoMock) List(ctx context.Context) ([]projectsdomain.Project, error) {
	if m.listFn == nil {
		return nil, nil
	}
	return m.listFn(ctx)
}

func (m projectRepoMock) Create(ctx context.Context, in projectsdomain.Project) (projectsdomain.Project, error) {
	if m.createFn == nil {
		return projectsdomain.Project{}, nil
	}
	return m.createFn(ctx, in)
}

func (m projectRepoMock) FindByID(ctx context.Context, id int64) (projectsdomain.Project, error) {
	if m.findByIDFn == nil {
		return projectsdomain.Project{}, nil
	}
	return m.findByIDFn(ctx, id)
}

func (m projectRepoMock) Update(ctx context.Context, in projectsdomain.Project) (projectsdomain.Project, error) {
	if m.updateFn == nil {
		return projectsdomain.Project{}, nil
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
	expected := []projectsdomain.Project{{ID: 1, Name: "Project A"}}
	svc := NewProjectService(projectRepoMock{
		listFn: func(context.Context) ([]projectsdomain.Project, error) {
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
	input := projectsdomain.Project{Name: "New Project", Description: "A test project"}
	svc := NewProjectService(projectRepoMock{
		createFn: func(_ context.Context, got projectsdomain.Project) (projectsdomain.Project, error) {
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
	repoErr := projectsdomain.ErrInvalidProject
	svc := NewProjectService(projectRepoMock{
		createFn: func(context.Context, projectsdomain.Project) (projectsdomain.Project, error) {
			return projectsdomain.Project{}, repoErr
		},
	})

	_, err := svc.Create(context.Background(), projectsdomain.Project{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, projectsdomain.ErrInvalidProject) {
		t.Fatalf("expected wrapped projectsdomain.ErrInvalidProject, got: %v", err)
	}
	if !strings.Contains(err.Error(), "project service create") {
		t.Fatalf("expected contextual message, got: %v", err)
	}
}

func TestProjectServiceFindByID(t *testing.T) {
	svc := NewProjectService(projectRepoMock{
		findByIDFn: func(_ context.Context, id int64) (projectsdomain.Project, error) {
			if id != 10 {
				t.Fatalf("unexpected id: %d", id)
			}
			return projectsdomain.Project{ID: 10, Name: "Project B"}, nil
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
	input := projectsdomain.Project{ID: 3, Name: "Updated", Description: "Updated desc"}
	svc := NewProjectService(projectRepoMock{
		updateFn: func(_ context.Context, got projectsdomain.Project) (projectsdomain.Project, error) {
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

// Les tests des services metadata ont ete deplaces vers
// internal/shared/classification/application/metadata_service_test.go.
