package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"adytum/internal/core/notes/application"
	"adytum/internal/core/notes/domain"
)

type mockRevisionSubjectRepo struct {
	subjects map[int64]domain.RevisionSubject
	nextID   int64
}

func newMockRevisionSubjectRepo() *mockRevisionSubjectRepo {
	return &mockRevisionSubjectRepo{
		subjects: make(map[int64]domain.RevisionSubject),
		nextID:   1,
	}
}

func (m *mockRevisionSubjectRepo) Create(ctx context.Context, s domain.RevisionSubject) (domain.RevisionSubject, error) {
	s.ID = m.nextID
	m.nextID++
	s.CreatedAt = time.Now()
	s.UpdatedAt = time.Now()
	m.subjects[s.ID] = s
	return s, nil
}

func (m *mockRevisionSubjectRepo) FindByID(ctx context.Context, id int64) (domain.RevisionSubject, error) {
	s, ok := m.subjects[id]
	if !ok || s.DeletedAt != nil {
		return domain.RevisionSubject{}, domain.ErrSubjectNotFound
	}
	return s, nil
}

func (m *mockRevisionSubjectRepo) Update(ctx context.Context, s domain.RevisionSubject) (domain.RevisionSubject, error) {
	existing, ok := m.subjects[s.ID]
	if !ok || existing.DeletedAt != nil {
		return domain.RevisionSubject{}, domain.ErrSubjectNotFound
	}
	s.UpdatedAt = time.Now()
	m.subjects[s.ID] = s
	return s, nil
}

func (m *mockRevisionSubjectRepo) Delete(ctx context.Context, id int64) error {
	s, ok := m.subjects[id]
	if !ok || s.DeletedAt != nil {
		return domain.ErrSubjectNotFound
	}
	now := time.Now()
	s.DeletedAt = &now
	m.subjects[id] = s
	return nil
}

func (m *mockRevisionSubjectRepo) List(ctx context.Context) ([]domain.RevisionSubject, error) {
	var list []domain.RevisionSubject
	for _, s := range m.subjects {
		if s.DeletedAt == nil {
			list = append(list, s)
		}
	}
	return list, nil
}

type mockRevisionCardRepo struct {
	cards  map[int64]domain.RevisionCard
	nextID int64
}

func newMockRevisionCardRepo() *mockRevisionCardRepo {
	return &mockRevisionCardRepo{
		cards:  make(map[int64]domain.RevisionCard),
		nextID: 1,
	}
}

func (m *mockRevisionCardRepo) Create(ctx context.Context, card domain.RevisionCard) (domain.RevisionCard, error) {
	card.ID = m.nextID
	m.nextID++
	card.CreatedAt = time.Now()
	card.UpdatedAt = time.Now()
	m.cards[card.ID] = card
	return card, nil
}

func (m *mockRevisionCardRepo) FindByID(ctx context.Context, id int64) (domain.RevisionCard, error) {
	card, ok := m.cards[id]
	if !ok || card.DeletedAt != nil {
		return domain.RevisionCard{}, domain.ErrCardNotFound
	}
	return card, nil
}

func (m *mockRevisionCardRepo) Update(ctx context.Context, card domain.RevisionCard) (domain.RevisionCard, error) {
	existing, ok := m.cards[card.ID]
	if !ok || existing.DeletedAt != nil {
		return domain.RevisionCard{}, domain.ErrCardNotFound
	}
	card.UpdatedAt = time.Now()
	m.cards[card.ID] = card
	return card, nil
}

func (m *mockRevisionCardRepo) Delete(ctx context.Context, id int64) error {
	card, ok := m.cards[id]
	if !ok || card.DeletedAt != nil {
		return domain.ErrCardNotFound
	}
	now := time.Now()
	card.DeletedAt = &now
	m.cards[id] = card
	return nil
}

