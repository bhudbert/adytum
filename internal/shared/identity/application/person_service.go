package application

import (
	"context"
	"fmt"

	identitydomain "adytum/internal/shared/identity/domain"
)

// PersonService orchestre la logique métier autour des personnes.
// Il délègue la persistance à un identitydomain.PersonRepository.
type PersonService struct {
	repo identitydomain.PersonRepository
}

func NewPersonService(repo identitydomain.PersonRepository) *PersonService {
	return &PersonService{repo: repo}
}

func (s *PersonService) List(ctx context.Context) ([]identitydomain.Person, error) {
	persons, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("person service list: %w", err)
	}
	return persons, nil
}

func (s *PersonService) Create(ctx context.Context, input identitydomain.Person) (identitydomain.Person, error) {
	person, err := s.repo.Create(ctx, input)
	if err != nil {
		return identitydomain.Person{}, fmt.Errorf("person service create: %w", err)
	}
	return person, nil
}

func (s *PersonService) FindByID(ctx context.Context, id int64) (identitydomain.Person, error) {
	person, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return identitydomain.Person{}, fmt.Errorf("person service find by id: %w", err)
	}
	return person, nil
}

func (s *PersonService) Update(ctx context.Context, input identitydomain.Person) (identitydomain.Person, error) {
	person, err := s.repo.Update(ctx, input)
	if err != nil {
		return identitydomain.Person{}, fmt.Errorf("person service update: %w", err)
	}
	return person, nil
}

func (s *PersonService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("person service delete: %w", err)
	}
	return nil
}
