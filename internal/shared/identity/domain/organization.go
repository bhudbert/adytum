package domain

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidOrganizationInput = errors.New("organization input is incomplete")
	ErrOrganizationNotFound     = errors.New("organization not found")
	ErrCannotBeOwnParent        = errors.New("organization cannot be its own parent")
)

type OrganizationType string

const (
	OrgTypeAdministration OrganizationType = "ADMINISTRATION"
	OrgTypeCompany        OrganizationType = "COMPANY"
	OrgTypeEntreprise     OrganizationType = "ENTREPRISE"
	OrgTypePole           OrganizationType = "POLE"
	OrgTypeSubsidiary     OrganizationType = "SUBSIDIARY"
	OrgTypeService        OrganizationType = "SERVICE"
	OrgTypeDepartment     OrganizationType = "DEPARTMENT"
	OrgTypeTeam           OrganizationType = "TEAM"
	OrgTypeEquipe         OrganizationType = "EQUIPE"
	OrgTypeOther          OrganizationType = "OTHER"
)

// HierarchicalTypes returns the active organization types in hierarchical order:
// Administration and Entreprise at the same top level, followed by Pôle, Service, and Équipe.
func HierarchicalTypes() []OrganizationType {
	return []OrganizationType{
		OrgTypeAdministration,
		OrgTypeCompany,
		OrgTypePole,
		OrgTypeService,
		OrgTypeTeam,
	}
}

// HierarchyLevel returns the numeric level in the organization hierarchy (1 = top level).
// Administration and Entreprise are on the same level (1).
func (t OrganizationType) HierarchyLevel() int {
	switch t {
	case OrgTypeAdministration, OrgTypeCompany, OrgTypeEntreprise:
		return 1
	case OrgTypePole, OrgTypeSubsidiary:
		return 2
	case OrgTypeService, OrgTypeDepartment:
		return 3
	case OrgTypeTeam, OrgTypeEquipe:
		return 4
	default:
		return 5
	}
}

// HierarchyLevelName returns a human-readable description of the hierarchical tier.
func (t OrganizationType) HierarchyLevelName() string {
	switch t.HierarchyLevel() {
	case 1:
		return "Niveau 1 (Administration / Entreprise)"
	case 2:
		return "Niveau 2 (Pôle)"
	case 3:
		return "Niveau 3 (Service)"
	case 4:
		return "Niveau 4 (Équipe)"
	default:
		return "Autre"
	}
}

func (t OrganizationType) IsValid() bool {
	switch t {
	case OrgTypeAdministration, OrgTypeCompany, OrgTypeEntreprise,
		OrgTypePole, OrgTypeSubsidiary,
		OrgTypeService, OrgTypeDepartment,
		OrgTypeTeam, OrgTypeEquipe,
		OrgTypeOther:
		return true
	default:
		return false
	}
}

func (t OrganizationType) DisplayLabel() string {
	switch t {
	case OrgTypeAdministration:
		return "Administration"
	case OrgTypeCompany, OrgTypeEntreprise:
		return "Entreprise"
	case OrgTypePole, OrgTypeSubsidiary:
		return "Pôle"
	case OrgTypeService, OrgTypeDepartment:
		return "Service"
	case OrgTypeTeam, OrgTypeEquipe:
		return "Équipe"
	default:
		return "Autre"
	}
}

func (t OrganizationType) BadgeClass() string {
	switch t {
	case OrgTypeAdministration:
		return "bg-slate-100 text-slate-800 border border-slate-300"
	case OrgTypeCompany, OrgTypeEntreprise:
		return "bg-blue-50 text-blue-700 border border-blue-200/60"
	case OrgTypePole, OrgTypeSubsidiary:
		return "bg-indigo-50 text-indigo-700 border border-indigo-200/60"
	case OrgTypeService, OrgTypeDepartment:
		return "bg-purple-50 text-purple-700 border border-purple-200/60"
	case OrgTypeTeam, OrgTypeEquipe:
		return "bg-emerald-50 text-emerald-700 border border-emerald-200/60"
	default:
		return "bg-slate-50 text-slate-700 border border-slate-200"
	}
}

