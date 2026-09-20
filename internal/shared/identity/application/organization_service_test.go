package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"adytum/internal/shared/identity/application"
	"adytum/internal/shared/identity/domain"
)

type memOrgRepo struct {
	orgs map[string]domain.Organization
}

func newMemOrgRepo() *memOrgRepo {
	return &memOrgRepo{orgs: make(map[string]domain.Organization)}
}

func (r *memOrgRepo) List(ctx context.Context) ([]domain.Organization, error) {
	var result []domain.Organization
	for _, o := range r.orgs {
		if o.DeletedAt == nil {
			result = append(result, o)
		}
	}
	return result, nil
}

func (r *memOrgRepo) ListParentsEligible(ctx context.Context, currentOrgID string) ([]domain.Organization, error) {
	var result []domain.Organization
	for _, o := range r.orgs {
		if o.DeletedAt == nil && o.ID != currentOrgID {
			result = append(result, o)
		}
	}
	return result, nil
}

func (r *memOrgRepo) Create(ctx context.Context, org domain.Organization) (domain.Organization, error) {
	org.CreatedAt = time.Now()
	org.UpdatedAt = time.Now()
	r.orgs[org.ID] = org
	return org, nil
}

func (r *memOrgRepo) FindByID(ctx context.Context, id string) (domain.Organization, error) {
	o, ok := r.orgs[id]
	if !ok || o.DeletedAt != nil {
		return domain.Organization{}, domain.ErrOrganizationNotFound
	}
	return o, nil
}

func (r *memOrgRepo) Update(ctx context.Context, org domain.Organization) (domain.Organization, error) {
	existing, ok := r.orgs[org.ID]
	if !ok || existing.DeletedAt != nil {
		return domain.Organization{}, domain.ErrOrganizationNotFound
	}
	org.CreatedAt = existing.CreatedAt
	org.UpdatedAt = time.Now()
	r.orgs[org.ID] = org
	return org, nil
}

func (r *memOrgRepo) Delete(ctx context.Context, id string) error {
	o, ok := r.orgs[id]
	if !ok || o.DeletedAt != nil {
		return domain.ErrOrganizationNotFound
	}
	now := time.Now()
	o.DeletedAt = &now
	r.orgs[id] = o
	return nil
}

func (r *memOrgRepo) GetBreadcrumb(ctx context.Context, orgID string) (domain.OrgBreadcrumb, error) {
	org, ok := r.orgs[orgID]
	if !ok || org.DeletedAt != nil {
		return nil, domain.ErrOrganizationNotFound
	}

	var chain []domain.OrgBreadcrumbItem
	curr := &org
	visited := make(map[string]bool)
	for curr != nil && !visited[curr.ID] {
		visited[curr.ID] = true
		chain = append([]domain.OrgBreadcrumbItem{{
			ID:   curr.ID,
			Name: curr.Name,
			Type: curr.Type,
		}}, chain...)

		if curr.ParentID == nil || *curr.ParentID == "" {
			break
		}
		parent, exists := r.orgs[*curr.ParentID]
		if !exists || parent.DeletedAt != nil {
			break
		}
		curr = &parent
	}

	return chain, nil
}

