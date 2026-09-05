package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"adytum/internal/core/agenda/domain"
	"adytum/internal/shared/sqlite"
)

func EnsureTimeBlockSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS time_blocks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    start_time DATETIME NOT NULL,
    end_time DATETIME NOT NULL,
    is_all_day INTEGER NOT NULL DEFAULT 0,
    is_completed INTEGER NOT NULL DEFAULT 0,
    project_id INTEGER REFERENCES projects(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS time_block_persons (
    time_block_id INTEGER NOT NULL REFERENCES time_blocks(id) ON DELETE CASCADE,
    person_id INTEGER NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    PRIMARY KEY (time_block_id, person_id)
);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure time_blocks schema sqlite: %w", err)
	}
	_, _ = db.ExecContext(ctx, "ALTER TABLE time_blocks ADD COLUMN is_all_day INTEGER NOT NULL DEFAULT 0;")
	_, _ = db.ExecContext(ctx, "ALTER TABLE time_blocks ADD COLUMN is_completed INTEGER NOT NULL DEFAULT 0;")
	return nil
}

type TimeBlockRepository struct {
	db *sql.DB
}

func NewTimeBlockRepository(db *sql.DB) *TimeBlockRepository {
	return &TimeBlockRepository{db: db}
}

func (r *TimeBlockRepository) Create(ctx context.Context, tb *domain.TimeBlock) error {
	const query = `
INSERT INTO time_blocks (title, description, start_time, end_time, is_all_day, is_completed, project_id, created_at, updated_at) 
VALUES (?, ?, ?, ?, ?, ?, NULLIF(?, 0), CURRENT_TIMESTAMP, CURRENT_TIMESTAMP) 
RETURNING id;
`
	isAllDayInt := 0
	if tb.IsAllDay {
		isAllDayInt = 1
	}
	isCompletedInt := 0
	if tb.IsCompleted {
		isCompletedInt = 1
	}
	err := r.db.QueryRowContext(ctx, query, tb.Title, tb.Description, tb.StartTime.Format("2006-01-02T15:04:05"), tb.EndTime.Format("2006-01-02T15:04:05"), isAllDayInt, isCompletedInt, tb.ProjectID).Scan(&tb.ID)
	if err != nil {
		return fmt.Errorf("repo time_blocks create sqlite: %w", err)
	}

	for _, pid := range tb.PersonIDs {
		_, err := r.db.ExecContext(ctx, `INSERT INTO time_block_persons (time_block_id, person_id) VALUES (?, ?)`, tb.ID, pid)
		if err != nil {
			return fmt.Errorf("repo time_blocks create person_assoc sqlite: %w", err)
		}
	}
	return nil
}

func (r *TimeBlockRepository) GetByID(ctx context.Context, id int64) (*domain.TimeBlock, error) {
	const query = `
SELECT tb.id, tb.title, tb.description, tb.start_time, tb.end_time, tb.is_all_day, tb.is_completed, COALESCE(tb.project_id, 0), tb.created_at, tb.updated_at,
       COALESCE((SELECT json_group_array(person_id) FROM time_block_persons WHERE time_block_id = tb.id), '[]')
FROM time_blocks tb
WHERE tb.id = ?;
`
	tb := &domain.TimeBlock{}
	var startTimeStr, endTimeStr string
	var isAllDayInt, isCompletedInt int
	var createdAt, updatedAt any
	var personsRaw string

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&tb.ID,
		&tb.Title,
		&tb.Description,
		&startTimeStr,
		&endTimeStr,
		&isAllDayInt,
		&isCompletedInt,
		&tb.ProjectID,
		&createdAt,
		&updatedAt,
		&personsRaw,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("repo time_blocks get sqlite: not found")
		}
		return nil, fmt.Errorf("repo time_blocks get sqlite: %w", err)
	}

	tb.StartTime = sqlite.ParseTime(startTimeStr)
	tb.EndTime = sqlite.ParseTime(endTimeStr)
	tb.IsAllDay = isAllDayInt != 0
	tb.IsCompleted = isCompletedInt != 0
	tb.CreatedAt = sqlite.ParseTime(createdAt)
	tb.UpdatedAt = sqlite.ParseTime(updatedAt)
	importJson([]byte(personsRaw), &tb.PersonIDs)

	return tb, nil
}

