package web_test

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	contactsweb "adytum/internal/shared/contacts/adapters/in/web"
	contactsapp "adytum/internal/shared/contacts/application"
	contactsdomain "adytum/internal/shared/contacts/domain"
	identitydomain "adytum/internal/shared/identity/domain"
	"adytum/internal/view"
)

type memPersonRepo struct {
	persons      map[int64]contactsdomain.Person
	affiliations []contactsdomain.PersonAffiliation
	nextID       int64
}

func newMemPersonRepo() *memPersonRepo {
	return &memPersonRepo{
		persons: make(map[int64]contactsdomain.Person),
		nextID:  1,
	}
}

func (r *memPersonRepo) List(ctx context.Context) ([]contactsdomain.Person, error) {
	var res []contactsdomain.Person
	for _, p := range r.persons {
		res = append(res, p)
	}
	return res, nil
}

func (r *memPersonRepo) ListByOrganization(ctx context.Context, orgID string) ([]contactsdomain.Person, error) {
	var res []contactsdomain.Person
	for _, p := range r.persons {
		if p.OrganizationID == orgID {
			res = append(res, p)
		}
	}
	return res, nil
}

func (r *memPersonRepo) Create(ctx context.Context, p contactsdomain.Person) (contactsdomain.Person, error) {
	p.ID = r.nextID
	r.nextID++
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	r.persons[p.ID] = p
	return p, nil
}

func (r *memPersonRepo) FindByID(ctx context.Context, id int64) (contactsdomain.Person, error) {
	p, ok := r.persons[id]
	if !ok {
		return contactsdomain.Person{}, contactsdomain.ErrInvalidPersonInput
	}
	return p, nil
}

func (r *memPersonRepo) Update(ctx context.Context, p contactsdomain.Person) (contactsdomain.Person, error) {
	p.UpdatedAt = time.Now()
	r.persons[p.ID] = p
	return p, nil
}

func (r *memPersonRepo) Delete(ctx context.Context, id int64) error {
	delete(r.persons, id)
	return nil
}

func (r *memPersonRepo) GetAffiliationsByPerson(ctx context.Context, personID int64) ([]contactsdomain.PersonAffiliation, error) {
	var res []contactsdomain.PersonAffiliation
	for _, a := range r.affiliations {
		if a.PersonID == personID {
			res = append(res, a)
		}
	}
	return res, nil
}

func (r *memPersonRepo) GetMembersByOrganization(ctx context.Context, orgID string, currentOnly bool) ([]contactsdomain.OrganizationMember, error) {
	var res []contactsdomain.OrganizationMember
	for _, a := range r.affiliations {
		if a.OrganizationID == orgID {
			if currentOnly && !a.IsCurrent {
				continue
			}
			p := r.persons[a.PersonID]
			res = append(res, contactsdomain.OrganizationMember{
				AffiliationID: a.ID,
				PersonID:      a.PersonID,
				FirstName:     p.FirstName,
				LastName:      p.LastName,
				RoleOrTitle:   a.RoleOrTitle,
				IsCurrent:     a.IsCurrent,
				StartDate:     a.StartDate,
				EndDate:       a.EndDate,
			})
		}
	}
	return res, nil
}

func (r *memPersonRepo) AddAffiliation(ctx context.Context, aff contactsdomain.PersonAffiliation) error {
	if aff.ID == "" {
		aff.ID = strconv.FormatInt(int64(len(r.affiliations)+1), 10)
	}
	r.affiliations = append(r.affiliations, aff)
	return nil
}

func (r *memPersonRepo) UpdateAffiliation(ctx context.Context, aff contactsdomain.PersonAffiliation) error {
	for i, a := range r.affiliations {
		if a.ID == aff.ID && a.PersonID == aff.PersonID {
			r.affiliations[i] = aff
			return nil
		}
	}
	return sql.ErrNoRows
}

func (r *memPersonRepo) DeleteAffiliation(ctx context.Context, personID int64, affID string) error {
	for i, a := range r.affiliations {
		if a.ID == affID && a.PersonID == personID {
			r.affiliations = append(r.affiliations[:i], r.affiliations[i+1:]...)
			return nil
		}
	}
	return sql.ErrNoRows
}

