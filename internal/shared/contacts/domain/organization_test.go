package domain_test

import (
	"testing"

	"adytum/internal/shared/contacts/domain"
)

func TestOrganizationValidate(t *testing.T) {
	t.Run("Valid organization", func(t *testing.T) {
		org := domain.Organization{
			Name: "Acme Corp",
			Kind: domain.OrganizationKindCompany,
		}
		if err := org.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if org.DisplayKind() != "Société" {
			t.Fatalf("expected Société, got %s", org.DisplayKind())
		}
	})

	t.Run("Missing name", func(t *testing.T) {
		org := domain.Organization{
			Name: "   ",
		}
		if err := org.Validate(); err != domain.ErrInvalidOrganizationInput {
			t.Fatalf("expected ErrInvalidOrganizationInput, got %v", err)
		}
	})

	t.Run("Default kind fallback", func(t *testing.T) {
		org := domain.Organization{
			Name: "Team Rocket",
			Kind: "",
		}
		if err := org.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if org.Kind != domain.OrganizationKindCompany {
			t.Fatalf("expected COMPANY, got %s", org.Kind)
		}
	})

	t.Run("Unknown kind fallback", func(t *testing.T) {
		org := domain.Organization{
			Name: "Mystery Group",
			Kind: "XYZ",
		}
		if err := org.Validate(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if org.Kind != domain.OrganizationKindOther {
			t.Fatalf("expected OTHER, got %s", org.Kind)
		}
	})
}
