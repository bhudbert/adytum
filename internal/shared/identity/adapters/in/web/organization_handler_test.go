package web_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	contactsdomain "adytum/internal/shared/contacts/domain"
	identityweb "adytum/internal/shared/identity/adapters/in/web"
	"adytum/internal/shared/identity/application"
	"adytum/internal/shared/identity/domain"
	"adytum/internal/view"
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

	var chain domain.OrgBreadcrumb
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

func setupTestHandler(t *testing.T) (*identityweb.OrganizationHandler, *memOrgRepo) {
	t.Helper()
	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	repo := newMemOrgRepo()
	service := application.NewOrganizationService(repo)
	handler := identityweb.NewOrganizationHandler(service, renderer, nil)

	return handler, repo
}

func TestOrganizationHandler_Pages(t *testing.T) {
	handler, repo := setupTestHandler(t)
	ctx := context.Background()

	parent, _ := repo.Create(ctx, domain.Organization{
		ID:   "org-1",
		Name: "Parent Enterprise",
		Type: domain.OrgTypeCompany,
	})

	t.Run("OrganizationsPage_HTML", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/identity/organizations", nil)
		rec := httptest.NewRecorder()

		handler.OrganizationsPage(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "Parent Enterprise") {
			t.Errorf("expected response to contain 'Parent Enterprise'")
		}
	})

	t.Run("OrganizationsPage_JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/identity/organizations", nil)
		req.Header.Set("Accept", "application/json")
		rec := httptest.NewRecorder()

		handler.OrganizationsPage(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `"name":"Parent Enterprise"`) {
			t.Errorf("expected JSON to contain organization name")
		}
	})

	t.Run("OrganizationNewPage", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/identity/organizations/new", nil)
		rec := httptest.NewRecorder()

		handler.OrganizationNewPage(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("OrganizationEditPage", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/identity/organizations/"+parent.ID+"/edit", nil)
		req.SetPathValue("id", parent.ID)
		rec := httptest.NewRecorder()

		handler.OrganizationEditPage(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("OrganizationEditPage_NotFound", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/identity/organizations/unknown/edit", nil)
		req.SetPathValue("id", "unknown")
		rec := httptest.NewRecorder()

		handler.OrganizationEditPage(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected 404, got %d", rec.Code)
		}
	})
}

func TestOrganizationHandler_Mutations(t *testing.T) {
	handler, repo := setupTestHandler(t)
	ctx := context.Background()

	parent, _ := repo.Create(ctx, domain.Organization{
		ID:   "org-parent",
		Name: "Root Enterprise",
		Type: domain.OrgTypeCompany,
	})

	t.Run("CreateOrganization_Success", func(t *testing.T) {
		form := url.Values{
			"name":        {"Cyber Security Squad"},
			"type":        {"TEAM"},
			"parent_id":   {parent.ID},
			"description": {"Security Operations Center"},
		}
		req := httptest.NewRequest(http.MethodPost, "/identity/organizations", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		handler.CreateOrganization(rec, req)

		if rec.Code != http.StatusSeeOther {
			t.Fatalf("expected redirect 303, got %d", rec.Code)
		}
		if loc := rec.Header().Get("Location"); loc != "/identity/organizations" {
			t.Errorf("expected location /identity/organizations, got %s", loc)
		}

		all, _ := repo.List(ctx)
		if len(all) != 2 {
			t.Fatalf("expected 2 orgs in repo, got %d", len(all))
		}
	})

	t.Run("CreateOrganization_ValidationFailure", func(t *testing.T) {
		form := url.Values{
			"name": {"   "},
		}
		req := httptest.NewRequest(http.MethodPost, "/identity/organizations", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()

		handler.CreateOrganization(rec, req)

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("expected 422 on empty name, got %d", rec.Code)
		}
	})

	t.Run("UpdateOrganization_Success", func(t *testing.T) {
		form := url.Values{
			"name":        {"Root Enterprise Global"},
			"type":        {"COMPANY"},
			"description": {"Updated description"},
		}
		req := httptest.NewRequest(http.MethodPost, "/identity/organizations/"+parent.ID+"/update", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.SetPathValue("id", parent.ID)
		rec := httptest.NewRecorder()

		handler.UpdateOrganization(rec, req)

		if rec.Code != http.StatusSeeOther {
			t.Fatalf("expected redirect 303, got %d", rec.Code)
		}

		updated, _ := repo.FindByID(ctx, parent.ID)
		if updated.Name != "Root Enterprise Global" {
			t.Errorf("expected updated name, got %s", updated.Name)
		}
	})

	t.Run("DeleteOrganization_HTMX", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/identity/organizations/"+parent.ID, nil)
		req.Header.Set("HX-Request", "true")
		req.SetPathValue("id", parent.ID)
		rec := httptest.NewRecorder()

		handler.DeleteOrganization(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for HTMX delete, got %d", rec.Code)
		}
	})
}

func TestOrganizationBreadcrumb(t *testing.T) {
	handler, repo := setupTestHandler(t)
	ctx := context.Background()

	root, _ := repo.Create(ctx, domain.Organization{
		ID:   "org-root-1",
		Name: "Root Enterprise",
		Type: domain.OrgTypeCompany,
	})
	child, _ := repo.Create(ctx, domain.Organization{
		ID:       "org-child-1",
		Name:     "Subsidiary EMEA",
		Type:     domain.OrgTypeSubsidiary,
		ParentID: &root.ID,
	})
	team, _ := repo.Create(ctx, domain.Organization{
		ID:       "org-team-1",
		Name:     "Cloud Team",
		Type:     domain.OrgTypeTeam,
		ParentID: &child.ID,
	})

	t.Run("Breadcrumb_HTML", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/identity/organizations/"+team.ID+"/breadcrumb", nil)
		req.SetPathValue("id", team.ID)
		rec := httptest.NewRecorder()

		handler.OrganizationBreadcrumb(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Root Enterprise") || !strings.Contains(body, "Subsidiary EMEA") || !strings.Contains(body, "Cloud Team") {
			t.Errorf("expected breadcrumb elements in html, got %s", body)
		}
	})

	t.Run("Breadcrumb_JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/identity/organizations/"+team.ID+"/breadcrumb", nil)
		req.Header.Set("Accept", "application/json")
		req.SetPathValue("id", team.ID)
		rec := httptest.NewRecorder()

		handler.OrganizationBreadcrumb(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `"name":"Root Enterprise"`) || !strings.Contains(body, `"name":"Cloud Team"`) {
			t.Errorf("expected json breadcrumb, got %s", body)
		}
	})

	t.Run("Breadcrumb_QueryParam", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/identity/organizations/breadcrumb?organization_id="+team.ID, nil)
		rec := httptest.NewRecorder()

		handler.OrganizationBreadcrumb(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Cloud Team") {
			t.Errorf("expected Cloud Team in breadcrumb html, got %s", body)
		}
	})

	t.Run("Breadcrumb_EmptyID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/identity/organizations/breadcrumb?organization_id=", nil)
		rec := httptest.NewRecorder()

		handler.OrganizationBreadcrumb(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		if rec.Body.String() != "" {
			t.Errorf("expected empty body for empty id, got %q", rec.Body.String())
		}
	})

	t.Run("Breadcrumb_NotFound_JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/identity/organizations/unknown/breadcrumb", nil)
		req.Header.Set("Accept", "application/json")
		req.SetPathValue("id", "unknown")
		rec := httptest.NewRecorder()

		handler.OrganizationBreadcrumb(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected 404 for json not found, got %d", rec.Code)
		}
	})
}