func (r *memPersonRepo) EndCurrentAffiliation(ctx context.Context, personID int64, endDate time.Time) error {
	for i, a := range r.affiliations {
		if a.PersonID == personID && a.IsCurrent {
			r.affiliations[i].IsCurrent = false
			r.affiliations[i].EndDate = &endDate
		}
	}
	return nil
}

type memOrgService struct {
	orgs []identitydomain.Organization
}

func (m *memOrgService) List(ctx context.Context) ([]identitydomain.Organization, error) {
	return m.orgs, nil
}

func (m *memOrgService) ListOrganizationsForSelect(ctx context.Context) ([]identitydomain.Organization, error) {
	return m.orgs, nil
}

func setupTestContactsHandler(t *testing.T) (*contactsweb.Handler, *memPersonRepo) {
	renderer, err := view.NewRenderer()
	if err != nil {
		t.Fatalf("failed to create renderer: %v", err)
	}

	repo := newMemPersonRepo()
	personSvc := contactsapp.NewPersonService(repo)
	orgSvc := &memOrgService{
		orgs: []identitydomain.Organization{
			{ID: "org-1", Name: "Acme Corp", Type: identitydomain.OrgTypeCompany},
		},
	}

	handler := contactsweb.NewHandler(personSvc, orgSvc, renderer)
	return handler, repo
}

func TestPersonHandler_DetailAndAffiliations(t *testing.T) {
	handler, repo := setupTestContactsHandler(t)
	ctx := context.Background()

	p, err := repo.Create(ctx, contactsdomain.Person{
		FirstName: "Ada",
		LastName:  "Lovelace",
		Email:     "ada@example.com",
	})
	if err != nil {
		t.Fatalf("failed to create person: %v", err)
	}

	pIDStr := strconv.FormatInt(p.ID, 10)

	t.Run("PersonDetailPage_HTML", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/persons/"+pIDStr, nil)
		req.SetPathValue("id", pIDStr)
		rec := httptest.NewRecorder()

		handler.PersonDetailPage(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Ada Lovelace") {
			t.Errorf("expected person name in body, got: %s", body)
		}
	})

	t.Run("AddPersonAffiliation_and_Fragment", func(t *testing.T) {
		form := url.Values{}
		form.Set("organization_id", "org-1")
		form.Set("role_or_title", "Lead Architect")
		form.Set("is_current", "true")
		form.Set("end_previous", "true")

		req := httptest.NewRequest(http.MethodPost, "/persons/"+pIDStr+"/affiliations", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("HX-Request", "true")
		req.SetPathValue("id", pIDStr)
		rec := httptest.NewRecorder()

		handler.AddPersonAffiliation(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for HTMX request, got %d: %s", rec.Code, rec.Body.String())
		}

		body := rec.Body.String()
		if !strings.Contains(body, "Lead Architect") {
			t.Errorf("expected 'Lead Architect' in affiliations fragment, got: %s", body)
		}

		affs, err := repo.GetAffiliationsByPerson(ctx, p.ID)
		if err != nil || len(affs) != 1 {
			t.Fatalf("expected 1 affiliation in repo, got %d (err: %v)", len(affs), err)
		}
		if !affs[0].IsCurrent {
			t.Errorf("expected affiliation to be current")
		}
	})

	t.Run("EndPersonAffiliation", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/persons/"+pIDStr+"/affiliations/1/end", nil)
		req.Header.Set("HX-Request", "true")
		req.SetPathValue("id", pIDStr)
		req.SetPathValue("aff_id", "1")
		rec := httptest.NewRecorder()

		handler.EndPersonAffiliation(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}

		affs, err := repo.GetAffiliationsByPerson(ctx, p.ID)
		if err != nil || len(affs) != 1 {
			t.Fatalf("expected 1 affiliation in repo, got %d (err: %v)", len(affs), err)
		}
		if affs[0].IsCurrent {
			t.Errorf("expected affiliation to be closed (not current)")
		}
	})
}
