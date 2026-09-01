package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"adytum/internal/core/knowledge/domain"
	"adytum/internal/shared/sqlite"
)

type CourseRepository struct {
	db *sql.DB
}

func NewCourseRepository(db *sql.DB) *CourseRepository {
	return &CourseRepository{db: db}
}

func (r *CourseRepository) AddChapter(ctx context.Context, courseID int64, chapterEntryID int64, sectionTitle string, chapterOrder int) error {
	sectionTitle = strings.TrimSpace(sectionTitle)
	if sectionTitle == "" {
		sectionTitle = "Général"
	}

	if chapterOrder <= 0 {
		var maxOrder sql.NullInt64
		_ = r.db.QueryRowContext(ctx, `SELECT MAX(chapter_order) FROM course_structures WHERE course_id = ?`, courseID).Scan(&maxOrder)
		if maxOrder.Valid {
			chapterOrder = int(maxOrder.Int64) + 1
		} else {
			chapterOrder = 1
		}
	}

	const query = `
		INSERT INTO course_structures (course_id, chapter_entry_id, section_title, chapter_order, created_at, updated_at)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (course_id, chapter_entry_id) DO UPDATE
		SET section_title = excluded.section_title,
		    chapter_order = excluded.chapter_order,
		    updated_at = CURRENT_TIMESTAMP;
	`
	_, err := r.db.ExecContext(ctx, query, courseID, chapterEntryID, sectionTitle, chapterOrder)
	if err != nil {
		return fmt.Errorf("repo course add chapter sqlite: %w", err)
	}
	return nil
}

