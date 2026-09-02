package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"adytum/internal/core/knowledge/domain"
)

type RevisionSubjectRepository struct {
	db *sql.DB
}

func NewRevisionSubjectRepository(db *sql.DB) *RevisionSubjectRepository {
	return &RevisionSubjectRepository{db: db}
}

func (r *RevisionSubjectRepository) Create(ctx context.Context, subject domain.RevisionSubject) (domain.RevisionSubject, error) {
	if err := subject.Validate(); err != nil {
		return domain.RevisionSubject{}, fmt.Errorf("revision subject repo create: validation: %w", err)
	}

	query := `
		INSERT INTO revision_subjects (title, description, color, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRowContext(ctx, query,
		subject.Title,
		subject.Description,
		subject.Color,
	).Scan(&subject.ID, &subject.CreatedAt, &subject.UpdatedAt)

	if err != nil {
		return domain.RevisionSubject{}, fmt.Errorf("revision subject repo create: %w", err)
	}

	return subject, nil
}

func (r *RevisionSubjectRepository) FindByID(ctx context.Context, id int64) (domain.RevisionSubject, error) {
	query := `
		SELECT s.id, s.title, s.description, s.color, s.created_at, s.updated_at, s.deleted_at,
		       COUNT(c.id) FILTER (WHERE c.deleted_at IS NULL) as card_count
		FROM revision_subjects s
		LEFT JOIN revision_cards c ON s.id = c.subject_id
		WHERE s.id = $1 AND s.deleted_at IS NULL
		GROUP BY s.id
	`
	var subject domain.RevisionSubject
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&subject.ID,
		&subject.Title,
		&subject.Description,
		&subject.Color,
		&subject.CreatedAt,
		&subject.UpdatedAt,
		&subject.DeletedAt,
		&subject.CardCount,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.RevisionSubject{}, domain.ErrSubjectNotFound
		}
		return domain.RevisionSubject{}, fmt.Errorf("revision subject repo find by id: %w", err)
	}

	return subject, nil
}

func (r *RevisionSubjectRepository) Update(ctx context.Context, subject domain.RevisionSubject) (domain.RevisionSubject, error) {
	if err := subject.Validate(); err != nil {
		return domain.RevisionSubject{}, fmt.Errorf("revision subject repo update: validation: %w", err)
	}

	query := `
		UPDATE revision_subjects
		SET title = $1, description = $2, color = $3, updated_at = NOW()
		WHERE id = $4 AND deleted_at IS NULL
		RETURNING updated_at
	`
	err := r.db.QueryRowContext(ctx, query,
		subject.Title,
		subject.Description,
		subject.Color,
		subject.ID,
	).Scan(&subject.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.RevisionSubject{}, domain.ErrSubjectNotFound
		}
		return domain.RevisionSubject{}, fmt.Errorf("revision subject repo update: %w", err)
	}

	return subject, nil
}

func (r *RevisionSubjectRepository) Delete(ctx context.Context, id int64) error {
	query := `
		UPDATE revision_subjects
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("revision subject repo delete: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("revision subject repo delete rows affected: %w", err)
	}
	if rows == 0 {
		return domain.ErrSubjectNotFound
	}
	return nil
}

func (r *RevisionSubjectRepository) List(ctx context.Context) ([]domain.RevisionSubject, error) {
	query := `
		SELECT s.id, s.title, s.description, s.color, s.created_at, s.updated_at, s.deleted_at,
		       COUNT(c.id) FILTER (WHERE c.deleted_at IS NULL) as card_count
		FROM revision_subjects s
		LEFT JOIN revision_cards c ON s.id = c.subject_id
		WHERE s.deleted_at IS NULL
		GROUP BY s.id
		ORDER BY s.created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("revision subject repo list: %w", err)
	}
	defer rows.Close()

	var subjects []domain.RevisionSubject
	for rows.Next() {
		var s domain.RevisionSubject
		if err := rows.Scan(
			&s.ID,
			&s.Title,
			&s.Description,
			&s.Color,
			&s.CreatedAt,
			&s.UpdatedAt,
			&s.DeletedAt,
			&s.CardCount,
		); err != nil {
			return nil, fmt.Errorf("revision subject repo list scan: %w", err)
		}
		subjects = append(subjects, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("revision subject repo list rows: %w", err)
	}

	return subjects, nil
}
