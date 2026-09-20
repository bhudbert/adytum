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
	OrgTypeCompany    OrganizationType = "COMPANY"
	OrgTypeSubsidiary OrganizationType = "SUBSIDIARY"
	OrgTypeDepartment OrganizationType = "DEPARTMENT"
	OrgTypeTeam       OrganizationType = "TEAM"
	OrgTypeOther      OrganizationType = "OTHER"
)

func (t OrganizationType) IsValid() bool {
	switch t {
	case OrgTypeCompany, OrgTypeSubsidiary, OrgTypeDepartment, OrgTypeTeam, OrgTypeOther:
		return true
	default:
		return false
	}
}

func (t OrganizationType) DisplayLabel() string {
	switch t {
	case OrgTypeCompany:
		return "Société / Entreprise"
	case OrgTypeSubsidiary:
		return "Filiale"
	case OrgTypeDepartment:
		return "Département / Direction"
	case OrgTypeTeam:
		return "Équipe / Pôle"
	default:
		return "Autre"
	}
}

func (t OrganizationType) BadgeClass() string {
	switch t {
	case OrgTypeCompany:
		return "bg-blue-50 text-blue-700 border border-blue-200/60"
	case OrgTypeSubsidiary:
		return "bg-indigo-50 text-indigo-700 border border-indigo-200/60"
	case OrgTypeDepartment:
		return "bg-purple-50 text-purple-700 border border-purple-200/60"
	case OrgTypeTeam:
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
	if o.Type == "" {
		o.Type = OrgTypeCompany
	}
	if !o.Type.IsValid() {
		o.Type = OrgTypeOther
	}

	o.Description = strings.TrimSpace(o.Description)
	return nil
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
