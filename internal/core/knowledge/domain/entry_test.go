package domain_test

import (
	"testing"

	"adytum/internal/core/knowledge/domain"
)

func TestKnowledgeEntry_SlugAndValidation(t *testing.T) {
	entry := &domain.KnowledgeEntry{
		Title:     "Masterclass Synthèse & Oscillateurs : Partie 1",
		EntryType: domain.EntryTypeCourse,
	}

	if err := entry.Validate(); err != nil {
		t.Fatalf("Validate() failed: %v", err)
	}

	expectedSlug := "masterclass-synthese-oscillateurs-partie-1"
	if entry.Slug != expectedSlug {
		t.Errorf("expected slug %q, got %q", expectedSlug, entry.Slug)
	}

	// Test publication
	if entry.IsPublished {
		t.Errorf("expected default unpublished")
	}
	entry.Publish()
	if !entry.IsPublished {
		t.Errorf("expected published")
	}
	entry.Unpublish()
	if entry.IsPublished {
		t.Errorf("expected unpublished")
	}
}

func TestCourseHierarchy_Navigation(t *testing.T) {
	hierarchy := &domain.CourseHierarchy{
		Course: domain.KnowledgeEntry{ID: 1, Title: "Cours Synthèse"},
		AllChapters: []domain.CourseChapterItem{
			{ChapterID: 10, Title: "Chapitre 1", ChapterOrder: 1},
			{ChapterID: 11, Title: "Chapitre 2", ChapterOrder: 2},
			{ChapterID: 12, Title: "Chapitre 3", ChapterOrder: 3},
		},
	}

	// Nav for Chapter 2
	nav := hierarchy.GetNavigation(11)
	if nav.PrevChapter == nil || nav.PrevChapter.ChapterID != 10 {
		t.Errorf("expected prev chapter 10, got %+v", nav.PrevChapter)
	}
	if nav.NextChapter == nil || nav.NextChapter.ChapterID != 12 {
		t.Errorf("expected next chapter 12, got %+v", nav.NextChapter)
	}

	// Nav for Chapter 1 (first)
	navFirst := hierarchy.GetNavigation(10)
	if navFirst.PrevChapter != nil {
		t.Errorf("expected nil prev chapter for first chapter, got %+v", navFirst.PrevChapter)
	}
	if navFirst.NextChapter == nil || navFirst.NextChapter.ChapterID != 11 {
		t.Errorf("expected next chapter 11, got %+v", navFirst.NextChapter)
	}

	// Nav for Chapter 3 (last)
	navLast := hierarchy.GetNavigation(12)
	if navLast.PrevChapter == nil || navLast.PrevChapter.ChapterID != 11 {
		t.Errorf("expected prev chapter 11, got %+v", navLast.PrevChapter)
	}
	if navLast.NextChapter != nil {
		t.Errorf("expected nil next chapter for last chapter, got %+v", navLast.NextChapter)
	}
}
