package sqlite_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	contactssqlite "adytum/internal/shared/contacts/adapters/out/sqlite"
	"adytum/internal/shared/contacts/domain"
	"adytum/internal/shared/sqlite"
)

func TestPersonRepository_SQLite(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	if err := contactssqlite.EnsurePersonSchema(ctx, db); err != nil {
		t.Fatalf("failed to ensure person schema: %v", err)
	}

	orgRepo := contactssqlite.NewOrganizationRepository(db)
	org, err := orgRepo.Create(ctx, domain.Organization{
		Name: "Cyberdyne Systems",
		Kind: domain.OrganizationKindCompany,
	})
	if err != nil {
		t.Fatalf("failed to create organization: %v", err)
	}

	repo := contactssqlite.NewPersonRepository(db)

	// Create
	person := domain.Person{
		OrganizationID:  fmt.Sprintf("%d", org.ID),
		FirstName:       "John",
		LastName:        "Connor",
		NickName:        "JC",
		BirthDate:       time.Date(1985, 2, 28, 0, 0, 0, 0, time.UTC),
		Email:           "john.connor@resistance.net",
		Tel:             "0102030405",
		AdressFirstLine: "123 Hideout Way",
		ZipCode:         "90210",
		City:            "Los Angeles",
		Country:         "USA",
	}

	created, err := repo.Create(ctx, person)
	if err != nil {
		t.Fatalf("failed to create person: %v", err)
	}
	if created.ID <= 0 {
		t.Fatalf("expected ID > 0, got %d", created.ID)
	}
	if created.FirstName != "John" {
		t.Fatalf("expected FirstName 'John', got %q", created.FirstName)
	}
	if created.OrganizationName != "Cyberdyne Systems" {
		t.Fatalf("expected OrganizationName 'Cyberdyne Systems', got %q", created.OrganizationName)
	}

	// Create with only FirstName and LastName
	minPerson, err := repo.Create(ctx, domain.Person{
		FirstName: "Sarah",
		LastName:  "Connor",
	})
	if err != nil {
		t.Fatalf("failed to create minimal person: %v", err)
	}
	if minPerson.ID <= 0 || minPerson.FirstName != "Sarah" || minPerson.LastName != "Connor" {
		t.Fatalf("unexpected minimal person: %#v", minPerson)
	}
	if !minPerson.BirthDate.IsZero() {
		t.Fatalf("expected zero birth date, got %v", minPerson.BirthDate)
	}

	// FindByID
	found, err := repo.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("failed to find person by id: %v", err)
	}
	if found.Email != "john.connor@resistance.net" {
		t.Fatalf("expected email 'john.connor@resistance.net', got %q", found.Email)
	}

	// List
	list, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("failed to list persons: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 persons, got %d", len(list))
	}

	// ListByOrganization
	byOrg, err := repo.ListByOrganization(ctx, fmt.Sprintf("%d", org.ID))
	if err != nil {
		t.Fatalf("failed to list by org: %v", err)
	}
	if len(byOrg) != 1 {
		t.Fatalf("expected 1 person in org, got %d", len(byOrg))
	}

	// Update
	found.City = "San Francisco"
	updated, err := repo.Update(ctx, found)
	if err != nil {
		t.Fatalf("failed to update person: %v", err)
	}
	if updated.City != "San Francisco" {
		t.Fatalf("expected city 'San Francisco', got %q", updated.City)
	}

	// Delete
	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("failed to delete person: %v", err)
	}

	_, err = repo.FindByID(ctx, created.ID)
	if err == nil {
		t.Fatal("expected error finding deleted person")
	}
}
