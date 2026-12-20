package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"adytum/internal/core/notes/domain"
)

type RevisionCardRepository struct {
	db *sql.DB
}

func NewRevisionCardRepository(db *sql.DB) *RevisionCardRepository {
	return &RevisionCardRepository{db: db}
}

func (r *RevisionCardRepository) Create(ctx context.Context, card domain.RevisionCard) (domain.RevisionCard, error) {
	if err := card.Validate(); err != nil {
		return domain.RevisionCard{}, fmt.Errorf("revision card repo create: validation: %w", err)
	}

	query := `
		INSERT INTO revision_cards (subject_id, book_id, title, format, step1_content, step2_content, created_at, updated_at)
		VALUES (NULLIF($1, 0), $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRowContext(ctx, query,
		card.SubjectID,
		card.BookID,
		card.Title,
		string(card.Format),
		card.Step1Content,
		card.Step2Content,
	).Scan(&card.ID, &card.CreatedAt, &card.UpdatedAt)

	if err != nil {
		return domain.RevisionCard{}, fmt.Errorf("revision card repo create: %w", err)
	}

	return card, nil
}

func (r *RevisionCardRepository) FindByID(ctx context.Context, id int64) (domain.RevisionCard, error) {
	query := `
		SELECT r.id, COALESCE(r.subject_id, 0), COALESCE(s.title, ''), r.book_id, COALESCE(b.title, ''), r.title, r.format, r.step1_content, r.step2_content,
		       r.created_at, r.updated_at, r.deleted_at
		FROM revision_cards r
		LEFT JOIN revision_subjects s ON r.subject_id = s.id
		LEFT JOIN knowledge_entries b ON r.book_id = b.id
		WHERE r.id = $1 AND r.deleted_at IS NULL
	`
	var card domain.RevisionCard
	var formatStr string

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&card.ID,
		&card.SubjectID,
		&card.SubjectTitle,
		&card.BookID,
		&card.BookTitle,
		&card.Title,
		&formatStr,
		&card.Step1Content,
		&card.Step2Content,
		&card.CreatedAt,
		&card.UpdatedAt,
		&card.DeletedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.RevisionCard{}, domain.ErrCardNotFound
		}
		return domain.RevisionCard{}, fmt.Errorf("revision card repo find by id: %w", err)
	}

	card.Format = domain.CardFormat(formatStr)
	return card, nil
}

func (r *RevisionCardRepository) Update(ctx context.Context, card domain.RevisionCard) (domain.RevisionCard, error) {
	if err := card.Validate(); err != nil {
		return domain.RevisionCard{}, fmt.Errorf("revision card repo update: validation: %w", err)
	}

	query := `
		UPDATE revision_cards
		SET subject_id = NULLIF($1, 0), book_id = $2, title = $3, format = $4, step1_content = $5, step2_content = $6, updated_at = NOW()
		WHERE id = $7 AND deleted_at IS NULL
		RETURNING updated_at
	`
	err := r.db.QueryRowContext(ctx, query,
		card.SubjectID,
		card.BookID,
		card.Title,
		string(card.Format),
		card.Step1Content,
		card.Step2Content,
		card.ID,
	).Scan(&card.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.RevisionCard{}, domain.ErrCardNotFound
		}
		return domain.RevisionCard{}, fmt.Errorf("revision card repo update: %w", err)
	}

	return card, nil
}

func (r *RevisionCardRepository) Delete(ctx context.Context, id int64) error {
	query := `
		UPDATE revision_cards
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("revision card repo delete: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("revision card repo delete rows affected: %w", err)
	}
	if rows == 0 {
		return domain.ErrCardNotFound
	}
	return nil
}