func (r *TimeBlockRepository) List(ctx context.Context) ([]domain.TimeBlock, error) {
	const query = `
SELECT tb.id, tb.title, tb.description, tb.start_time, tb.end_time, tb.is_all_day, tb.is_completed, COALESCE(tb.project_id, 0), tb.created_at, tb.updated_at,
       COALESCE((SELECT json_group_array(person_id) FROM time_block_persons WHERE time_block_id = tb.id), '[]')
FROM time_blocks tb 
ORDER BY start_time ASC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("repo time_blocks list sqlite: %w", err)
	}
	defer rows.Close()

	var tbs []domain.TimeBlock
	for rows.Next() {
		var tb domain.TimeBlock
		var startTimeStr, endTimeStr string
		var isAllDayInt, isCompletedInt int
		var createdAt, updatedAt any
		var personsRaw string

		if err := rows.Scan(
			&tb.ID,
			&tb.Title,
			&tb.Description,
			&startTimeStr,
			&endTimeStr,
			&isAllDayInt,
			&isCompletedInt,
			&tb.ProjectID,
			&createdAt,
			&updatedAt,
			&personsRaw,
		); err != nil {
			return nil, fmt.Errorf("repo time_blocks list scan sqlite: %w", err)
		}
		tb.StartTime = sqlite.ParseTime(startTimeStr)
		tb.EndTime = sqlite.ParseTime(endTimeStr)
		tb.IsAllDay = isAllDayInt != 0
		tb.IsCompleted = isCompletedInt != 0
		tb.CreatedAt = sqlite.ParseTime(createdAt)
		tb.UpdatedAt = sqlite.ParseTime(updatedAt)
		importJson([]byte(personsRaw), &tb.PersonIDs)

		tbs = append(tbs, tb)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo time_blocks list rows err sqlite: %w", err)
	}
	return tbs, nil
}

func (r *TimeBlockRepository) ListByDateRange(ctx context.Context, start, end time.Time) ([]domain.TimeBlock, error) {
	const query = `
SELECT tb.id, tb.title, tb.description, tb.start_time, tb.end_time, tb.is_all_day, tb.is_completed, COALESCE(tb.project_id, 0), tb.created_at, tb.updated_at,
       COALESCE((SELECT json_group_array(person_id) FROM time_block_persons WHERE time_block_id = tb.id), '[]')
FROM time_blocks tb 
WHERE tb.end_time >= ? AND tb.start_time <= ?
ORDER BY start_time ASC;
`
	rows, err := r.db.QueryContext(ctx, query, start.Format("2006-01-02T15:04:05"), end.Format("2006-01-02T15:04:05"))
	if err != nil {
		return nil, fmt.Errorf("repo time_blocks list_by_date sqlite: %w", err)
	}
	defer rows.Close()

	var tbs []domain.TimeBlock
	for rows.Next() {
		var tb domain.TimeBlock
		var startTimeStr, endTimeStr string
		var isAllDayInt, isCompletedInt int
		var createdAt, updatedAt any
		var personsRaw string

		if err := rows.Scan(
			&tb.ID,
			&tb.Title,
			&tb.Description,
			&startTimeStr,
			&endTimeStr,
			&isAllDayInt,
			&isCompletedInt,
			&tb.ProjectID,
			&createdAt,
			&updatedAt,
			&personsRaw,
		); err != nil {
			return nil, fmt.Errorf("repo time_blocks list_by_date scan sqlite: %w", err)
		}
		tb.StartTime = sqlite.ParseTime(startTimeStr)
		tb.EndTime = sqlite.ParseTime(endTimeStr)
		tb.IsAllDay = isAllDayInt != 0
		tb.IsCompleted = isCompletedInt != 0
		tb.CreatedAt = sqlite.ParseTime(createdAt)
		tb.UpdatedAt = sqlite.ParseTime(updatedAt)
		importJson([]byte(personsRaw), &tb.PersonIDs)

		tbs = append(tbs, tb)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repo time_blocks list_by_date rows err sqlite: %w", err)
	}
	return tbs, nil
}

func (r *TimeBlockRepository) Update(ctx context.Context, tb *domain.TimeBlock) error {
	const query = `
UPDATE time_blocks 
SET title = ?, description = ?, start_time = ?, end_time = ?, is_all_day = ?, is_completed = ?, project_id = NULLIF(?, 0), updated_at = CURRENT_TIMESTAMP 
WHERE id = ?;
`
	isAllDayInt := 0
	if tb.IsAllDay {
		isAllDayInt = 1
	}
	isCompletedInt := 0
	if tb.IsCompleted {
		isCompletedInt = 1
	}
	res, err := r.db.ExecContext(ctx, query, tb.Title, tb.Description, tb.StartTime.Format("2006-01-02T15:04:05"), tb.EndTime.Format("2006-01-02T15:04:05"), isAllDayInt, isCompletedInt, tb.ProjectID, tb.ID)
	if err != nil {
		return fmt.Errorf("repo time_blocks update sqlite: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repo time_blocks update rows affected sqlite: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("repo time_blocks update sqlite: not found")
	}

	_, _ = r.db.ExecContext(ctx, `DELETE FROM time_block_persons WHERE time_block_id = ?`, tb.ID)
	for _, pid := range tb.PersonIDs {
		_, _ = r.db.ExecContext(ctx, `INSERT INTO time_block_persons (time_block_id, person_id) VALUES (?, ?)`, tb.ID, pid)
	}

	return nil
}

func (r *TimeBlockRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM time_blocks WHERE id = ?;`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repo time_blocks delete sqlite: %w", err)
	}
	return nil
}

func importJson(data []byte, target *[]int64) {
	if len(data) == 0 {
		*target = []int64{}
		return
	}
	var raw []any
	if err := json.Unmarshal(data, &raw); err != nil {
		*target = []int64{}
		return
	}
	ids := make([]int64, 0, len(raw))
	for _, item := range raw {
		if num, ok := item.(float64); ok {
			ids = append(ids, int64(num))
		}
	}
	*target = ids
}
