package application

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	projectsdomain "adytum/internal/core/projects/domain"
)

type taskRepoMock struct {
	listFn          func(context.Context) ([]projectsdomain.Task, error)
	listByProjectFn func(context.Context, int64) ([]projectsdomain.Task, error)
	createFn        func(context.Context, string, int64) (projectsdomain.Task, error)
	findByIDFn      func(context.Context, int64) (projectsdomain.Task, error)
	updateFn        func(context.Context, projectsdomain.Task) (projectsdomain.Task, error)
	deleteFn        func(context.Context, int64) error
}

func (m taskRepoMock) List(ctx context.Context) ([]projectsdomain.Task, error) {
	if m.listFn == nil {
		return nil, nil
	}
	return m.listFn(ctx)
}

func (m taskRepoMock) ListByProject(ctx context.Context, projectID int64) ([]projectsdomain.Task, error) {
	if m.listByProjectFn == nil {
		return nil, nil
	}
	return m.listByProjectFn(ctx, projectID)
}

func (m taskRepoMock) Create(ctx context.Context, title string, projectID int64) (projectsdomain.Task, error) {
	if m.createFn == nil {
		return projectsdomain.Task{}, nil
	}
	return m.createFn(ctx, title, projectID)
}

func (m taskRepoMock) FindByID(ctx context.Context, id int64) (projectsdomain.Task, error) {
	if m.findByIDFn == nil {
		return projectsdomain.Task{}, nil
	}
	return m.findByIDFn(ctx, id)
}

func (m taskRepoMock) Update(ctx context.Context, task projectsdomain.Task) (projectsdomain.Task, error) {
	if m.updateFn == nil {
		return projectsdomain.Task{}, nil
	}
	return m.updateFn(ctx, task)
}

func (m taskRepoMock) Delete(ctx context.Context, id int64) error {
	if m.deleteFn == nil {
		return nil
	}
	return m.deleteFn(ctx, id)
}

func TestTaskServiceList(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), "trace", "list-ok")
		now := time.Now().UTC()
		expected := []projectsdomain.Task{{ID: 1, Title: "A", CreatedAt: now, UpdatedAt: now}}

		svc := NewTaskService(taskRepoMock{
			listFn: func(gotCtx context.Context) ([]projectsdomain.Task, error) {
				if gotCtx.Value("trace") != "list-ok" {
					t.Fatalf("context not forwarded")
				}
				return expected, nil
			},
		})

		tasks, err := svc.List(ctx)
		if err != nil {
			t.Fatalf("List returned error: %v", err)
		}
		if len(tasks) != 1 || tasks[0].Title != "A" {
			t.Fatalf("unexpected tasks: %#v", tasks)
		}
	})

	t.Run("wraps repository error", func(t *testing.T) {
		repoErr := errors.New("db down")
		svc := NewTaskService(taskRepoMock{
			listFn: func(context.Context) ([]projectsdomain.Task, error) {
				return nil, repoErr
			},
		})

		_, err := svc.List(context.Background())
		if err == nil {
			t.Fatal("expected error")
		}
		if !errors.Is(err, repoErr) {
			t.Fatalf("expected wrapped repo error, got: %v", err)
		}
		if !strings.Contains(err.Error(), "task service list") {
			t.Fatalf("expected contextual message, got: %v", err)
		}
	})
}

func TestTaskServiceCreate(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		expectedTitle := "Write tests"
		svc := NewTaskService(taskRepoMock{
			createFn: func(_ context.Context, gotTitle string, gotProjectID int64) (projectsdomain.Task, error) {
				if gotTitle != expectedTitle || gotProjectID != 0 {
					t.Fatalf("unexpected title or projectID: %q, %d", gotTitle, gotProjectID)
				}
				return projectsdomain.Task{ID: 12, Title: gotTitle}, nil
			},
		})

		task, err := svc.Create(context.Background(), expectedTitle)
		if err != nil {
			t.Fatalf("Create returned error: %v", err)
		}
		if task.ID != 12 || task.Title != expectedTitle {
			t.Fatalf("unexpected task: %#v", task)
		}
	})

	t.Run("wraps repository error", func(t *testing.T) {
		repoErr := projectsdomain.ErrInvalidTitle
		svc := NewTaskService(taskRepoMock{
			createFn: func(context.Context, string, int64) (projectsdomain.Task, error) {
				return projectsdomain.Task{}, repoErr
			},
		})

		_, err := svc.Create(context.Background(), "")
		if err == nil {
			t.Fatal("expected error")
		}
		if !errors.Is(err, projectsdomain.ErrInvalidTitle) {
			t.Fatalf("expected wrapped projectsdomain.ErrInvalidTitle, got: %v", err)
		}
		if !strings.Contains(err.Error(), "task service create") {
			t.Fatalf("expected contextual message, got: %v", err)
		}
	})
}

