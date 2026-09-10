package application

import (
	"context"
	"fmt"

	"adytum/internal/shared/contacts/domain"
)

// PersonService orchestre la logique métier autour des personnes.
// Il délègue la persistance à un domain.PersonRepository.
type PersonService struct {
	repo domain.PersonRepository
}

func NewPersonService(repo domain.PersonRepository) *PersonService {
	return &PersonService{repo: repo}
}

func (s *PersonService) List(ctx context.Context) ([]domain.Person, error) {
	persons, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("person service list: %w", err)
	}
	return persons, nil
}

func (s *PersonService) ListByOrganization(ctx context.Context, orgID string) ([]domain.Person, error) {
	persons, err := s.repo.ListByOrganization(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("person service list by organization: %w", err)
	}
	return persons, nil
}

func (s *PersonService) Create(ctx context.Context, input domain.Person) (domain.Person, error) {
	if err := input.Validate(); err != nil {
		return domain.Person{}, fmt.Errorf("person service create validation: %w", err)
	}
	person, err := s.repo.Create(ctx, input)
	if err != nil {
		return domain.Person{}, fmt.Errorf("person service create: %w", err)
	}
	return person, nil
}

func (s *PersonService) FindByID(ctx context.Context, id int64) (domain.Person, error) {
	person, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return domain.Person{}, fmt.Errorf("person service find by id: %w", err)
	}
	return person, nil
}

func (s *PersonService) Update(ctx context.Context, input domain.Person) (domain.Person, error) {
	if err := input.Validate(); err != nil {
		return domain.Person{}, fmt.Errorf("person service update validation: %w", err)
	}
	person, err := s.repo.Update(ctx, input)
	if err != nil {
		return domain.Person{}, fmt.Errorf("person service update: %w", err)
	}
	return person, nil
}

func (s *PersonService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("person service delete: %w", err)
	}
	return nil
}
