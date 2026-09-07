package domain_test

import (
	"testing"

	"adytum/internal/shared/contacts/domain"
)

func TestPersonFullName(t *testing.T) {
	t.Run("First and last name", func(t *testing.T) {
		p := domain.Person{
			FirstName: "Marie",
			LastName:  "Curie",
			NickName:  "Manya",
		}
		if p.FullName() != "Marie Curie" {
			t.Fatalf("expected Marie Curie, got %s", p.FullName())
		}
	})

	t.Run("Fallback to nickname", func(t *testing.T) {
		p := domain.Person{
			NickName: "Voltaire",
		}
		if p.FullName() != "Voltaire" {
			t.Fatalf("expected Voltaire, got %s", p.FullName())
		}
	})
}

func TestPersonValidate(t *testing.T) {
	t.Run("Valid with only first and last name", func(t *testing.T) {
		p := domain.Person{
			FirstName: "Marie",
			LastName:  "Curie",
		}
		if err := p.Validate(); err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
	})

	t.Run("Missing first name", func(t *testing.T) {
		p := domain.Person{
			FirstName: "   ",
			LastName:  "Curie",
		}
		if err := p.Validate(); err != domain.ErrInvalidPersonInput {
			t.Fatalf("expected ErrInvalidPersonInput, got %v", err)
		}
	})

	t.Run("Missing last name", func(t *testing.T) {
		p := domain.Person{
			FirstName: "Marie",
			LastName:  "",
		}
		if err := p.Validate(); err != domain.ErrInvalidPersonInput {
			t.Fatalf("expected ErrInvalidPersonInput, got %v", err)
		}
	})

	t.Run("Trims whitespace", func(t *testing.T) {
		p := domain.Person{
			FirstName: "  Marie  ",
			LastName:  "  Curie  ",
			NickName:  "  Manya  ",
		}
		if err := p.Validate(); err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if p.FirstName != "Marie" || p.LastName != "Curie" || p.NickName != "Manya" {
			t.Fatalf("expected trimmed strings, got FirstName=%q LastName=%q NickName=%q", p.FirstName, p.LastName, p.NickName)
		}
	})
}