func TestOrganizationService_CRUD(t *testing.T) {
	repo := newMemOrgRepo()
	svc := application.NewOrganizationService(repo)
	ctx := context.Background()

	// 1. Create root organization
	root, err := svc.Create(ctx, domain.Organization{
		Name: "Acme Corp",
		Type: domain.OrgTypeCompany,
	})
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}
	if root.ID == "" {
		t.Fatal("expected generated UUID, got empty")
	}

	// 2. Create child organization
	child, err := svc.Create(ctx, domain.Organization{
		Name:     "Engineering Dept",
		Type:     domain.OrgTypeDepartment,
		ParentID: &root.ID,
	})
	if err != nil {
		t.Fatalf("unexpected child create error: %v", err)
	}
	if child.ParentID == nil || *child.ParentID != root.ID {
		t.Fatalf("expected child parent to be %s, got %v", root.ID, child.ParentID)
	}

	// 3. Validation failure on create
	_, err = svc.Create(ctx, domain.Organization{Name: "   "})
	if err == nil {
		t.Fatal("expected error on empty name")
	}

	// 4. GetByID
	fetched, err := svc.GetByID(ctx, root.ID)
	if err != nil {
		t.Fatalf("unexpected get error: %v", err)
	}
	if fetched.Name != "Acme Corp" {
		t.Errorf("expected Acme Corp, got %s", fetched.Name)
	}

	// 5. List
	all, err := svc.List(ctx)
	if err != nil {
		t.Fatalf("unexpected list error: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("expected 2 organizations, got %d", len(all))
	}

	// 6. ListParentsEligible
	eligibleForChild, err := svc.ListParentsEligible(ctx, child.ID)
	if err != nil {
		t.Fatalf("unexpected list parents eligible error: %v", err)
	}
	if len(eligibleForChild) != 1 || eligibleForChild[0].ID != root.ID {
		t.Errorf("expected only root org eligible for child, got %v", eligibleForChild)
	}

	// 7. Update
	child.Name = "Engineering & Security"
	updated, err := svc.Update(ctx, child)
	if err != nil {
		t.Fatalf("unexpected update error: %v", err)
	}
	if updated.Name != "Engineering & Security" {
		t.Errorf("expected updated name, got %s", updated.Name)
	}

	// 8. Delete (soft-delete)
	if err := svc.Delete(ctx, child.ID); err != nil {
		t.Fatalf("unexpected delete error: %v", err)
	}

	// Verify not found after delete
	_, err = svc.GetByID(ctx, child.ID)
	if !errors.Is(err, domain.ErrOrganizationNotFound) {
		t.Fatalf("expected ErrOrganizationNotFound, got %v", err)
	}

	// Verify remaining in list
	remaining, err := svc.List(ctx)
	if err != nil {
		t.Fatalf("unexpected list error: %v", err)
	}
	if len(remaining) != 1 || remaining[0].ID != root.ID {
		t.Errorf("expected only root org remaining, got %v", remaining)
	}

	// 9. Recreate child and add sub-child to test breadcrumb
	child2, err := svc.Create(ctx, domain.Organization{
		ID:       "org-child-2",
		Name:     "Operations",
		Type:     domain.OrgTypeDepartment,
		ParentID: &root.ID,
	})
	if err != nil {
		t.Fatalf("failed to create child 2: %v", err)
	}

	subChild, err := svc.Create(ctx, domain.Organization{
		ID:       "org-sub-child",
		Name:     "SecOps",
		Type:     domain.OrgTypeTeam,
		ParentID: &child2.ID,
	})
	if err != nil {
		t.Fatalf("failed to create sub child: %v", err)
	}

	bc, err := svc.GetBreadcrumb(ctx, subChild.ID)
	if err != nil {
		t.Fatalf("unexpected error getting breadcrumb: %v", err)
	}
	if len(bc) != 3 {
		t.Fatalf("expected 3 breadcrumb items, got %d", len(bc))
	}
	if bc.String() != "Acme Corp > Operations > SecOps" {
		t.Errorf("expected 'Acme Corp > Operations > SecOps', got %q", bc.String())
	}

	// Unknown org returns ErrOrganizationNotFound
	_, err = svc.GetBreadcrumb(ctx, "unknown-id")
	if !errors.Is(err, domain.ErrOrganizationNotFound) {
		t.Fatalf("expected ErrOrganizationNotFound, got %v", err)
	}

	// Empty ID returns ErrOrganizationNotFound
	_, err = svc.GetBreadcrumb(ctx, "")
	if !errors.Is(err, domain.ErrOrganizationNotFound) {
		t.Fatalf("expected ErrOrganizationNotFound for empty id, got %v", err)
	}

	// 10. ListOrganizationsForSelect returns all orgs with breadcrumb path in Name and Breadcrumb
	selectList, err := svc.ListOrganizationsForSelect(ctx)
	if err != nil {
		t.Fatalf("unexpected error for select list: %v", err)
	}
	if len(selectList) != 3 {
		t.Fatalf("expected 3 items in select list, got %d", len(selectList))
	}
	var foundSecOps *domain.Organization
	for _, o := range selectList {
		if o.ID == subChild.ID {
			foundSecOps = &o
			break
		}
	}
	if foundSecOps == nil {
		t.Fatal("SecOps not found in select list")
	}
	if foundSecOps.Name != "Acme Corp > Operations > SecOps" {
		t.Errorf("expected select label 'Acme Corp > Operations > SecOps', got %q", foundSecOps.Name)
	}
}
