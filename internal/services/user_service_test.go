package services

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"adytum/internal/domain"
)

type userRepoMock struct {
	listFn     func(context.Context) ([]domain.User, error)
	createFn   func(context.Context, domain.User) (domain.User, error)
	findByIDFn func(context.Context, int64) (domain.User, error)
	updateFn   func(context.Context, domain.User) (domain.User, error)
	deleteFn   func(context.Context, int64) error
}

func (m userRepoMock) List(ctx context.Context) ([]domain.User, error) {
	if m.listFn == nil {
		return nil, nil
	}
	return m.listFn(ctx)
}

func (m userRepoMock) Create(ctx context.Context, in domain.User) (domain.User, error) {
	if m.createFn == nil {
		return domain.User{}, nil
	}
	return m.createFn(ctx, in)
}

func (m userRepoMock) FindByID(ctx context.Context, id int64) (domain.User, error) {
	if m.findByIDFn == nil {
		return domain.User{}, nil
	}
	return m.findByIDFn(ctx, id)
}

func (m userRepoMock) Update(ctx context.Context, in domain.User) (domain.User, error) {
	if m.updateFn == nil {
		return domain.User{}, nil
	}
	return m.updateFn(ctx, in)
}

func (m userRepoMock) Delete(ctx context.Context, id int64) error {
	if m.deleteFn == nil {
		return nil
	}
	return m.deleteFn(ctx, id)
}

func TestUserServiceList(t *testing.T) {
	expected := []domain.User{{ID: 1, FirstName: "Ada"}}
	svc := NewUserService(userRepoMock{
		listFn: func(context.Context) ([]domain.User, error) {
			return expected, nil
		},
	})

	users, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if !reflect.DeepEqual(users, expected) {
		t.Fatalf("unexpected users: %#v", users)
	}
}

func TestUserServiceListWrapsError(t *testing.T) {
	repoErr := errors.New("query failed")
	svc := NewUserService(userRepoMock{
		listFn: func(context.Context) ([]domain.User, error) {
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
	if !strings.Contains(err.Error(), "user service list") {
		t.Fatalf("expected contextual message, got: %v", err)
	}
}

func TestUserServiceCreate(t *testing.T) {
	input := domain.User{FirstName: "Grace", LastName: "Hopper", BirthDate: time.Now().UTC()}
	svc := NewUserService(userRepoMock{
		createFn: func(_ context.Context, got domain.User) (domain.User, error) {
			if !reflect.DeepEqual(got, input) {
				t.Fatalf("unexpected create input: %#v", got)
			}
			got.ID = 9
			return got, nil
		},
	})

	created, err := svc.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if created.ID != 9 || created.FirstName != "Grace" {
		t.Fatalf("unexpected user: %#v", created)
	}
}

func TestUserServiceCreateWrapsError(t *testing.T) {
	repoErr := domain.ErrInvalidUserInput
	svc := NewUserService(userRepoMock{
		createFn: func(context.Context, domain.User) (domain.User, error) {
			return domain.User{}, repoErr
		},
	})

	_, err := svc.Create(context.Background(), domain.User{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, domain.ErrInvalidUserInput) {
		t.Fatalf("expected wrapped domain.ErrInvalidUserInput, got: %v", err)
	}
	if !strings.Contains(err.Error(), "user service create") {
		t.Fatalf("expected contextual message, got: %v", err)
	}
}

func TestUserServiceFindByID(t *testing.T) {
	svc := NewUserService(userRepoMock{
		findByIDFn: func(_ context.Context, id int64) (domain.User, error) {
			if id != 42 {
				t.Fatalf("unexpected id: %d", id)
			}
			return domain.User{ID: 42, FirstName: "Linus"}, nil
		},
	})

	user, err := svc.FindByID(context.Background(), 42)
	if err != nil {
		t.Fatalf("FindByID returned error: %v", err)
	}
	if user.ID != 42 || user.FirstName != "Linus" {
		t.Fatalf("unexpected user: %#v", user)
	}
}

func TestUserServiceFindByIDWrapsError(t *testing.T) {
	repoErr := errors.New("not found")
	svc := NewUserService(userRepoMock{
		findByIDFn: func(context.Context, int64) (domain.User, error) {
			return domain.User{}, repoErr
		},
	})

	_, err := svc.FindByID(context.Background(), 10)
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected wrapped repo error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "user service find by id") {
		t.Fatalf("expected contextual message, got: %v", err)
	}
}

func TestUserServiceUpdate(t *testing.T) {
	input := domain.User{ID: 7, FirstName: "Grace", LastName: "Hopper", BirthDate: time.Now().UTC()}
	svc := NewUserService(userRepoMock{
		updateFn: func(_ context.Context, got domain.User) (domain.User, error) {
			if got.ID != input.ID {
				t.Fatalf("unexpected update id: %d", got.ID)
			}
			return got, nil
		},
	})

	updated, err := svc.Update(context.Background(), input)
	if err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if updated.ID != input.ID {
		t.Fatalf("unexpected updated user: %#v", updated)
	}
}

func TestUserServiceUpdateWrapsError(t *testing.T) {
	repoErr := errors.New("update failed")
	svc := NewUserService(userRepoMock{
		updateFn: func(context.Context, domain.User) (domain.User, error) {
			return domain.User{}, repoErr
		},
	})

	_, err := svc.Update(context.Background(), domain.User{ID: 1})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected wrapped repo error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "user service update") {
		t.Fatalf("expected contextual message, got: %v", err)
	}
}

func TestUserServiceDelete(t *testing.T) {
	var gotID int64
	svc := NewUserService(userRepoMock{
		deleteFn: func(_ context.Context, id int64) error {
			gotID = id
			return nil
		},
	})

	if err := svc.Delete(context.Background(), 77); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
	if gotID != 77 {
		t.Fatalf("expected id 77, got %d", gotID)
	}
}

func TestUserServiceDeleteWrapsError(t *testing.T) {
	repoErr := errors.New("delete failed")
	svc := NewUserService(userRepoMock{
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
	if !strings.Contains(err.Error(), "user service delete") {
		t.Fatalf("expected contextual message, got: %v", err)
	}
}

