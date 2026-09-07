package application_test

import (
	"context"
	"errors"
	"testing"

	"adytum/internal/shared/contacts/application"
	"adytum/internal/shared/contacts/domain"
)

type mockOrgRepo struct {
	orgs []domain.Organization
	err  error
}

func (m *mockOrgRepo) List(ctx context.Context) ([]domain.Organization, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.orgs, nil
}

func (m *mockOrgRepo) Create(ctx context.Context, o domain.Organization) (domain.Organization, error) {
	if m.err != nil {
		return domain.Organization{}, m.err
	}
	o.ID = int64(len(m.orgs) + 1)
	m.orgs = append(m.orgs, o)
	return o, nil
}

func (m *mockOrgRepo) FindByID(ctx context.Context, id int64) (domain.Organization, error) {
	if m.err != nil {
		return domain.Organization{}, m.err
	}
	for _, o := range m.orgs {
		if o.ID == id {
			return o, nil
		}
	}
	return domain.Organization{}, domain.ErrOrganizationNotFound
}

func (m *mockOrgRepo) Update(ctx context.Context, o domain.Organization) (domain.Organization, error) {
	if m.err != nil {
		return domain.Organization{}, m.err
	}
	for i, existing := range m.orgs {
		if existing.ID == o.ID {
			m.orgs[i] = o
			return o, nil
		}
	}
	return domain.Organization{}, domain.ErrOrganizationNotFound
}

func (m *mockOrgRepo) Delete(ctx context.Context, id int64) error {
	if m.err != nil {
		return m.err
	}
	for i, o := range m.orgs {
		if o.ID == id {
			m.orgs = append(m.orgs[:i], m.orgs[i+1:]...)
			return nil
		}
	}
	return domain.ErrOrganizationNotFound
}

func TestOrganizationService(t *testing.T) {
	ctx := context.Background()
	repo := &mockOrgRepo{}
	svc := application.NewOrganizationService(repo)

	t.Run("Create and List", func(t *testing.T) {
		created, err := svc.Create(ctx, domain.Organization{
			Name: "Initech",
			Kind: domain.OrganizationKindCompany,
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
			t.Fatalf("expected 1 org, got %d", len(list))
		}
	})

	t.Run("Validation failure", func(t *testing.T) {
		_, err := svc.Create(ctx, domain.Organization{
			Name: "  ",
		})
		if err == nil {
			t.Fatal("expected error on empty name")
		}
	})

	t.Run("Find and Update", func(t *testing.T) {
		found, err := svc.FindByID(ctx, 1)
		if err != nil {
			t.Fatalf("find failed: %v", err)
		}
		found.City = "Austin"
		updated, err := svc.Update(ctx, found)
		if err != nil {
			t.Fatalf("update failed: %v", err)
		}
		if updated.City != "Austin" {
			t.Fatalf("expected Austin, got %s", updated.City)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		if err := svc.Delete(ctx, 1); err != nil {
			t.Fatalf("delete failed: %v", err)
		}
		_, err := svc.FindByID(ctx, 1)
		if !errors.Is(err, domain.ErrOrganizationNotFound) {
			t.Fatalf("expected not found, got %v", err)
		}
	})
}
