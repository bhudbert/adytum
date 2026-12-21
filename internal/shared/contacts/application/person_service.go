package application

import (
	"context"
	"fmt"
	"time"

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
	if person.OrganizationID != "" {
		now := time.Now()
		_ = s.repo.AddAffiliation(ctx, domain.PersonAffiliation{
			PersonID:       person.ID,
			OrganizationID: person.OrganizationID,
			StartDate:      &now,
			IsCurrent:      true,
		})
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

func (s *PersonService) GetAffiliationsByPerson(ctx context.Context, personID int64) ([]domain.PersonAffiliation, error) {
	affs, err := s.repo.GetAffiliationsByPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("person service get affiliations: %w", err)
	}
	return affs, nil
}

func (s *PersonService) GetMembersByOrganization(ctx context.Context, orgID string, currentOnly bool) ([]domain.OrganizationMember, error) {
	members, err := s.repo.GetMembersByOrganization(ctx, orgID, currentOnly)
	if err != nil {
		return nil, fmt.Errorf("person service get members by organization: %w", err)
	}
	return members, nil
}

func (s *PersonService) AddAffiliation(ctx context.Context, aff domain.PersonAffiliation, endPrevious bool) error {
	if err := aff.Validate(); err != nil {
		return fmt.Errorf("person service add affiliation validation: %w", err)
	}

	// Clôturer l'affiliation active précédente si demandé et si la nouvelle est active
	if endPrevious && aff.IsCurrent {
		endDate := time.Now()
		if aff.StartDate != nil && !aff.StartDate.IsZero() {
			endDate = *aff.StartDate
		}
		if err := s.repo.EndCurrentAffiliation(ctx, aff.PersonID, endDate); err != nil {
			return fmt.Errorf("person service end previous affiliation: %w", err)
		}
	}

	if err := s.repo.AddAffiliation(ctx, aff); err != nil {
		return fmt.Errorf("person service add affiliation: %w", err)
	}

	// Synchroniser le champ organization_id de la personne depuis l'affiliation active
	s.syncPersonCurrentOrganization(ctx, aff.PersonID)

	return nil
}

func (s *PersonService) UpdateAffiliation(ctx context.Context, aff domain.PersonAffiliation, endPrevious bool) error {
	if err := aff.Validate(); err != nil {
		return fmt.Errorf("person service update affiliation validation: %w", err)
	}

	if endPrevious && aff.IsCurrent {
		endDate := time.Now()
		if aff.StartDate != nil && !aff.StartDate.IsZero() {
			endDate = *aff.StartDate
		}
		if err := s.repo.EndCurrentAffiliation(ctx, aff.PersonID, endDate); err != nil {
			return fmt.Errorf("person service end previous affiliation: %w", err)
		}
	}

	if err := s.repo.UpdateAffiliation(ctx, aff); err != nil {
		return fmt.Errorf("person service update affiliation: %w", err)
	}

	s.syncPersonCurrentOrganization(ctx, aff.PersonID)
	return nil
}

func (s *PersonService) DeleteAffiliation(ctx context.Context, personID int64, affID string) error {
	if err := s.repo.DeleteAffiliation(ctx, personID, affID); err != nil {
		return fmt.Errorf("person service delete affiliation: %w", err)
	}

	s.syncPersonCurrentOrganization(ctx, personID)
	return nil
}

func (s *PersonService) EndCurrentAffiliation(ctx context.Context, personID int64, endDate time.Time) error {
	if endDate.IsZero() {
		endDate = time.Now()
	}
	if err := s.repo.EndCurrentAffiliation(ctx, personID, endDate); err != nil {
		return fmt.Errorf("person service end current affiliation: %w", err)
	}

	s.syncPersonCurrentOrganization(ctx, personID)

	return nil
}

func (s *PersonService) syncPersonCurrentOrganization(ctx context.Context, personID int64) {
	affs, err := s.repo.GetAffiliationsByPerson(ctx, personID)
	if err != nil {
		return
	}
	var activeOrgID string
	for _, a := range affs {
		if a.IsCurrent {
			activeOrgID = a.OrganizationID
			break
		}
	}
	person, err := s.repo.FindByID(ctx, personID)
	if err == nil {
		person.OrganizationID = activeOrgID
		_, _ = s.repo.Update(ctx, person)
	}
}