func (r *CourseRepository) RemoveChapter(ctx context.Context, courseID int64, chapterEntryID int64) error {
	const query = `DELETE FROM course_structures WHERE course_id = ? AND chapter_entry_id = ?;`
	res, err := r.db.ExecContext(ctx, query, courseID, chapterEntryID)
	if err != nil {
		return fmt.Errorf("repo course remove chapter sqlite: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo course remove chapter rows sqlite: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("repo course remove chapter sqlite: not found: %w", sql.ErrNoRows)
	}
	return nil
}

func (r *CourseRepository) UpdateChapterOrder(ctx context.Context, courseID int64, chapterEntryID int64, sectionTitle string, chapterOrder int) error {
	const query = `
		UPDATE course_structures
		SET section_title = ?, chapter_order = ?, updated_at = CURRENT_TIMESTAMP
		WHERE course_id = ? AND chapter_entry_id = ?;
	`
	_, err := r.db.ExecContext(ctx, query, strings.TrimSpace(sectionTitle), chapterOrder, courseID, chapterEntryID)
	if err != nil {
		return fmt.Errorf("repo course update chapter order sqlite: %w", err)
	}
	return nil
}

func (r *CourseRepository) ReorderChapters(ctx context.Context, courseID int64, chapterIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("repo course reorder sqlite: begin tx: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `UPDATE course_structures SET chapter_order = ?, updated_at = CURRENT_TIMESTAMP WHERE course_id = ? AND chapter_entry_id = ?`)
	if err != nil {
		return fmt.Errorf("repo course reorder sqlite: prepare stmt: %w", err)
	}
	defer stmt.Close()

	for idx, id := range chapterIDs {
		if _, err := stmt.ExecContext(ctx, idx+1, courseID, id); err != nil {
			return fmt.Errorf("repo course reorder sqlite: exec update chapter %d: %w", id, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("repo course reorder sqlite: commit: %w", err)
	}
	return nil
}

func (r *CourseRepository) GetCourseHierarchy(ctx context.Context, courseID int64) (*domain.CourseHierarchy, error) {
	const courseQuery = `
		SELECT e.id, e.title, COALESCE(e.category_id, 0), COALESCE(e.type_id, 0), COALESCE(e.slug, ''), e.summary,
		       COALESCE(e.content_markdown, ''), COALESCE(e.entry_type, 'COURSE'),
		       COALESCE(e.is_published, 0), e.created_at, e.updated_at,
		       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
		FROM knowledge_entries e
		LEFT JOIN metadata_categories c ON c.id = e.category_id
		LEFT JOIN metadata_types t ON t.id = e.type_id
		WHERE e.id = ?;
	`
	course := domain.KnowledgeEntry{}
	var entryType string
	var isPubInt int
	var createdAt, updatedAt any

	err := r.db.QueryRowContext(ctx, courseQuery, courseID).Scan(
		&course.ID,
		&course.Title,
		&course.CategoryID,
		&course.TypeID,
		&course.Slug,
		&course.Summary,
		&course.ContentMarkdown,
		&entryType,
		&isPubInt,
		&createdAt,
		&updatedAt,
		&course.CategoryName,
		&course.TypeName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("repo course hierarchy sqlite: course get: %w", err)
	}
	course.EntryType = domain.EntryType(entryType)
	course.IsPublished = isPubInt == 1
	course.CreatedAt = sqlite.ParseTime(createdAt)
	course.UpdatedAt = sqlite.ParseTime(updatedAt)

	const chaptersQuery = `
		SELECT cs.chapter_entry_id, cs.course_id, e.title, COALESCE(e.slug, ''),
		       e.summary, cs.section_title, cs.chapter_order, COALESCE(e.is_published, 0)
		FROM course_structures cs
		INNER JOIN knowledge_entries e ON e.id = cs.chapter_entry_id
		WHERE cs.course_id = ?
		ORDER BY cs.chapter_order ASC, cs.id ASC;
	`
	rows, err := r.db.QueryContext(ctx, chaptersQuery, courseID)
	if err != nil {
		return nil, fmt.Errorf("repo course hierarchy sqlite: chapters list: %w", err)
	}
	defer rows.Close()

	var allChapters []domain.CourseChapterItem
	sectionMap := make(map[string][]domain.CourseChapterItem)
	var sectionOrder []string

	for rows.Next() {
		var item domain.CourseChapterItem
		var isPubChapterInt int

		if err := rows.Scan(
			&item.ChapterID,
			&item.CourseID,
			&item.Title,
			&item.Slug,
			&item.Summary,
			&item.SectionTitle,
			&item.ChapterOrder,
			&isPubChapterInt,
		); err != nil {
			return nil, fmt.Errorf("repo course hierarchy sqlite: scan chapter: %w", err)
		}

		item.IsPublished = isPubChapterInt == 1
		sec := strings.TrimSpace(item.SectionTitle)
		if sec == "" {
			sec = "Général"
		}
		item.SectionTitle = sec

		if _, exists := sectionMap[sec]; !exists {
			sectionOrder = append(sectionOrder, sec)
		}
		sectionMap[sec] = append(sectionMap[sec], item)
		allChapters = append(allChapters, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo course hierarchy sqlite: rows: %w", err)
	}

	var sections []domain.CourseSection
	for _, secTitle := range sectionOrder {
		sections = append(sections, domain.CourseSection{
			SectionTitle: secTitle,
			Chapters:     sectionMap[secTitle],
		})
	}

	return &domain.CourseHierarchy{
		Course:      course,
		Sections:    sections,
		AllChapters: allChapters,
	}, nil
}

func (r *CourseRepository) GetCourseForChapter(ctx context.Context, chapterID int64) (*domain.KnowledgeEntry, error) {
	const query = `
		SELECT e.id, e.title, COALESCE(e.category_id, 0), COALESCE(e.type_id, 0), COALESCE(e.slug, ''), e.summary,
		       COALESCE(e.content_markdown, ''), COALESCE(e.entry_type, 'COURSE'),
		       COALESCE(e.is_published, 0), e.created_at, e.updated_at,
		       COALESCE(c.name, '') AS category_name, COALESCE(t.name, '') AS type_name
		FROM course_structures cs
		INNER JOIN knowledge_entries e ON e.id = cs.course_id
		LEFT JOIN metadata_categories c ON c.id = e.category_id
		LEFT JOIN metadata_types t ON t.id = e.type_id
		WHERE cs.chapter_entry_id = ?
		LIMIT 1;
	`
	course := &domain.KnowledgeEntry{}
	var entryType string
	var isPubInt int
	var createdAt, updatedAt any

	err := r.db.QueryRowContext(ctx, query, chapterID).Scan(
		&course.ID,
		&course.Title,
		&course.CategoryID,
		&course.TypeID,
		&course.Slug,
		&course.Summary,
		&course.ContentMarkdown,
		&entryType,
		&isPubInt,
		&createdAt,
		&updatedAt,
		&course.CategoryName,
		&course.TypeName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("repo get course for chapter sqlite: %w", err)
	}
	course.EntryType = domain.EntryType(entryType)
	course.IsPublished = isPubInt == 1
	course.CreatedAt = sqlite.ParseTime(createdAt)
	course.UpdatedAt = sqlite.ParseTime(updatedAt)
	return course, nil
}
