package domain

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidCardFormat  = errors.New("format de carte invalide (attendu: TWO_STEPS ou THREE_STEPS)")
	ErrEmptySubjectTitle  = errors.New("le titre du sujet de révision est obligatoire")
	ErrEmptyCardTitle     = errors.New("le titre / libellé de la fiche de révision est obligatoire")
	ErrEmptyCardSubject   = errors.New("le rattachement à un sujet de révision valide est obligatoire")
	ErrEmptyStep1Content  = errors.New("le contenu de l'étape 1 est obligatoire")
	ErrEmptyStep2Content  = errors.New("le contenu de l'étape 2 est obligatoire pour une fiche en 3 étapes")
	ErrSubjectNotFound    = errors.New("sujet de révision introuvable")
	ErrCardNotFound       = errors.New("fiche de révision introuvable")
)

type RevisionSubject struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Color       string     `json:"color"`
	CardCount   int        `json:"card_count,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
}

func (s *RevisionSubject) Validate() error {
	s.Title = strings.TrimSpace(s.Title)
	if s.Title == "" {
		return ErrEmptySubjectTitle
	}

	s.Color = strings.TrimSpace(s.Color)
	if s.Color == "" {
		s.Color = "#4f46e5"
	}

	s.Description = strings.TrimSpace(s.Description)
	return nil
}

type CardFormat string

const (
	CardFormatTwoSteps   CardFormat = "TWO_STEPS"
	CardFormatThreeSteps CardFormat = "THREE_STEPS"
)

func (f CardFormat) IsValid() bool {
	return f == CardFormatTwoSteps || f == CardFormatThreeSteps
}

type RevisionCard struct {
	ID           int64      `json:"id"`
	SubjectID    int64      `json:"subject_id,omitempty"`
	SubjectTitle string     `json:"subject_title,omitempty"`
	BookID       *string    `json:"book_id,omitempty"`
	BookTitle    string     `json:"book_title,omitempty"`
	Title        string     `json:"title"`
	Format       CardFormat `json:"format"`
	Step1Content string     `json:"step1_content"`
	Step2Content string     `json:"step2_content"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
}

func (c *RevisionCard) Validate() error {
	hasBook := c.BookID != nil && strings.TrimSpace(*c.BookID) != ""
	if c.SubjectID <= 0 && !hasBook {
		return ErrEmptyCardSubject
	}

	c.Title = strings.TrimSpace(c.Title)
	if c.Title == "" {
		return ErrEmptyCardTitle
	}

	if c.Format == "" {
		c.Format = CardFormatTwoSteps
	}
	if !c.Format.IsValid() {
		return ErrInvalidCardFormat
	}

	c.Step1Content = strings.TrimSpace(c.Step1Content)
	if c.Step1Content == "" {
		return ErrEmptyStep1Content
	}

	if c.Format == CardFormatThreeSteps {
		c.Step2Content = strings.TrimSpace(c.Step2Content)
		if c.Step2Content == "" {
			return ErrEmptyStep2Content
		}
	} else {
		c.Step2Content = ""
	}

	return nil
}

type RevisionSubjectRepository interface {
	Create(ctx context.Context, subject RevisionSubject) (RevisionSubject, error)
	FindByID(ctx context.Context, id int64) (RevisionSubject, error)
	Update(ctx context.Context, subject RevisionSubject) (RevisionSubject, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]RevisionSubject, error)
}

type RevisionCardRepository interface {
	Create(ctx context.Context, card RevisionCard) (RevisionCard, error)
	FindByID(ctx context.Context, id int64) (RevisionCard, error)
	Update(ctx context.Context, card RevisionCard) (RevisionCard, error)
	Delete(ctx context.Context, id int64) error
	ListBySubject(ctx context.Context, subjectID int64) ([]RevisionCard, error)
	ListForRevision(ctx context.Context, subjectID int64) ([]RevisionCard, error)
	ListByBook(ctx context.Context, bookID string) ([]RevisionCard, error)
	ListForRevisionByBook(ctx context.Context, bookID string) ([]RevisionCard, error)
	CountByBook(ctx context.Context, bookID string) (int, error)
}
