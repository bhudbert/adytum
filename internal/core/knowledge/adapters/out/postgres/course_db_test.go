package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestCourseRepository_CRUD(t *testing.T) {
	now := time.Now()

	t.Run("AddChapter", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		repo := NewCourseRepository(db)

		mock.ExpectExec("INSERT INTO course_structures").
			WithArgs(int64(1), int64(10), "Section 1", 1).
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := repo.AddChapter(context.Background(), 1, 10, "Section 1", 1); err != nil {
			t.Fatalf("AddChapter failed: %v", err)
		}
	})

	t.Run("GetCourseHierarchy", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		repo := NewCourseRepository(db)

		// Mock course get
		mock.ExpectQuery("SELECT e.id, e.title, COALESCE.*FROM knowledge_entries e.*WHERE e.id = \\$1").
			WithArgs(int64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "title", "category_id", "type_id", "slug", "summary", "content_markdown", "entry_type", "is_published", "created_at", "updated_at", "category_name", "type_name"}).
				AddRow(1, "Masterclass Diva", 1, 2, "masterclass-diva", "Summary", "# Intro", "COURSE", true, now, now, "Synths", "Type Course"))

		// Mock chapters list
		mock.ExpectQuery("SELECT cs.chapter_entry_id, cs.course_id, e.title, COALESCE.*FROM course_structures cs.*WHERE cs.course_id = \\$1").
			WithArgs(int64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"chapter_entry_id", "course_id", "title", "slug", "summary", "section_title", "chapter_order", "is_published"}).
				AddRow(10, 1, "Oscillateurs", "oscillateurs", "Summary ch1", "Section 1", 1, true).
				AddRow(11, 1, "Filtres", "filtres", "Summary ch2", "Section 2", 2, true))

		hierarchy, err := repo.GetCourseHierarchy(context.Background(), 1)
		if err != nil {
			t.Fatalf("GetCourseHierarchy failed: %v", err)
		}
		if hierarchy.Course.Title != "Masterclass Diva" {
			t.Errorf("unexpected course title: %s", hierarchy.Course.Title)
		}
		if len(hierarchy.Sections) != 2 || len(hierarchy.AllChapters) != 2 {
			t.Errorf("unexpected sections/chapters count: sections=%d, chapters=%d", len(hierarchy.Sections), len(hierarchy.AllChapters))
		}
	})

	t.Run("ReorderChapters", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		repo := NewCourseRepository(db)

		mock.ExpectBegin()
		mock.ExpectPrepare("UPDATE course_structures SET chapter_order = \\$1, updated_at = NOW\\(\\) WHERE course_id = \\$2 AND chapter_entry_id = \\$3")
		mock.ExpectExec("UPDATE course_structures").WithArgs(1, int64(1), int64(11)).WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec("UPDATE course_structures").WithArgs(2, int64(1), int64(10)).WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		if err := repo.ReorderChapters(context.Background(), 1, []int64{11, 10}); err != nil {
			t.Fatalf("ReorderChapters failed: %v", err)
		}
	})

	t.Run("RemoveChapter", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()

		repo := NewCourseRepository(db)

		mock.ExpectExec("DELETE FROM course_structures WHERE course_id = \\$1 AND chapter_entry_id = \\$2").
			WithArgs(int64(1), int64(10)).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := repo.RemoveChapter(context.Background(), 1, 10); err != nil {
			t.Fatalf("RemoveChapter failed: %v", err)
		}
	})
}