type mockPersonMemberService struct {
	members []contactsdomain.OrganizationMember
	persons []contactsdomain.Person
}

func (m *mockPersonMemberService) GetMembersByOrganization(ctx context.Context, orgID string, currentOnly bool) ([]contactsdomain.OrganizationMember, error) {
	var res []contactsdomain.OrganizationMember
	for _, mbr := range m.members {
		if currentOnly && !mbr.IsCurrent {
			continue
		}
		res = append(res, mbr)
	}
	return res, nil
}

func (m *mockPersonMemberService) AddAffiliation(ctx context.Context, aff contactsdomain.PersonAffiliation, endPrevious bool) error {
	m.members = append(m.members, contactsdomain.OrganizationMember{
		AffiliationID: aff.ID,
		PersonID:      aff.PersonID,
		FirstName:     "Bob",
		LastName:      "Dylan",
		RoleOrTitle:   aff.RoleOrTitle,
		IsCurrent:     aff.IsCurrent,
	})
	return nil
}

func (m *mockPersonMemberService) List(ctx context.Context) ([]contactsdomain.Person, error) {
	return m.persons, nil
}

func TestOrganizationHandler_DetailAndMembers(t *testing.T) {
	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	repo := newMemOrgRepo()
	service := application.NewOrganizationService(repo)
	pMemberSvc := &mockPersonMemberService{
		members: []contactsdomain.OrganizationMember{
			{
				AffiliationID: "aff-1",
				PersonID:      1,
				FirstName:     "Alice",
				LastName:      "Wonderland",
				RoleOrTitle:   "CTO",
				IsCurrent:     true,
			},
			{
				AffiliationID: "aff-2",
				PersonID:      2,
				FirstName:     "Charles",
				LastName:      "Darwin",
				RoleOrTitle:   "Biologist",
				IsCurrent:     false,
			},
		},
		persons: []contactsdomain.Person{
			{ID: 1, FirstName: "Alice", LastName: "Wonderland"},
			{ID: 2, FirstName: "Charles", LastName: "Darwin"},
		},
	}
	handler := identityweb.NewOrganizationHandler(service, renderer, pMemberSvc)
	ctx := context.Background()

	org, _ := repo.Create(ctx, domain.Organization{
		ID:   "org-1",
		Name: "Global Tech Inc",
		Type: domain.OrgTypeCompany,
	})

	t.Run("OrganizationDetailPage_HTML", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/organizations/org-1", nil)
		req.SetPathValue("id", org.ID)
		rec := httptest.NewRecorder()

		handler.OrganizationDetailPage(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Global Tech Inc") {
			t.Errorf("expected org name in body, got: %s", body)
		}
	})

	t.Run("OrganizationMembersFragment_CurrentOnly", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/organizations/org-1/members?history=false", nil)
		req.Header.Set("HX-Request", "true")
		req.SetPathValue("id", org.ID)
		rec := httptest.NewRecorder()

		handler.OrganizationMembersFragment(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Alice Wonderland") {
			t.Errorf("expected current member Alice Wonderland in body, got: %s", body)
		}
		if strings.Contains(body, "Charles Darwin") {
			t.Errorf("expected past member Charles Darwin to NOT be in current-only body, got: %s", body)
		}
	})

	t.Run("OrganizationMembersFragment_AllHistory", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/organizations/org-1/members?history=true", nil)
		req.Header.Set("HX-Request", "true")
		req.SetPathValue("id", org.ID)
		rec := httptest.NewRecorder()

		handler.OrganizationMembersFragment(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Alice Wonderland") || !strings.Contains(body, "Charles Darwin") {
			t.Errorf("expected both Alice and Charles in history body, got: %s", body)
		}
	})

	t.Run("AddOrganizationMember_HTMX", func(t *testing.T) {
		form := url.Values{}
		form.Set("person_id", "1")
		form.Set("role_or_title", "VP Engineering")
		form.Set("is_current", "true")
		form.Set("end_previous", "true")

		req := httptest.NewRequest(http.MethodPost, "/organizations/org-1/members", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("HX-Request", "true")
		req.SetPathValue("id", org.ID)
		rec := httptest.NewRecorder()

		handler.AddOrganizationMember(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for HTMX member add, got %d: %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Bob Dylan") {
			t.Errorf("expected new member Bob Dylan in body, got: %s", body)
		}
	})
}
