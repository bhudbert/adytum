package domain

import (
	"context"
	"time"
)

type CourseChapter struct {
	ID             int64     `json:"id"`
	CourseID       int64     `json:"course_id"`
	ChapterEntryID int64     `json:"chapter_entry_id"`
	SectionTitle   string    `json:"section_title"`
	ChapterOrder   int       `json:"chapter_order"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CourseChapterItem struct {
	ChapterID    int64  `json:"chapter_id"`
	CourseID     int64  `json:"course_id"`
	Title        string `json:"title"`
	Slug         string `json:"slug"`
	Summary      string `json:"summary"`
	SectionTitle string `json:"section_title"`
	ChapterOrder int    `json:"chapter_order"`
	IsPublished  bool   `json:"is_published"`
}

type CourseSection struct {
	SectionTitle string              `json:"section_title"`
	Chapters     []CourseChapterItem `json:"chapters"`
}

type CourseHierarchy struct {
	Course      KnowledgeEntry      `json:"course"`
	Sections    []CourseSection     `json:"sections"`
	AllChapters []CourseChapterItem `json:"all_chapters"`
}

func (h *CourseHierarchy) GetNavigation(currentChapterID int64) *CourseNavigation {
	nav := &CourseNavigation{
		Course:   h.Course,
		Sections: h.Sections,
	}

	for i, ch := range h.AllChapters {
		if ch.ChapterID == currentChapterID {
			if i > 0 {
				prev := h.AllChapters[i-1]
				nav.PrevChapter = &prev
			}
			if i < len(h.AllChapters)-1 {
				next := h.AllChapters[i+1]
				nav.NextChapter = &next
			}
			break
		}
	}

	return nav
}

type CourseNavigation struct {
	Course         KnowledgeEntry      `json:"course"`
	CurrentChapter KnowledgeEntry      `json:"current_chapter"`
	PrevChapter    *CourseChapterItem  `json:"prev_chapter,omitempty"`
	NextChapter    *CourseChapterItem  `json:"next_chapter,omitempty"`
	Sections       []CourseSection     `json:"sections"`
}

type CourseRepository interface {
	AddChapter(ctx context.Context, courseID int64, chapterEntryID int64, sectionTitle string, chapterOrder int) error
	RemoveChapter(ctx context.Context, courseID int64, chapterEntryID int64) error
	UpdateChapterOrder(ctx context.Context, courseID int64, chapterEntryID int64, sectionTitle string, chapterOrder int) error
	ReorderChapters(ctx context.Context, courseID int64, chapterIDs []int64) error
	GetCourseHierarchy(ctx context.Context, courseID int64) (*CourseHierarchy, error)
	GetCourseForChapter(ctx context.Context, chapterID int64) (*KnowledgeEntry, error)
}
