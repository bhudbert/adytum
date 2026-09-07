package application

import (
	"context"
	"fmt"

	"adytum/internal/shared/contacts/domain"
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

func (s *OrganizationService) Create(ctx context.Context, input domain.Organization) (domain.Organization, error) {
	if err := input.Validate(); err != nil {
		return domain.Organization{}, fmt.Errorf("organization service create validation: %w", err)
	}
	org, err := s.repo.Create(ctx, input)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("organization service create: %w", err)
	}
	return org, nil
}

func (s *OrganizationService) FindByID(ctx context.Context, id int64) (domain.Organization, error) {
	org, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("organization service find by id: %w", err)
	}
	return org, nil
}

func (s *OrganizationService) Update(ctx context.Context, input domain.Organization) (domain.Organization, error) {
	if err := input.Validate(); err != nil {
		return domain.Organization{}, fmt.Errorf("organization service update validation: %w", err)
	}
	org, err := s.repo.Update(ctx, input)
	if err != nil {
		return domain.Organization{}, fmt.Errorf("organization service update: %w", err)
	}
	return org, nil
}

func (s *OrganizationService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("organization service delete: %w", err)
	}
	return nil
}
