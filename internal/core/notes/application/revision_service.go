package application

import (
	"context"
	"fmt"

	"adytum/internal/core/notes/domain"
)

type RevisionService struct {
	subjectRepo domain.RevisionSubjectRepository
	cardRepo    domain.RevisionCardRepository
}

func NewRevisionService(
	subjectRepo domain.RevisionSubjectRepository,
	cardRepo domain.RevisionCardRepository,
) *RevisionService {
	return &RevisionService{
		subjectRepo: subjectRepo,
		cardRepo:    cardRepo,
	}
}

// Sujets
func (s *RevisionService) CreateSubject(ctx context.Context, subject domain.RevisionSubject) (domain.RevisionSubject, error) {
	if err := subject.Validate(); err != nil {
		return domain.RevisionSubject{}, fmt.Errorf("revision service create subject validation: %w", err)
	}

	created, err := s.subjectRepo.Create(ctx, subject)
	if err != nil {
		return domain.RevisionSubject{}, fmt.Errorf("revision service create subject: %w", err)
	}
	return created, nil
}

func (s *RevisionService) GetSubject(ctx context.Context, id int64) (domain.RevisionSubject, error) {
	subj, err := s.subjectRepo.FindByID(ctx, id)
	if err != nil {
		return domain.RevisionSubject{}, fmt.Errorf("revision service get subject: %w", err)
	}
	return subj, nil
}

func (s *RevisionService) UpdateSubject(ctx context.Context, subject domain.RevisionSubject) (domain.RevisionSubject, error) {
	if err := subject.Validate(); err != nil {
		return domain.RevisionSubject{}, fmt.Errorf("revision service update subject validation: %w", err)
	}

	updated, err := s.subjectRepo.Update(ctx, subject)
	if err != nil {
		return domain.RevisionSubject{}, fmt.Errorf("revision service update subject: %w", err)
	}
	return updated, nil
}

func (s *RevisionService) DeleteSubject(ctx context.Context, id int64) error {
	if err := s.subjectRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("revision service delete subject: %w", err)
	}
	return nil
}

func (s *RevisionService) ListSubjects(ctx context.Context) ([]domain.RevisionSubject, error) {
	subjects, err := s.subjectRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("revision service list subjects: %w", err)
	}
	return subjects, nil
}

// Cartes
func (s *RevisionService) CreateCard(ctx context.Context, card domain.RevisionCard) (domain.RevisionCard, error) {
	if err := card.Validate(); err != nil {
		return domain.RevisionCard{}, fmt.Errorf("revision service create card validation: %w", err)
	}

	// Vérifier l'existence du sujet uniquement si la carte n'est pas rattachée à un manuel
	if card.BookID == nil || *card.BookID == "" {
		if _, err := s.subjectRepo.FindByID(ctx, card.SubjectID); err != nil {
			return domain.RevisionCard{}, fmt.Errorf("revision service create card subject check: %w", err)
		}
	}

	created, err := s.cardRepo.Create(ctx, card)
	if err != nil {
		return domain.RevisionCard{}, fmt.Errorf("revision service create card: %w", err)
	}
	return created, nil
}

func (s *RevisionService) GetCard(ctx context.Context, id int64) (domain.RevisionCard, error) {
	card, err := s.cardRepo.FindByID(ctx, id)
	if err != nil {
		return domain.RevisionCard{}, fmt.Errorf("revision service get card: %w", err)
	}
	return card, nil
}

func (s *RevisionService) UpdateCard(ctx context.Context, card domain.RevisionCard) (domain.RevisionCard, error) {
	if err := card.Validate(); err != nil {
		return domain.RevisionCard{}, fmt.Errorf("revision service update card validation: %w", err)
	}

	if card.BookID == nil || *card.BookID == "" {
		if _, err := s.subjectRepo.FindByID(ctx, card.SubjectID); err != nil {
			return domain.RevisionCard{}, fmt.Errorf("revision service update card subject check: %w", err)
		}
	}

	updated, err := s.cardRepo.Update(ctx, card)
	if err != nil {
		return domain.RevisionCard{}, fmt.Errorf("revision service update card: %w", err)
	}
	return updated, nil
}

func (s *RevisionService) DeleteCard(ctx context.Context, id int64) error {
	if err := s.cardRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("revision service delete card: %w", err)
	}
	return nil
}

func (s *RevisionService) ListCardsBySubject(ctx context.Context, subjectID int64) ([]domain.RevisionCard, error) {
	cards, err := s.cardRepo.ListBySubject(ctx, subjectID)
	if err != nil {
		return nil, fmt.Errorf("revision service list cards by subject: %w", err)
	}
	return cards, nil
}

func (s *RevisionService) GetRevisionDeckBySubject(ctx context.Context, subjectID int64) (domain.RevisionSubject, []domain.RevisionCard, error) {
	subj, err := s.subjectRepo.FindByID(ctx, subjectID)
	if err != nil {
		return domain.RevisionSubject{}, nil, fmt.Errorf("revision service get deck subject: %w", err)
	}

	cards, err := s.cardRepo.ListForRevision(ctx, subjectID)
	if err != nil {
		return domain.RevisionSubject{}, nil, fmt.Errorf("revision service get deck cards: %w", err)
	}
	return subj, cards, nil
}

func (s *RevisionService) ListCardsByBook(ctx context.Context, bookID string) ([]domain.RevisionCard, error) {
	cards, err := s.cardRepo.ListByBook(ctx, bookID)
	if err != nil {
		return nil, fmt.Errorf("revision service list cards by book: %w", err)
	}
	return cards, nil
}

func (s *RevisionService) GetRevisionDeckByBook(ctx context.Context, bookID string) ([]domain.RevisionCard, error) {
	cards, err := s.cardRepo.ListForRevisionByBook(ctx, bookID)
	if err != nil {
		return nil, fmt.Errorf("revision service get deck cards by book: %w", err)
	}
	return cards, nil
}

func (s *RevisionService) CountCardsByBook(ctx context.Context, bookID string) (int, error) {
	return s.cardRepo.CountByBook(ctx, bookID)
}
