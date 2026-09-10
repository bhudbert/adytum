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
				if o.DisplayType() != "Équipe / Pôle" {
					t.Errorf("expected label Équipe / Pôle, got %s", o.DisplayType())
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
		domain.OrgTypeCompany,
		domain.OrgTypeSubsidiary,
		domain.OrgTypeDepartment,
		domain.OrgTypeTeam,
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
