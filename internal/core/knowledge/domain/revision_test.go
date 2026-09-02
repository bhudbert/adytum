package domain_test

import (
	"testing"

	"adytum/internal/core/knowledge/domain"
)

func TestRevisionSubject_Validate(t *testing.T) {
	tests := []struct {
		name    string
		subject domain.RevisionSubject
		wantErr error
	}{
		{
			name: "Valid subject",
			subject: domain.RevisionSubject{
				Title:       "Certification AWS DevOps",
				Description: "Cartes mémoires pour l'examen DOP-C02",
				Color:       "#f59e0b",
			},
			wantErr: nil,
		},
		{
			name: "Valid subject with default color",
			subject: domain.RevisionSubject{
				Title: "GCP Architect",
			},
			wantErr: nil,
		},
		{
			name: "Empty title error",
			subject: domain.RevisionSubject{
				Title: "   ",
			},
			wantErr: domain.ErrEmptySubjectTitle,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.subject.Validate()
			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if tt.subject.Color == "" {
					t.Fatalf("expected default color, got empty string")
				}
			}
		})
	}
}

func TestRevisionCard_Validate(t *testing.T) {
	tests := []struct {
		name    string
		card    domain.RevisionCard
		wantErr error
	}{
		{
			name: "Valid two steps card",
			card: domain.RevisionCard{
				SubjectID:    1,
				Title:        "Capitale de la France ?",
				Format:       domain.CardFormatTwoSteps,
				Step1Content: "Paris",
			},
			wantErr: nil,
		},
		{
			name: "Valid three steps card",
			card: domain.RevisionCard{
				SubjectID:    1,
				Title:        "Algorithme de tri rapide ?",
				Format:       domain.CardFormatThreeSteps,
				Step1Content: "Indice: Diviser pour régner avec pivot",
				Step2Content: "Quicksort O(n log n)",
			},
			wantErr: nil,
		},
		{
			name: "Missing subject id error",
			card: domain.RevisionCard{
				SubjectID:    0,
				Title:        "Question sans sujet ?",
				Format:       domain.CardFormatTwoSteps,
				Step1Content: "Réponse",
			},
			wantErr: domain.ErrEmptyCardSubject,
		},
		{
			name: "Empty title error",
			card: domain.RevisionCard{
				SubjectID:    1,
				Title:        "   ",
				Format:       domain.CardFormatTwoSteps,
				Step1Content: "Paris",
			},
			wantErr: domain.ErrEmptyCardTitle,
		},
		{
			name: "Empty step1 error",
			card: domain.RevisionCard{
				SubjectID:    1,
				Title:        "Capitale ?",
				Format:       domain.CardFormatTwoSteps,
				Step1Content: "  ",
			},
			wantErr: domain.ErrEmptyStep1Content,
		},
		{
			name: "Three steps missing step2 error",
			card: domain.RevisionCard{
				SubjectID:    1,
				Title:        "Capitale ?",
				Format:       domain.CardFormatThreeSteps,
				Step1Content: "Indice",
				Step2Content: "  ",
			},
			wantErr: domain.ErrEmptyStep2Content,
		},
		{
			name: "Invalid format error",
			card: domain.RevisionCard{
				SubjectID:    1,
				Title:        "Capitale ?",
				Format:       "FOUR_STEPS",
				Step1Content: "Paris",
			},
			wantErr: domain.ErrInvalidCardFormat,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.card.Validate()
			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			}
		})
	}
}
