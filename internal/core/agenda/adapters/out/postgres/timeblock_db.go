package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"adytum/internal/core/agenda/domain"
)

func EnsureTimeBlockSchema(ctx context.Context, db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS time_blocks (
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		start_time TIMESTAMP NOT NULL,
		end_time TIMESTAMP NOT NULL,
		is_all_day BOOLEAN NOT NULL DEFAULT FALSE,
		is_completed BOOLEAN NOT NULL DEFAULT FALSE,
		project_id INT REFERENCES projects(id) ON DELETE SET NULL,
		created_at TIMESTAMP NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMP NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS time_block_persons (
		time_block_id INT NOT NULL REFERENCES time_blocks(id) ON DELETE CASCADE,
		person_id INT NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
		PRIMARY KEY (time_block_id, person_id)
	);

	ALTER TABLE time_blocks ADD COLUMN IF NOT EXISTS is_all_day BOOLEAN NOT NULL DEFAULT FALSE;
	ALTER TABLE time_blocks ADD COLUMN IF NOT EXISTS is_completed BOOLEAN NOT NULL DEFAULT FALSE;
	`
	_, err := db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("create time_blocks table: %w", err)
	}
	return nil
}

type TimeBlockRepository struct {
	db *sql.DB
}

func NewTimeBlockRepository(db *sql.DB) *TimeBlockRepository {
	return &TimeBlockRepository{db: db}
}

func (r *TimeBlockRepository) Create(ctx context.Context, tb *domain.TimeBlock) error {
	query := `
		INSERT INTO time_blocks (title, description, start_time, end_time, is_all_day, is_completed, project_id, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, 0), NOW(), NOW()) 
		RETURNING id
	`
	err := r.db.QueryRowContext(ctx, query, tb.Title, tb.Description, tb.StartTime, tb.EndTime, tb.IsAllDay, tb.IsCompleted, tb.ProjectID).Scan(&tb.ID)
	if err != nil {
		return fmt.Errorf("repo time_blocks create: %w", err)
	}

	for _, pid := range tb.PersonIDs {
		_, err := r.db.ExecContext(ctx, `INSERT INTO time_block_persons (time_block_id, person_id) VALUES ($1, $2)`, tb.ID, pid)
		if err != nil {
			return fmt.Errorf("repo time_blocks create person_assoc: %w", err)
		}
	}
	return nil
}

func (r *TimeBlockRepository) GetByID(ctx context.Context, id int64) (*domain.TimeBlock, error) {
	query := `
		SELECT tb.id, tb.title, tb.description, tb.start_time, tb.end_time, tb.is_all_day, tb.is_completed, COALESCE(tb.project_id, 0), tb.created_at, tb.updated_at,
		COALESCE((SELECT json_agg(person_id) FROM time_block_persons WHERE time_block_id = tb.id), '[]')
		FROM time_blocks tb
		WHERE tb.id = $1
	`
	tb := &domain.TimeBlock{}
	var personsJSON []byte
	err := r.db.QueryRowContext(ctx, query, id).Scan(&tb.ID, &tb.Title, &tb.Description, &tb.StartTime, &tb.EndTime, &tb.IsAllDay, &tb.IsCompleted, &tb.ProjectID, &tb.CreatedAt, &tb.UpdatedAt, &personsJSON)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repo time_blocks get: not found")
		}
		return nil, fmt.Errorf("repo time_blocks get: %w", err)
	}
	importJson(personsJSON, &tb.PersonIDs)
	return tb, nil
}

func (r *TimeBlockRepository) List(ctx context.Context) ([]domain.TimeBlock, error) {
	query := `
		SELECT tb.id, tb.title, tb.description, tb.start_time, tb.end_time, tb.is_all_day, tb.is_completed, COALESCE(tb.project_id, 0), tb.created_at, tb.updated_at,
		COALESCE((SELECT json_agg(person_id) FROM time_block_persons WHERE time_block_id = tb.id), '[]')
		FROM time_blocks tb 
		ORDER BY start_time ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("repo time_blocks list: %w", err)
	}
	defer rows.Close()

	var tbs []domain.TimeBlock
	for rows.Next() {
		var tb domain.TimeBlock
		var personsJSON []byte
		if err := rows.Scan(&tb.ID, &tb.Title, &tb.Description, &tb.StartTime, &tb.EndTime, &tb.IsAllDay, &tb.IsCompleted, &tb.ProjectID, &tb.CreatedAt, &tb.UpdatedAt, &personsJSON); err != nil {
			return nil, fmt.Errorf("repo time_blocks list scan: %w", err)
		}
		importJson(personsJSON, &tb.PersonIDs)
		tbs = append(tbs, tb)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo time_blocks list rows err: %w", err)
	}
	return tbs, nil
}

func (r *TimeBlockRepository) ListByDateRange(ctx context.Context, start, end time.Time) ([]domain.TimeBlock, error) {
	query := `
		SELECT tb.id, tb.title, tb.description, tb.start_time, tb.end_time, tb.is_all_day, tb.is_completed, COALESCE(tb.project_id, 0), tb.created_at, tb.updated_at,
		COALESCE((SELECT json_agg(person_id) FROM time_block_persons WHERE time_block_id = tb.id), '[]')
		FROM time_blocks tb 
		WHERE tb.end_time >= $1 AND tb.start_time <= $2
		ORDER BY start_time ASC
	`
	rows, err := r.db.QueryContext(ctx, query, start, end)
	if err != nil {
		return nil, fmt.Errorf("repo time_blocks list_by_date: %w", err)
	}
	defer rows.Close()

	var tbs []domain.TimeBlock
	for rows.Next() {
		var tb domain.TimeBlock
		var personsJSON []byte
		if err := rows.Scan(&tb.ID, &tb.Title, &tb.Description, &tb.StartTime, &tb.EndTime, &tb.IsAllDay, &tb.IsCompleted, &tb.ProjectID, &tb.CreatedAt, &tb.UpdatedAt, &personsJSON); err != nil {
			return nil, fmt.Errorf("repo time_blocks list_by_date scan: %w", err)
		}
		importJson(personsJSON, &tb.PersonIDs)
		tbs = append(tbs, tb)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo time_blocks list_by_date rows err: %w", err)
	}
	return tbs, nil
}

func (r *TimeBlockRepository) Update(ctx context.Context, tb *domain.TimeBlock) error {
	query := `
		UPDATE time_blocks 
		SET title = $1, description = $2, start_time = $3, end_time = $4, is_all_day = $5, is_completed = $6, project_id = NULLIF($7, 0), updated_at = NOW() 
		WHERE id = $8
	`
	res, err := r.db.ExecContext(ctx, query, tb.Title, tb.Description, tb.StartTime, tb.EndTime, tb.IsAllDay, tb.IsCompleted, tb.ProjectID, tb.ID)
	if err != nil {
		return fmt.Errorf("repo time_blocks update: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo time_blocks update rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("repo time_blocks update: not found")
	}

	// Replace associations
	_, _ = r.db.ExecContext(ctx, `DELETE FROM time_block_persons WHERE time_block_id = $1`, tb.ID)
	for _, pid := range tb.PersonIDs {
		_, _ = r.db.ExecContext(ctx, `INSERT INTO time_block_persons (time_block_id, person_id) VALUES ($1, $2)`, tb.ID, pid)
	}

	return nil
}

func (r *TimeBlockRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM time_blocks WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repo time_blocks delete: %w", err)
	}
	return nil
}

func importJson(data []byte, target interface{}) {
	if len(data) > 0 {
		_ = json.Unmarshal(data, target)
	}
}
