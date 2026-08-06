package application

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	identitydomain "adytum/internal/shared/identity/domain"
)

type personRepoMock struct {
	listFn     func(context.Context) ([]identitydomain.Person, error)
	createFn   func(context.Context, identitydomain.Person) (identitydomain.Person, error)
	findByIDFn func(context.Context, int64) (identitydomain.Person, error)
	updateFn   func(context.Context, identitydomain.Person) (identitydomain.Person, error)
	deleteFn   func(context.Context, int64) error
}

func (m personRepoMock) List(ctx context.Context) ([]identitydomain.Person, error) {
	if m.listFn == nil {
		return nil, nil
	}
	return m.listFn(ctx)
}

func (m personRepoMock) Create(ctx context.Context, in identitydomain.Person) (identitydomain.Person, error) {
	if m.createFn == nil {
		return identitydomain.Person{}, nil
	}
	return m.createFn(ctx, in)
}

func (m personRepoMock) FindByID(ctx context.Context, id int64) (identitydomain.Person, error) {
	if m.findByIDFn == nil {
		return identitydomain.Person{}, nil
	}
	return m.findByIDFn(ctx, id)
}

func (m personRepoMock) Update(ctx context.Context, in identitydomain.Person) (identitydomain.Person, error) {
	if m.updateFn == nil {
		return identitydomain.Person{}, nil
	}
	return m.updateFn(ctx, in)
}

func (m personRepoMock) Delete(ctx context.Context, id int64) error {
	if m.deleteFn == nil {
		return nil
	}
	return m.deleteFn(ctx, id)
}

func TestPersonServiceList(t *testing.T) {
	expected := []identitydomain.Person{{ID: 1, FirstName: "Ada"}}
	svc := NewPersonService(personRepoMock{
		listFn: func(context.Context) ([]identitydomain.Person, error) {
			return expected, nil
		},
	})

	persons, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if !reflect.DeepEqual(persons, expected) {
		t.Fatalf("unexpected persons: %#v", persons)
	}
}

func TestPersonServiceListWrapsError(t *testing.T) {
	repoErr := errors.New("query failed")
	svc := NewPersonService(personRepoMock{
		listFn: func(context.Context) ([]identitydomain.Person, error) {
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
	if !strings.Contains(err.Error(), "person service list") {
		t.Fatalf("expected contextual message, got: %v", err)
	}
}

func TestPersonServiceCreate(t *testing.T) {
	input := identitydomain.Person{FirstName: "Grace", LastName: "Hopper", BirthDate: time.Now().UTC()}
	svc := NewPersonService(personRepoMock{
		createFn: func(_ context.Context, got identitydomain.Person) (identitydomain.Person, error) {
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
		t.Fatalf("unexpected person: %#v", created)
	}
}

func TestPersonServiceCreateWrapsError(t *testing.T) {
	repoErr := identitydomain.ErrInvalidPersonInput
	svc := NewPersonService(personRepoMock{
		createFn: func(context.Context, identitydomain.Person) (identitydomain.Person, error) {
			return identitydomain.Person{}, repoErr
		},
	})

	_, err := svc.Create(context.Background(), identitydomain.Person{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, identitydomain.ErrInvalidPersonInput) {
		t.Fatalf("expected wrapped identitydomain.ErrInvalidPersonInput, got: %v", err)
	}
	if !strings.Contains(err.Error(), "person service create") {
		t.Fatalf("expected contextual message, got: %v", err)
	}
}

func TestPersonServiceFindByID(t *testing.T) {
	svc := NewPersonService(personRepoMock{
		findByIDFn: func(_ context.Context, id int64) (identitydomain.Person, error) {
			if id != 42 {
				t.Fatalf("unexpected id: %d", id)
			}
			return identitydomain.Person{ID: 42, FirstName: "Linus"}, nil
		},
	})

	person, err := svc.FindByID(context.Background(), 42)
	if err != nil {
		t.Fatalf("FindByID returned error: %v", err)
	}
	if person.ID != 42 || person.FirstName != "Linus" {
		t.Fatalf("unexpected person: %#v", person)
	}
}

func TestPersonServiceFindByIDWrapsError(t *testing.T) {
	repoErr := errors.New("not found")
	svc := NewPersonService(personRepoMock{
		findByIDFn: func(context.Context, int64) (identitydomain.Person, error) {
			return identitydomain.Person{}, repoErr
		},
	})

	_, err := svc.FindByID(context.Background(), 10)
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected wrapped repo error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "person service find by id") {
		t.Fatalf("expected contextual message, got: %v", err)
	}
}

func TestPersonServiceUpdate(t *testing.T) {
	input := identitydomain.Person{ID: 7, FirstName: "Grace", LastName: "Hopper", BirthDate: time.Now().UTC()}
	svc := NewPersonService(personRepoMock{
		updateFn: func(_ context.Context, got identitydomain.Person) (identitydomain.Person, error) {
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
		t.Fatalf("unexpected updated person: %#v", updated)
	}
}

func TestPersonServiceUpdateWrapsError(t *testing.T) {
	repoErr := errors.New("update failed")
	svc := NewPersonService(personRepoMock{
		updateFn: func(context.Context, identitydomain.Person) (identitydomain.Person, error) {
			return identitydomain.Person{}, repoErr
		},
	})

	_, err := svc.Update(context.Background(), identitydomain.Person{ID: 1})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected wrapped repo error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "person service update") {
		t.Fatalf("expected contextual message, got: %v", err)
	}
}

func TestPersonServiceDelete(t *testing.T) {
	var gotID int64
	svc := NewPersonService(personRepoMock{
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

func TestPersonServiceDeleteWrapsError(t *testing.T) {
	repoErr := errors.New("delete failed")
	svc := NewPersonService(personRepoMock{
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
	if !strings.Contains(err.Error(), "person service delete") {
		t.Fatalf("expected contextual message, got: %v", err)
	}
}