func (r *RevisionCardRepository) ListBySubject(ctx context.Context, subjectID int64) ([]domain.RevisionCard, error) {
	query := `
		SELECT r.id, r.subject_id, COALESCE(s.title, ''), r.title, r.format, r.step1_content, r.step2_content,
		       r.created_at, r.updated_at, r.deleted_at
		FROM revision_cards r
		LEFT JOIN revision_subjects s ON r.subject_id = s.id
		WHERE r.deleted_at IS NULL AND r.subject_id = $1
		ORDER BY r.created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, subjectID)
	if err != nil {
		return nil, fmt.Errorf("revision card repo list by subject: %w", err)
	}
	defer rows.Close()

	var cards []domain.RevisionCard
	for rows.Next() {
		var card domain.RevisionCard
		var formatStr string
		if err := rows.Scan(
			&card.ID,
			&card.SubjectID,
			&card.SubjectTitle,
			&card.Title,
			&formatStr,
			&card.Step1Content,
			&card.Step2Content,
			&card.CreatedAt,
			&card.UpdatedAt,
			&card.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("revision card repo list by subject scan: %w", err)
		}
		card.Format = domain.CardFormat(formatStr)
		cards = append(cards, card)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("revision card repo list by subject rows: %w", err)
	}

	return cards, nil
}

func (r *RevisionCardRepository) ListForRevision(ctx context.Context, subjectID int64) ([]domain.RevisionCard, error) {
	query := `
		SELECT r.id, r.subject_id, COALESCE(s.title, ''), r.title, r.format, r.step1_content, r.step2_content,
		       r.created_at, r.updated_at, r.deleted_at
		FROM revision_cards r
		LEFT JOIN revision_subjects s ON r.subject_id = s.id
		WHERE r.deleted_at IS NULL AND r.subject_id = $1
		ORDER BY r.id ASC
	`
	rows, err := r.db.QueryContext(ctx, query, subjectID)
	if err != nil {
		return nil, fmt.Errorf("revision card repo list for revision: %w", err)
	}
	defer rows.Close()

	var cards []domain.RevisionCard
	for rows.Next() {
		var card domain.RevisionCard
		var formatStr string
		if err := rows.Scan(
			&card.ID,
			&card.SubjectID,
			&card.SubjectTitle,
			&card.Title,
			&formatStr,
			&card.Step1Content,
			&card.Step2Content,
			&card.CreatedAt,
			&card.UpdatedAt,
			&card.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("revision card repo list for revision scan: %w", err)
		}
		card.Format = domain.CardFormat(formatStr)
		cards = append(cards, card)
	}

	return cards, nil
}

func (r *RevisionCardRepository) ListByBook(ctx context.Context, bookID string) ([]domain.RevisionCard, error) {
	query := `
		SELECT r.id, COALESCE(r.subject_id, 0), COALESCE(s.title, ''), r.book_id, COALESCE(b.title, ''), r.title, r.format, r.step1_content, r.step2_content,
		       r.created_at, r.updated_at, r.deleted_at
		FROM revision_cards r
		LEFT JOIN revision_subjects s ON r.subject_id = s.id
		LEFT JOIN knowledge_entries b ON r.book_id = b.id
		WHERE r.deleted_at IS NULL AND r.book_id = $1
		ORDER BY r.created_at DESC
	`
	return r.scanBookCards(ctx, query, bookID)
}

func (r *RevisionCardRepository) ListForRevisionByBook(ctx context.Context, bookID string) ([]domain.RevisionCard, error) {
	query := `
		SELECT r.id, COALESCE(r.subject_id, 0), COALESCE(s.title, ''), r.book_id, COALESCE(b.title, ''), r.title, r.format, r.step1_content, r.step2_content,
		       r.created_at, r.updated_at, r.deleted_at
		FROM revision_cards r
		LEFT JOIN revision_subjects s ON r.subject_id = s.id
		LEFT JOIN knowledge_entries b ON r.book_id = b.id
		WHERE r.deleted_at IS NULL AND r.book_id = $1
		ORDER BY r.id ASC
	`
	return r.scanBookCards(ctx, query, bookID)
}

func (r *RevisionCardRepository) scanBookCards(ctx context.Context, query, bookID string) ([]domain.RevisionCard, error) {
	rows, err := r.db.QueryContext(ctx, query, bookID)
	if err != nil {
		return nil, fmt.Errorf("revision card repo list by book: %w", err)
	}
	defer rows.Close()

	var cards []domain.RevisionCard
	for rows.Next() {
		var card domain.RevisionCard
		var formatStr string
		if err := rows.Scan(
			&card.ID,
			&card.SubjectID,
			&card.SubjectTitle,
			&card.BookID,
			&card.BookTitle,
			&card.Title,
			&formatStr,
			&card.Step1Content,
			&card.Step2Content,
			&card.CreatedAt,
			&card.UpdatedAt,
			&card.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("revision card repo list by book scan: %w", err)
		}
		card.Format = domain.CardFormat(formatStr)
		cards = append(cards, card)
	}
	return cards, rows.Err()
}

func (r *RevisionCardRepository) CountByBook(ctx context.Context, bookID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM revision_cards WHERE deleted_at IS NULL AND book_id = $1`, bookID).Scan(&count)
	return count, err
}
