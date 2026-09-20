package application

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"

	"adytum/internal/shared/identity/domain"
)

type OrganizationService struct {
	repo domain.OrganizationRepository
}

func NewOrganizationService(repo domain.OrganizationRepository) *OrganizationService {
	return &OrganizationService{repo: repo}
}

func (s *OrganizationService) List(ctx context.Context) ([]domain.Organization, error) {
	orgs, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("organization service list: %w", err)
	}
	return orgs, nil
}

func (s *OrganizationService) ListParentsEligible(ctx context.Context, currentOrgID string) ([]domain.Organization, error) {
	orgs, err := s.repo.ListParentsEligible(ctx, strings.TrimSpace(currentOrgID))
	if err != nil {
		return nil, fmt.Errorf("organization service list parents eligible: %w", err)
	}
	return orgs, nil
}

func (s *OrganizationService) Create(ctx context.Context, org domain.Organization) (domain.Organization, error) {
	if strings.TrimSpace(org.ID) == "" {
		org.ID = uuid.NewString()
	}

	if err := org.Validate(); err != nil {
		return domain.Organization{}, fmt.Errorf("organization service create validate: %w", err)
	}

	created, err := s.repo.Create(ctx, org)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("organization service create: %w", err)
	}
	return created, nil
}

func (s *OrganizationService) GetByID(ctx context.Context, id string) (domain.Organization, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.Organization{}, domain.ErrOrganizationNotFound
	}

	org, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("organization service get by id: %w", err)
	}
	return org, nil
}

func (s *OrganizationService) Update(ctx context.Context, org domain.Organization) (domain.Organization, error) {
	org.ID = strings.TrimSpace(org.ID)
	if org.ID == "" {
		return domain.Organization{}, domain.ErrOrganizationNotFound
	}

	if err := org.Validate(); err != nil {
		return domain.Organization{}, fmt.Errorf("organization service update validate: %w", err)
	}

	updated, err := s.repo.Update(ctx, org)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("organization service update: %w", err)
	}
	return updated, nil
}

func (s *OrganizationService) Delete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return domain.ErrOrganizationNotFound
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("organization service delete: %w", err)
	}
	return nil
}

func (s *OrganizationService) GetBreadcrumb(ctx context.Context, orgID string) (domain.OrgBreadcrumb, error) {
	orgID = strings.TrimSpace(orgID)
	if orgID == "" {
		return nil, domain.ErrOrganizationNotFound
	}

	bc, err := s.repo.GetBreadcrumb(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("organization service get breadcrumb: %w", err)
	}
	return bc, nil
}

func (s *OrganizationService) ListOrganizationsForSelect(ctx context.Context) ([]domain.Organization, error) {
	orgs, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("organization service list for select: %w", err)
	}

	byID := make(map[string]domain.Organization, len(orgs))
	for _, o := range orgs {
		byID[o.ID] = o
	}

	result := make([]domain.Organization, len(orgs))
	for i, o := range orgs {
		var chain domain.OrgBreadcrumb
		curr := &o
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
			parent, exists := byID[*curr.ParentID]
			if !exists {
				break
			}
			curr = &parent
		}

		o.Breadcrumb = chain
		if len(chain) > 0 {
			o.Name = chain.String()
		}
		result[i] = o
	}

	sort.Slice(result, func(i, j int) bool {
		return strings.ToLower(result[i].Name) < strings.ToLower(result[j].Name)
	})

	return result, nil
}