type OrgBreadcrumbItem struct {
	ID   string           `json:"id"`
	Name string           `json:"name"`
	Type OrganizationType `json:"type"`
}

func (i OrgBreadcrumbItem) DisplayType() string {
	return i.Type.DisplayLabel()
}

func (i OrgBreadcrumbItem) BadgeClass() string {
	return i.Type.BadgeClass()
}

type OrgBreadcrumb []OrgBreadcrumbItem

func (b OrgBreadcrumb) String() string {
	if len(b) == 0 {
		return ""
	}
	parts := make([]string, len(b))
	for i, item := range b {
		parts[i] = item.Name
	}
	return strings.Join(parts, " > ")
}

type Organization struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Type        OrganizationType `json:"type"`
	ParentID    *string          `json:"parent_id,omitempty"`
	Description string           `json:"description,omitempty"`
	ParentName  string           `json:"parent_name,omitempty"`
	Breadcrumb  OrgBreadcrumb    `json:"breadcrumb,omitempty"`
	Children    []Organization   `json:"children,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
	DeletedAt   *time.Time       `json:"deleted_at,omitempty"`
}

func (o *Organization) Validate() error {
	o.Name = strings.TrimSpace(o.Name)
	if o.Name == "" {
		return ErrInvalidOrganizationInput
	}

	if o.ParentID != nil {
		cleanParent := strings.TrimSpace(*o.ParentID)
		if cleanParent == "" {
			o.ParentID = nil
		} else {
			o.ParentID = &cleanParent
			if o.ID != "" && *o.ParentID == o.ID {
				return ErrCannotBeOwnParent
			}
		}
	}

	o.Type = OrganizationType(strings.TrimSpace(strings.ToUpper(string(o.Type))))
	switch o.Type {
	case OrgTypeEntreprise:
		o.Type = OrgTypeCompany
	case OrgTypeEquipe:
		o.Type = OrgTypeTeam
	case OrgTypeSubsidiary:
		o.Type = OrgTypePole
	case OrgTypeDepartment:
		o.Type = OrgTypeService
	case "":
		o.Type = OrgTypeCompany
	}
	if !o.Type.IsValid() {
		o.Type = OrgTypeOther
	}

	o.Description = strings.TrimSpace(o.Description)
	return nil
}

func (o Organization) HierarchyLevel() int {
	return o.Type.HierarchyLevel()
}

func (o Organization) HierarchyLevelName() string {
	return o.Type.HierarchyLevelName()
}

func (o Organization) DisplayType() string {
	return o.Type.DisplayLabel()
}

func (o Organization) DisplayKind() string {
	return o.Type.DisplayLabel()
}

func (o Organization) DisplayBadgeClass() string {
	return o.Type.BadgeClass()
}

func (o Organization) ParentIDValue() string {
	if o.ParentID == nil {
		return ""
	}
	return *o.ParentID
}

func (o Organization) BreadcrumbString() string {
	if len(o.Breadcrumb) > 0 {
		return o.Breadcrumb.String()
	}
	if o.ParentName != "" {
		return o.ParentName + " > " + o.Name
	}
	return o.Name
}

type OrganizationRepository interface {
	List(ctx context.Context) ([]Organization, error)
	ListParentsEligible(ctx context.Context, currentOrgID string) ([]Organization, error)
	Create(ctx context.Context, org Organization) (Organization, error)
	FindByID(ctx context.Context, id string) (Organization, error)
	Update(ctx context.Context, org Organization) (Organization, error)
	Delete(ctx context.Context, id string) error
	GetBreadcrumb(ctx context.Context, orgID string) (OrgBreadcrumb, error)
}
