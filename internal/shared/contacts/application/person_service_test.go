package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"adytum/internal/shared/contacts/application"
	"adytum/internal/shared/contacts/domain"
)

type mockPersonRepo struct {
	persons []domain.Person
	err     error
}

func (m *mockPersonRepo) List(ctx context.Context) ([]domain.Person, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.persons, nil
}

func (m *mockPersonRepo) ListByOrganization(ctx context.Context, orgID string) ([]domain.Person, error) {
	if m.err != nil {
		return nil, m.err
	}
	var res []domain.Person
	for _, p := range m.persons {
		if p.OrganizationID == orgID {
			res = append(res, p)
		}
	}
	return res, nil
}

func (m *mockPersonRepo) Create(ctx context.Context, p domain.Person) (domain.Person, error) {
	if m.err != nil {
		return domain.Person{}, m.err
	}
	p.ID = int64(len(m.persons) + 1)
	m.persons = append(m.persons, p)
	return p, nil
}

func (m *mockPersonRepo) FindByID(ctx context.Context, id int64) (domain.Person, error) {
	if m.err != nil {
		return domain.Person{}, m.err
	}
	for _, p := range m.persons {
		if p.ID == id {
			return p, nil
		}
	}
	return domain.Person{}, errors.New("not found")
}

func (m *mockPersonRepo) Update(ctx context.Context, p domain.Person) (domain.Person, error) {
	if m.err != nil {
		return domain.Person{}, m.err
	}
	for i, existing := range m.persons {
		if existing.ID == p.ID {
			m.persons[i] = p
			return p, nil
		}
	}
	return domain.Person{}, errors.New("not found")
}

func (m *mockPersonRepo) Delete(ctx context.Context, id int64) error {
	if m.err != nil {
		return m.err
	}
	for i, p := range m.persons {
		if p.ID == id {
			m.persons = append(m.persons[:i], m.persons[i+1:]...)
			return nil
		}
	}
	return errors.New("not found")
}

func (m *mockPersonRepo) GetAffiliationsByPerson(ctx context.Context, personID int64) ([]domain.PersonAffiliation, error) {
	if m.err != nil {
		return nil, m.err
	}
	return nil, nil
}

func (m *mockPersonRepo) GetMembersByOrganization(ctx context.Context, orgID string, currentOnly bool) ([]domain.OrganizationMember, error) {
	if m.err != nil {
		return nil, m.err
	}
	return nil, nil
}

func (m *mockPersonRepo) AddAffiliation(ctx context.Context, aff domain.PersonAffiliation) error {
	if m.err != nil {
		return m.err
	}
	return nil
}

func (m *mockPersonRepo) UpdateAffiliation(ctx context.Context, aff domain.PersonAffiliation) error {
	if m.err != nil {
		return m.err
	}
	return nil
}

func (m *mockPersonRepo) DeleteAffiliation(ctx context.Context, personID int64, affID string) error {
	if m.err != nil {
		return m.err
	}
	return nil
}

func (m *mockPersonRepo) EndCurrentAffiliation(ctx context.Context, personID int64, endDate time.Time) error {
	if m.err != nil {
		return m.err
	}
	return nil
}

func TestPersonService(t *testing.T) {
	ctx := context.Background()
	repo := &mockPersonRepo{}
	svc := application.NewPersonService(repo)

	t.Run("Create and List", func(t *testing.T) {
		created, err := svc.Create(ctx, domain.Person{
			FirstName:      "Ada",
			LastName:       "Lovelace",
			Email:          "ada@example.com",
			BirthDate:      time.Now(),
			OrganizationID: "1",
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}
		if created.ID != 1 {
			t.Fatalf("expected ID 1, got %d", created.ID)
		}

		list, err := svc.List(ctx)
		if err != nil {
			t.Fatalf("list failed: %v", err)
		}
		if len(list) != 1 {
			t.Fatalf("expected 1 person, got %d", len(list))
		}

		byOrg, err := svc.ListByOrganization(ctx, "1")
		if err != nil {
			t.Fatalf("list by org failed: %v", err)
		}
		if len(byOrg) != 1 {
			t.Fatalf("expected 1 person in org 1, got %d", len(byOrg))
		}
	})

	t.Run("Find, Update, Delete", func(t *testing.T) {
		p, err := svc.FindByID(ctx, 1)
		if err != nil {
			t.Fatalf("find failed: %v", err)
		}
		p.City = "London"
		up, err := svc.Update(ctx, p)
		if err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if up.City != "London" {
			t.Fatalf("expected London, got %s", up.City)
		}

		if err := svc.Delete(ctx, 1); err != nil {
			t.Fatalf("delete failed: %v", err)
		}
		_, err = svc.FindByID(ctx, 1)
		if err == nil {
			t.Fatal("expected error after delete")
		}
	})
}
