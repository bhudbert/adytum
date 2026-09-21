package tui_test

import (
	"context"
	"testing"
	"time"

	contactsapp "adytum/internal/shared/contacts/application"
	"adytum/internal/shared/contacts/domain"
	contactstui "adytum/internal/shared/contacts/adapters/in/tui"

	tea "github.com/charmbracelet/bubbletea"
)

type mockPersonRepo struct {
	persons []domain.Person
}

func (m *mockPersonRepo) List(ctx context.Context) ([]domain.Person, error) {
	return m.persons, nil
}
func (m *mockPersonRepo) ListByOrganization(ctx context.Context, id string) ([]domain.Person, error) {
	return nil, nil
}
func (m *mockPersonRepo) Create(ctx context.Context, p domain.Person) (domain.Person, error) {
	p.ID = int64(len(m.persons) + 1)
	m.persons = append(m.persons, p)
	return p, nil
}
func (m *mockPersonRepo) FindByID(ctx context.Context, id int64) (domain.Person, error) {
	return domain.Person{}, nil
}
func (m *mockPersonRepo) Update(ctx context.Context, p domain.Person) (domain.Person, error) {
	return p, nil
}
func (m *mockPersonRepo) Delete(ctx context.Context, id int64) error {
	return nil
}
func (m *mockPersonRepo) GetAffiliationsByPerson(ctx context.Context, personID int64) ([]domain.PersonAffiliation, error) {
	return nil, nil
}
func (m *mockPersonRepo) GetMembersByOrganization(ctx context.Context, orgID string, currentOnly bool) ([]domain.OrganizationMember, error) {
	return nil, nil
}
func (m *mockPersonRepo) AddAffiliation(ctx context.Context, aff domain.PersonAffiliation) error {
	return nil
}
func (m *mockPersonRepo) EndCurrentAffiliation(ctx context.Context, personID int64, endDate time.Time) error {
	return nil
}

type mockOrgRepo struct {
	orgs []domain.Organization
}

func (m *mockOrgRepo) List(ctx context.Context) ([]domain.Organization, error) {
	return m.orgs, nil
}
func (m *mockOrgRepo) Create(ctx context.Context, o domain.Organization) (domain.Organization, error) {
	o.ID = int64(len(m.orgs) + 1)
	m.orgs = append(m.orgs, o)
	return o, nil
}
func (m *mockOrgRepo) FindByID(ctx context.Context, id int64) (domain.Organization, error) {
	return domain.Organization{}, nil
}
func (m *mockOrgRepo) Update(ctx context.Context, o domain.Organization) (domain.Organization, error) {
	return o, nil
}
func (m *mockOrgRepo) Delete(ctx context.Context, id int64) error {
	return nil
}

func TestTUIModel(t *testing.T) {
	personRepo := &mockPersonRepo{
		persons: []domain.Person{
			{
				ID:        1,
				FirstName: "Albert",
				LastName:  "Einstein",
				BirthDate: time.Now(),
			},
		},
	}
	orgRepo := &mockOrgRepo{
		orgs: []domain.Organization{
			{
				ID:   1,
				Name: "Princeton",
				Kind: domain.OrganizationKindCompany,
			},
		},
	}

	pSvc := contactsapp.NewPersonService(personRepo)
	oSvc := contactsapp.NewOrganizationService(orgRepo)

	m := contactstui.NewModel(pSvc, oSvc)
	m.SetSize(100, 40)

	if m.IsTyping() {
		t.Fatal("expected IsTyping to be false initially")
	}

	view := m.View()
	if view == "" {
		t.Fatal("expected non-empty view")
	}

	// Switch to organizations tab
	res, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m2 := res.(*contactstui.Model)
	view2 := m2.View()
	if view2 == "" {
		t.Fatal("expected non-empty view for tab 2")
	}

	shortcuts := m2.Shortcuts()
	if len(shortcuts) == 0 {
		t.Fatal("expected non-empty shortcuts")
	}

	// Switch back to persons tab and test person creation
	res, _ = m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	m = res.(*contactstui.Model)
	// Press 'n' to create
	res, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	m = res.(*contactstui.Model)
	if !m.IsTyping() {
		t.Fatal("expected IsTyping to be true when creating")
	}
	// Enter without names should show status error
	res, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = res.(*contactstui.Model)
	if m.StatusMsg() != "Le prénom et le nom sont obligatoires" {
		t.Fatalf("unexpected status msg: %q", m.StatusMsg())
	}
}
