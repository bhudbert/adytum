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
	if created.OrganizationName != "" {
		t.Fatalf("expected empty OrganizationName without current affiliation, got %q", created.OrganizationName)
	}

	// Add current affiliation and verify OrganizationName is derived from it
	if err := repo.AddAffiliation(ctx, domain.PersonAffiliation{
		PersonID:       created.ID,
		OrganizationID: fmt.Sprintf("%d", org.ID),
		RoleOrTitle:    "Leader",
		IsCurrent:      true,
	}); err != nil {
		t.Fatalf("failed to add affiliation: %v", err)
	}

	created, err = repo.FindByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("failed to reload person after affiliation: %v", err)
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

	// --- Tests Affiliations & Membres ---
	t.Run("AffiliationsAndMembers", func(t *testing.T) {
		p, err := repo.Create(ctx, domain.Person{
			FirstName: "Grace",
			LastName:  "Hopper",
		})
		if err != nil {
			t.Fatalf("failed to create person for affiliation: %v", err)
		}

		orgIDStr := fmt.Sprintf("%d", org.ID)
		start1 := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
		end1 := time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC)

		// 1. Affiliation passée
		affPast := domain.PersonAffiliation{
			PersonID:       p.ID,
			OrganizationID: orgIDStr,
			RoleOrTitle:    "Consultante",
			ContextNotes:   "Projet initial",
			StartDate:      &start1,
			EndDate:        &end1,
			IsCurrent:      false,
		}
		if err := repo.AddAffiliation(ctx, affPast); err != nil {
			t.Fatalf("failed to add past affiliation: %v", err)
		}

		// 2. Affiliation active
		start2 := time.Date(2022, 1, 2, 0, 0, 0, 0, time.UTC)
		affCurrent := domain.PersonAffiliation{
			PersonID:       p.ID,
			OrganizationID: orgIDStr,
			RoleOrTitle:    "Directrice R&D",
			ContextNotes:   "Direction de programme",
			StartDate:      &start2,
			IsCurrent:      true,
		}
		if err := repo.AddAffiliation(ctx, affCurrent); err != nil {
			t.Fatalf("failed to add current affiliation: %v", err)
		}

		// 3. GetAffiliationsByPerson
		affs, err := repo.GetAffiliationsByPerson(ctx, p.ID)
		if err != nil {
			t.Fatalf("failed to get affiliations: %v", err)
		}
		if len(affs) != 2 {
			t.Fatalf("expected 2 affiliations, got %d", len(affs))
		}
		if !affs[0].IsCurrent || affs[0].RoleOrTitle != "Directrice R&D" {
			t.Errorf("expected first affiliation to be current Directrice R&D, got %+v", affs[0])
		}
		if affs[0].OrganizationName != "Cyberdyne Systems" {
			t.Errorf("expected org name 'Cyberdyne Systems', got %q", affs[0].OrganizationName)
		}

		// 4. GetMembersByOrganization (currentOnly = true)
		currentMembers, err := repo.GetMembersByOrganization(ctx, orgIDStr, true)
		if err != nil {
			t.Fatalf("failed to get current members: %v", err)
		}
		if len(currentMembers) != 1 {
			t.Fatalf("expected 1 current member, got %d", len(currentMembers))
		}
		if currentMembers[0].PersonID != p.ID || currentMembers[0].RoleOrTitle != "Directrice R&D" {
			t.Errorf("unexpected current member: %+v", currentMembers[0])
		}

		// 5. GetMembersByOrganization (currentOnly = false -> historique complet)
		allMembers, err := repo.GetMembersByOrganization(ctx, orgIDStr, false)
		if err != nil {
			t.Fatalf("failed to get all members: %v", err)
		}
		if len(allMembers) != 2 {
			t.Fatalf("expected 2 member records in history, got %d", len(allMembers))
		}

		// 6. EndCurrentAffiliation
		endNow := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
		if err := repo.EndCurrentAffiliation(ctx, p.ID, endNow); err != nil {
			t.Fatalf("failed to end current affiliation: %v", err)
		}

		currentAfterEnd, err := repo.GetMembersByOrganization(ctx, orgIDStr, true)
		if err != nil {
			t.Fatalf("failed to get current members after end: %v", err)
		}
		if len(currentAfterEnd) != 0 {
			t.Fatalf("expected 0 current members after end, got %d", len(currentAfterEnd))
		}

		// 7. Test sous-organisation : les membres d'une sous-organisation doivent apparaître dans l'organisation parente
		resSub, err := db.ExecContext(ctx, "INSERT INTO organizations (name, type, parent_id) VALUES (?, ?, ?)", "Cyberdyne R&D Lab", "DEPARTMENT", orgIDStr)
		if err != nil {
			t.Fatalf("failed to insert sub-org: %v", err)
		}
		subOrgRowID, err := resSub.LastInsertId()
		if err != nil {
			t.Fatalf("failed to get last insert id for sub-org: %v", err)
		}
		subOrgID := fmt.Sprintf("%d", subOrgRowID)

		subPerson, err := repo.Create(ctx, domain.Person{
			FirstName: "Miles",
			LastName:  "Dyson",
		})
		if err != nil {
			t.Fatalf("failed to create sub person: %v", err)
		}

		startSub := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
		if err := repo.AddAffiliation(ctx, domain.PersonAffiliation{
			PersonID:       subPerson.ID,
			OrganizationID: subOrgID,
			RoleOrTitle:    "Lead Scientist",
			StartDate:      &startSub,
			IsCurrent:      true,
		}); err != nil {
			t.Fatalf("failed to add sub-affiliation: %v", err)
		}

		// GetMembersByOrganization sur l'organisation PARENTE doit renvoyer Miles Dyson
		parentMembers, err := repo.GetMembersByOrganization(ctx, orgIDStr, true)
		if err != nil {
			t.Fatalf("failed to get parent members: %v", err)
		}
		if len(parentMembers) != 1 {
			t.Fatalf("expected 1 member from sub-org in parent, got %d", len(parentMembers))
		}
		if parentMembers[0].PersonID != subPerson.ID || parentMembers[0].OrganizationName != "Cyberdyne R&D Lab" {
			t.Errorf("unexpected member in parent org: %+v", parentMembers[0])
		}

		// 8. UpdateAffiliation & DeleteAffiliation
		subAffs, err := repo.GetAffiliationsByPerson(ctx, subPerson.ID)
		if err != nil || len(subAffs) != 1 {
			t.Fatalf("expected 1 affiliation for subPerson, got %d (err: %v)", len(subAffs), err)
		}
		updatedAff := subAffs[0]
		updatedAff.RoleOrTitle = "VP Engineering"
		updatedAff.ContextNotes = "Promoted"
		if err := repo.UpdateAffiliation(ctx, updatedAff); err != nil {
			t.Fatalf("failed to update affiliation: %v", err)
		}
		subAffsAfterUpdate, err := repo.GetAffiliationsByPerson(ctx, subPerson.ID)
		if err != nil || len(subAffsAfterUpdate) != 1 || subAffsAfterUpdate[0].RoleOrTitle != "VP Engineering" {
			t.Fatalf("unexpected affiliation after update: %+v, err: %v", subAffsAfterUpdate, err)
		}

		if err := repo.DeleteAffiliation(ctx, subPerson.ID, updatedAff.ID); err != nil {
			t.Fatalf("failed to delete affiliation: %v", err)
		}
		subAffsAfterDelete, err := repo.GetAffiliationsByPerson(ctx, subPerson.ID)
		if err != nil || len(subAffsAfterDelete) != 0 {
			t.Fatalf("expected 0 affiliations after delete, got %d (err: %v)", len(subAffsAfterDelete), err)
		}
		subPersonReloaded, err := repo.FindByID(ctx, subPerson.ID)
		if err != nil {
			t.Fatalf("failed to reload subPerson after delete: %v", err)
		}
		if subPersonReloaded.OrganizationID != "" || subPersonReloaded.OrganizationName != "" {
			t.Fatalf("expected empty organization after deleting current affiliation, got id=%q name=%q", subPersonReloaded.OrganizationID, subPersonReloaded.OrganizationName)
		}
	})
}
