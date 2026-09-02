package sqlite_test

import (
	"context"
	"testing"

	knowledgesqlite "adytum/internal/core/knowledge/adapters/out/sqlite"
	"adytum/internal/core/knowledge/domain"
	"adytum/internal/shared/sqlite"
)

func TestKnowledgeRepositories_SQLite(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	defer db.Close()

	_, err = db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS metadata_categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			description TEXT,
			applicable_entity_types TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS metadata_types (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			description TEXT,
			applicable_entity_types TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS persons (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			first_name TEXT, last_name TEXT
		);
		CREATE TABLE IF NOT EXISTS projects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT
		);
		CREATE TABLE IF NOT EXISTS tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT
		);
		INSERT INTO metadata_categories (id, name, applicable_entity_types) VALUES (1, 'Synthesizer', 'knowledge_entry');
		INSERT INTO metadata_types (id, name, applicable_entity_types) VALUES (1, 'Documentation', 'knowledge');
	`)
	if err != nil {
		t.Fatalf("ensure metadata_categories/types: %v", err)
	}

	if err := knowledgesqlite.EnsureKnowledgeSchema(ctx, db); err != nil {
		t.Fatalf("ensure knowledge schema: %v", err)
	}

	entryRepo := knowledgesqlite.NewKnowledgeEntryRepository(db)
	courseRepo := knowledgesqlite.NewCourseRepository(db)
	fieldRepo := knowledgesqlite.NewCategoryFieldDefinitionRepository(db)
	propRepo := knowledgesqlite.NewEntryPropertyValueRepository(db)
	linkRepo := knowledgesqlite.NewKnowledgeLinkRepository(db)

	// 1. Create Course Entry
	course := &domain.KnowledgeEntry{
		Title:           "Formation Synthèse",
		CategoryID:      1,
		TypeID:          1,
		Slug:            "formation-synthese",
		Summary:         "Apprendre la synthèse sonore",
		ContentMarkdown: "# Introduction au cours\n\nBienvenue !",
		EntryType:       domain.EntryTypeCourse,
		IsPublished:     true,
	}
	if err := entryRepo.Create(ctx, course); err != nil {
		t.Fatalf("create course: %v", err)
	}
	if course.ID <= 0 {
		t.Fatalf("expected course ID > 0, got %d", course.ID)
	}

	retrieved, err := entryRepo.GetByID(ctx, course.ID)
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if retrieved.TypeID != 1 || retrieved.TypeName != "Documentation" {
		t.Errorf("expected TypeID 1 and TypeName 'Documentation', got %d / '%s'", retrieved.TypeID, retrieved.TypeName)
	}

	// 2. Create Chapter Entry
	chap := &domain.KnowledgeEntry{
		Title:           "Les Oscillateurs",
		Slug:            "les-oscillateurs",
		Summary:         "Les VCO",
		ContentMarkdown: "## Formes d'onde",
		EntryType:       domain.EntryTypeChapter,
		IsPublished:     true,
	}
	if err := entryRepo.Create(ctx, chap); err != nil {
		t.Fatalf("create chapter: %v", err)
	}

	// 3. Add Chapter to Course
	if err := courseRepo.AddChapter(ctx, course.ID, chap.ID, "Section 1", 1); err != nil {
		t.Fatalf("add chapter to course: %v", err)
	}

	hierarchy, err := courseRepo.GetCourseHierarchy(ctx, course.ID)
	if err != nil {
		t.Fatalf("get course hierarchy: %v", err)
	}
	if len(hierarchy.AllChapters) != 1 {
		t.Fatalf("expected 1 chapter in hierarchy, got %d", len(hierarchy.AllChapters))
	}
	if len(hierarchy.Sections) != 1 {
		t.Fatalf("expected 1 section in hierarchy, got %d", len(hierarchy.Sections))
	}

	// 4. Save Field Def and Property Value
	fieldDef := &domain.CategoryFieldDefinition{
		CategoryID:   1,
		Key:          "circuit_type",
		Label:        "Type de Circuit",
		DataType:     domain.DataTypeString,
		Required:     false,
		DisplayOrder: 1,
	}
	if err := fieldRepo.Save(ctx, fieldDef); err != nil {
		t.Fatalf("save field def: %v", err)
	}

	prop := &domain.EntryPropertyValue{
		EntryID:           course.ID,
		FieldDefinitionID: fieldDef.ID,
		Key:               "circuit_type",
		Value:             "Analogique",
	}
	if err := propRepo.Save(ctx, prop); err != nil {
		t.Fatalf("save property value: %v", err)
	}

	props, err := propRepo.ListByEntryID(ctx, course.ID)
	if err != nil || len(props) != 1 {
		t.Fatalf("expected 1 property value, got %d, err: %v", len(props), err)
	}

	// 5. Knowledge Link
	link := &domain.KnowledgeLink{
		SourceID:     course.ID,
		TargetType:   domain.TargetTypeKnowledgeEntry,
		TargetID:     chap.ID,
		RelationType: "contains",
		Notes:        "Lien chapitre",
	}
	if err := linkRepo.Create(ctx, link); err != nil {
		t.Fatalf("create link: %v", err)
	}

	links, err := linkRepo.ListBySourceID(ctx, course.ID)
	if err != nil || len(links) != 1 {
		t.Fatalf("expected 1 link, got %d, err: %v", len(links), err)
	}

	// 6. Revision Subject & Card Repositories
	subjectRepo := knowledgesqlite.NewRevisionSubjectRepository(db)
	subj, err := subjectRepo.Create(ctx, domain.RevisionSubject{
		Title:       "Architecture Logicielle",
		Description: "Principes SOLID",
		Color:       "#4f46e5",
	})
	if err != nil {
		t.Fatalf("create revision subject: %v", err)
	}
	if subj.ID <= 0 {
		t.Fatalf("expected positive subject id, got %d", subj.ID)
	}

	revisionRepo := knowledgesqlite.NewRevisionCardRepository(db)
	card := domain.RevisionCard{
		SubjectID:    subj.ID,
		Title:        "Principe Ouvert/Fermé (OCP)",
		Format:       domain.CardFormatThreeSteps,
		Step1Content: "Indice: Extension vs Modification",
		Step2Content: "Une classe doit être ouverte à l'extension mais fermée à la modification.",
	}

	createdCard, err := revisionRepo.Create(ctx, card)
	if err != nil {
		t.Fatalf("create revision card: %v", err)
	}
	if createdCard.ID <= 0 {
		t.Fatalf("expected positive card id, got %d", createdCard.ID)
	}

	fetchedCard, err := revisionRepo.FindByID(ctx, createdCard.ID)
	if err != nil {
		t.Fatalf("find revision card: %v", err)
	}
	if fetchedCard.Title != card.Title || fetchedCard.Format != domain.CardFormatThreeSteps {
		t.Fatalf("mismatched fetched card: %+v", fetchedCard)
	}

	fetchedCard.Title = "Principe OCP (Modifié)"
	updatedCard, err := revisionRepo.Update(ctx, fetchedCard)
	if err != nil {
		t.Fatalf("update revision card: %v", err)
	}
	if updatedCard.Title != "Principe OCP (Modifié)" {
		t.Fatalf("expected updated title, got %s", updatedCard.Title)
	}

	cardsList, err := revisionRepo.ListBySubject(ctx, subj.ID)
	if err != nil || len(cardsList) != 1 {
		t.Fatalf("expected 1 card in list, got %d, err: %v", len(cardsList), err)
	}

	deck, err := revisionRepo.ListForRevision(ctx, subj.ID)
	if err != nil || len(deck) != 1 {
		t.Fatalf("expected 1 card in deck, got %d, err: %v", len(deck), err)
	}

	// Check subject card_count
	subjectsList, err := subjectRepo.List(ctx)
	if err != nil || len(subjectsList) != 1 || subjectsList[0].CardCount != 1 {
		t.Fatalf("expected 1 subject with card_count 1, got %+v", subjectsList)
	}

	if err := revisionRepo.Delete(ctx, createdCard.ID); err != nil {
		t.Fatalf("delete revision card: %v", err)
	}

	_, err = revisionRepo.FindByID(ctx, createdCard.ID)
	if err == nil {
		t.Fatalf("expected error finding deleted revision card, got nil")
	}

	if err := subjectRepo.Delete(ctx, subj.ID); err != nil {
		t.Fatalf("delete revision subject: %v", err)
	}
	_, err = subjectRepo.FindByID(ctx, subj.ID)
	if err == nil {
		t.Fatalf("expected error finding deleted revision subject, got nil")
	}
}
