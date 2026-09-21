package domain_test

import (
	"testing"

	"adytum/internal/shared/identity/domain"
)

func TestOrganizationValidate(t *testing.T) {
	parentID := "org-parent-1"
	sameID := "org-123"

	tests := []struct {
		name    string
		org     domain.Organization
		wantErr error
		check   func(t *testing.T, o domain.Organization)
	}{
		{
			name: "valid root organization with default type",
			org: domain.Organization{
				Name: "Acme Corporation",
			},
			wantErr: nil,
			check: func(t *testing.T, o domain.Organization) {
				if o.Type != domain.OrgTypeCompany {
					t.Errorf("expected type COMPANY, got %s", o.Type)
				}
				if o.ParentID != nil {
					t.Errorf("expected nil parent, got %v", *o.ParentID)
				}
			},
		},
		{
			name: "valid child organization",
			org: domain.Organization{
				ID:       "org-child-1",
				Name:     "DevSecOps Team",
				Type:     domain.OrgTypeTeam,
				ParentID: &parentID,
			},
			wantErr: nil,
			check: func(t *testing.T, o domain.Organization) {
				if o.Type != domain.OrgTypeTeam {
					t.Errorf("expected type TEAM, got %s", o.Type)
				}
				if o.ParentID == nil || *o.ParentID != parentID {
					t.Errorf("expected parent %s, got %v", parentID, o.ParentID)
				}
				if o.DisplayType() != "Équipe" {
					t.Errorf("expected label Équipe, got %s", o.DisplayType())
				}
			},
		},
		{
			name: "empty name fails",
			org: domain.Organization{
				Name: "   ",
			},
			wantErr: domain.ErrInvalidOrganizationInput,
		},
		{
			name: "cannot be its own parent",
			org: domain.Organization{
				ID:       sameID,
				Name:     "Self Parent Inc",
				ParentID: &sameID,
			},
			wantErr: domain.ErrCannotBeOwnParent,
		},
		{
			name: "empty parent string normalized to nil",
			org: func() domain.Organization {
				emptyParent := "   "
				return domain.Organization{
					Name:     "Root With Empty String",
					ParentID: &emptyParent,
				}
			}(),
			wantErr: nil,
			check: func(t *testing.T, o domain.Organization) {
				if o.ParentID != nil {
					t.Errorf("expected normalized nil parent, got %v", *o.ParentID)
				}
			},
		},
		{
			name: "unknown type fallback to OTHER",
			org: domain.Organization{
				Name: "Mystery Org",
				Type: domain.OrganizationType("ALIEN_CORP"),
			},
			wantErr: nil,
			check: func(t *testing.T, o domain.Organization) {
				if o.Type != domain.OrgTypeOther {
					t.Errorf("expected type OTHER, got %s", o.Type)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.org.Validate()
			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.check != nil {
				tt.check(t, tt.org)
			}
		})
	}
}

func TestOrganizationTypeLabelsAndBadges(t *testing.T) {
	types := []domain.OrganizationType{
		domain.OrgTypeAdministration,
		domain.OrgTypeCompany,
		domain.OrgTypePole,
		domain.OrgTypeService,
		domain.OrgTypeTeam,
		domain.OrgTypeSubsidiary,
		domain.OrgTypeDepartment,
		domain.OrgTypeOther,
	}

	for _, oType := range types {
		if !oType.IsValid() {
			t.Errorf("type %s should be valid", oType)
		}
		if oType.DisplayLabel() == "" {
			t.Errorf("type %s should have display label", oType)
		}
		if oType.BadgeClass() == "" {
			t.Errorf("type %s should have badge class", oType)
		}
	}
}

func TestOrganizationHierarchy(t *testing.T) {
	hierarchical := domain.HierarchicalTypes()
	expected := []domain.OrganizationType{
		domain.OrgTypeAdministration,
		domain.OrgTypeCompany,
		domain.OrgTypePole,
		domain.OrgTypeService,
		domain.OrgTypeTeam,
	}
	if len(hierarchical) != len(expected) {
		t.Fatalf("expected %d hierarchical types, got %d", len(expected), len(hierarchical))
	}
	for i, exp := range expected {
		if hierarchical[i] != exp {
			t.Errorf("expected type at index %d to be %s, got %s", i, exp, hierarchical[i])
		}
	}

	// Niveaux hiérarchiques : Administration et Entreprise au même niveau 1
	if domain.OrgTypeAdministration.HierarchyLevel() != 1 {
		t.Errorf("expected Administration level 1, got %d", domain.OrgTypeAdministration.HierarchyLevel())
	}
	if domain.OrgTypeCompany.HierarchyLevel() != 1 {
		t.Errorf("expected Company level 1, got %d", domain.OrgTypeCompany.HierarchyLevel())
	}
	if domain.OrgTypePole.HierarchyLevel() != 2 {
		t.Errorf("expected Pole level 2, got %d", domain.OrgTypePole.HierarchyLevel())
	}
	if domain.OrgTypeService.HierarchyLevel() != 3 {
		t.Errorf("expected Service level 3, got %d", domain.OrgTypeService.HierarchyLevel())
	}
	if domain.OrgTypeTeam.HierarchyLevel() != 4 {
		t.Errorf("expected Team level 4, got %d", domain.OrgTypeTeam.HierarchyLevel())
	}

	// Libellés attendus
	if domain.OrgTypeAdministration.DisplayLabel() != "Administration" {
		t.Errorf("expected 'Administration', got %s", domain.OrgTypeAdministration.DisplayLabel())
	}
	if domain.OrgTypeCompany.DisplayLabel() != "Entreprise" {
		t.Errorf("expected 'Entreprise', got %s", domain.OrgTypeCompany.DisplayLabel())
	}
	if domain.OrgTypePole.DisplayLabel() != "Pôle" {
		t.Errorf("expected 'Pôle', got %s", domain.OrgTypePole.DisplayLabel())
	}
	if domain.OrgTypeService.DisplayLabel() != "Service" {
		t.Errorf("expected 'Service', got %s", domain.OrgTypeService.DisplayLabel())
	}
	if domain.OrgTypeTeam.DisplayLabel() != "Équipe" {
		t.Errorf("expected 'Équipe', got %s", domain.OrgTypeTeam.DisplayLabel())
	}

	// Validation et normalisation
	org := domain.Organization{
		Name: "Test Canonical",
		Type: domain.OrganizationType("ENTREPRISE"),
	}
	if err := org.Validate(); err != nil {
		t.Fatalf("validate error: %v", err)
	}
	if org.Type != domain.OrgTypeCompany {
		t.Errorf("expected ENTREPRISE to normalize to COMPANY, got %s", org.Type)
	}
	if org.HierarchyLevel() != 1 {
		t.Errorf("expected hierarchy level 1, got %d", org.HierarchyLevel())
	}
}

func TestOrgBreadcrumb(t *testing.T) {
	t.Run("empty breadcrumb string", func(t *testing.T) {
		var b domain.OrgBreadcrumb
		if got := b.String(); got != "" {
			t.Errorf("expected empty string, got %q", got)
		}
	})

	t.Run("single item breadcrumb", func(t *testing.T) {
		b := domain.OrgBreadcrumb{
			{ID: "1", Name: "Acme Corp", Type: domain.OrgTypeCompany},
		}
		if got := b.String(); got != "Acme Corp" {
			t.Errorf("expected 'Acme Corp', got %q", got)
		}
		if b[0].DisplayType() != "Entreprise" {
			t.Errorf("expected 'Entreprise', got %q", b[0].DisplayType())
		}
		if b[0].BadgeClass() == "" {
			t.Error("expected non-empty badge class")
		}
	})

	t.Run("multi item breadcrumb hierarchical string", func(t *testing.T) {
		b := domain.OrgBreadcrumb{
			{ID: "1", Name: "Global Corp", Type: domain.OrgTypeCompany},
			{ID: "2", Name: "France Sub", Type: domain.OrgTypeSubsidiary},
			{ID: "3", Name: "DevSecOps", Type: domain.OrgTypeTeam},
		}
		expected := "Global Corp > France Sub > DevSecOps"
		if got := b.String(); got != expected {
			t.Errorf("expected %q, got %q", expected, got)
		}
	})

	t.Run("organization BreadcrumbString helper", func(t *testing.T) {
		o1 := domain.Organization{
			Name: "Acme",
			Breadcrumb: domain.OrgBreadcrumb{
				{ID: "1", Name: "Parent", Type: domain.OrgTypeCompany},
				{ID: "2", Name: "Acme", Type: domain.OrgTypeTeam},
			},
		}
		if got := o1.BreadcrumbString(); got != "Parent > Acme" {
			t.Errorf("expected 'Parent > Acme', got %q", got)
		}

		o2 := domain.Organization{
			Name:       "Child",
			ParentName: "ParentCorp",
		}
		if got := o2.BreadcrumbString(); got != "ParentCorp > Child" {
			t.Errorf("expected 'ParentCorp > Child', got %q", got)
		}

		o3 := domain.Organization{
			Name: "Solo",
		}
		if got := o3.BreadcrumbString(); got != "Solo" {
			t.Errorf("expected 'Solo', got %q", got)
		}
	})
}