func TestTaskServiceCreateInProject(t *testing.T) {
	svc := NewTaskService(taskRepoMock{
		createFn: func(_ context.Context, title string, projectID int64) (projectsdomain.Task, error) {
			if title != "Implement API" || projectID != 42 {
				t.Fatalf("unexpected input: %q %d", title, projectID)
			}
			return projectsdomain.Task{ID: 99, Title: title, ProjectID: projectID}, nil
		},
	})

	task, err := svc.CreateInProject(context.Background(), "Implement API", 42)
	if err != nil {
		t.Fatalf("CreateInProject returned error: %v", err)
	}
	if task.ID != 99 || task.ProjectID != 42 {
		t.Fatalf("unexpected task: %#v", task)
	}
}

func TestTaskServiceDelete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		var gotID int64
		svc := NewTaskService(taskRepoMock{
			deleteFn: func(_ context.Context, id int64) error {
				gotID = id
				return nil
			},
		})

		if err := svc.Delete(context.Background(), 55); err != nil {
			t.Fatalf("Delete returned error: %v", err)
		}
		if gotID != 55 {
			t.Fatalf("expected id 55, got %d", gotID)
		}
	})

	t.Run("wraps repository error", func(t *testing.T) {
		repoErr := errors.New("not found")
		svc := NewTaskService(taskRepoMock{
			deleteFn: func(context.Context, int64) error {
				return repoErr
			},
		})

		err := svc.Delete(context.Background(), 1)
		if err == nil {
			t.Fatal("expected error")
		}
		if !errors.Is(err, repoErr) {
			t.Fatalf("expected wrapped repo error, got: %v", err)
		}
		if !strings.Contains(err.Error(), "task service delete") {
			t.Fatalf("expected contextual message, got: %v", err)
		}
	})
}

func TestTaskServiceFindByID(t *testing.T) {
	svc := NewTaskService(taskRepoMock{
		findByIDFn: func(_ context.Context, id int64) (projectsdomain.Task, error) {
			if id != 42 {
				t.Fatalf("unexpected id: %d", id)
			}
			return projectsdomain.Task{ID: 42, Title: "Find me"}, nil
		},
	})

	task, err := svc.FindByID(context.Background(), 42)
	if err != nil {
		t.Fatalf("FindByID returned error: %v", err)
	}
	if task.ID != 42 || task.Title != "Find me" {
		t.Fatalf("unexpected task: %#v", task)
	}
}

func TestTaskServiceUpdate(t *testing.T) {
	input := projectsdomain.Task{ID: 10, Title: "Updated Title"}
	svc := NewTaskService(taskRepoMock{
		updateFn: func(_ context.Context, got projectsdomain.Task) (projectsdomain.Task, error) {
			if got.ID != 10 {
				t.Fatalf("unexpected id: %d", got.ID)
			}
			return got, nil
		},
	})

	updated, err := svc.Update(context.Background(), input)
	if err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if updated.ID != 10 {
		t.Fatalf("unexpected task: %#v", updated)
	}
}

func TestTaskServiceListByProject(t *testing.T) {
	expected := []projectsdomain.Task{{ID: 1, Title: "Task 1", ProjectID: 5}, {ID: 2, Title: "Task 2", ProjectID: 5}}
	svc := NewTaskService(taskRepoMock{
		listByProjectFn: func(_ context.Context, projectID int64) ([]projectsdomain.Task, error) {
			if projectID != 5 {
				t.Fatalf("unexpected project id: %d", projectID)
			}
			return expected, nil
		},
	})

	tasks, err := svc.ListByProject(context.Background(), 5)
	if err != nil {
		t.Fatalf("ListByProject returned error: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
}
