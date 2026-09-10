package application

import (
	"context"
	"fmt"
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