func (m *mockRevisionCardRepo) ListBySubject(ctx context.Context, subjectID int64) ([]domain.RevisionCard, error) {
	var list []domain.RevisionCard
	for _, c := range m.cards {
		if c.DeletedAt != nil {
			continue
		}
		if c.SubjectID == subjectID {
			list = append(list, c)
		}
	}
	return list, nil
}

func (m *mockRevisionCardRepo) ListForRevision(ctx context.Context, subjectID int64) ([]domain.RevisionCard, error) {
	return m.ListBySubject(ctx, subjectID)
}

func (m *mockRevisionCardRepo) ListByBook(ctx context.Context, bookID string) ([]domain.RevisionCard, error) {
	var list []domain.RevisionCard
	for _, c := range m.cards {
		if c.DeletedAt == nil && c.BookID != nil && *c.BookID == bookID {
			list = append(list, c)
		}
	}
	return list, nil
}

func (m *mockRevisionCardRepo) ListForRevisionByBook(ctx context.Context, bookID string) ([]domain.RevisionCard, error) {
	return m.ListByBook(ctx, bookID)
}

func (m *mockRevisionCardRepo) CountByBook(ctx context.Context, bookID string) (int, error) {
	list, _ := m.ListByBook(ctx, bookID)
	return len(list), nil
}

func TestRevisionService_SubjectAndCard(t *testing.T) {
	ctx := context.Background()
	subjRepo := newMockRevisionSubjectRepo()
	cardRepo := newMockRevisionCardRepo()
	svc := application.NewRevisionService(subjRepo, cardRepo)

	// 1. Create Subject
	subj, err := svc.CreateSubject(ctx, domain.RevisionSubject{
		Title:       "Certification AWS DevOps",
		Description: "Préparation examen",
		Color:       "#f59e0b",
	})
	if err != nil {
		t.Fatalf("unexpected error creating subject: %v", err)
	}
	if subj.ID != 1 {
		t.Errorf("expected subject ID 1, got %d", subj.ID)
	}

	// 2. Create Card linked to Subject
	card, err := svc.CreateCard(ctx, domain.RevisionCard{
		SubjectID:    subj.ID,
		Title:        "Définition de RTO ?",
		Format:       domain.CardFormatTwoSteps,
		Step1Content: "Recovery Time Objective (durée max d'interruption)",
	})
	if err != nil {
		t.Fatalf("unexpected error creating card: %v", err)
	}
	if card.ID != 1 || card.SubjectID != subj.ID {
		t.Errorf("expected card ID 1 with SubjectID 1, got %+v", card)
	}

	// 3. Card creation with invalid subject fails
	_, err = svc.CreateCard(ctx, domain.RevisionCard{
		SubjectID:    999,
		Title:        "Invalid subject",
		Format:       domain.CardFormatTwoSteps,
		Step1Content: "Response",
	})
	if err == nil {
		t.Fatalf("expected error when creating card with non-existing subject")
	}

	// 4. Get Revision Deck by Subject
	s, deck, err := svc.GetRevisionDeckBySubject(ctx, subj.ID)
	if err != nil || len(deck) != 1 || s.Title != "Certification AWS DevOps" {
		t.Fatalf("expected 1 card in deck, got %v, err: %v", deck, err)
	}

	// 5. Delete Card & Delete Subject
	if err := svc.DeleteCard(ctx, card.ID); err != nil {
		t.Fatalf("error deleting card: %v", err)
	}
	_, err = svc.GetCard(ctx, card.ID)
	if !errors.Is(err, domain.ErrCardNotFound) {
		t.Fatalf("expected ErrCardNotFound after card deletion")
	}

	if err := svc.DeleteSubject(ctx, subj.ID); err != nil {
		t.Fatalf("error deleting subject: %v", err)
	}
	_, err = svc.GetSubject(ctx, subj.ID)
	if !errors.Is(err, domain.ErrSubjectNotFound) {
		t.Fatalf("expected ErrSubjectNotFound after subject deletion")
	}
}
