package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"adytum/internal/core/practical/domain"
	"adytum/internal/shared/sqlite"
)

type ShoppingRepository struct {
	db *sql.DB
}

func NewShoppingRepository(db *sql.DB) *ShoppingRepository {
	return &ShoppingRepository{db: db}
}

func (r *ShoppingRepository) GetOrCreateItem(ctx context.Context, name, defaultCategory string) (*domain.ShoppingItem, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, domain.ErrEmptyItemName
	}
	if defaultCategory == "" {
		defaultCategory = "Divers"
	}

	item := &domain.ShoppingItem{}
	var createdAtRaw, updatedAtRaw any

	querySelect := `
		SELECT id, name, default_category, created_at, updated_at
		FROM shopping_items
		WHERE LOWER(TRIM(name)) = LOWER(TRIM(?))
		LIMIT 1;
	`
	err := r.db.QueryRowContext(ctx, querySelect, name).Scan(
		&item.ID, &item.Name, &item.DefaultCategory, &createdAtRaw, &updatedAtRaw,
	)
	if err == nil {
		item.CreatedAt = sqlite.ParseTime(createdAtRaw)
		item.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
		return item, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("sqlite get shopping item: %w", err)
	}

	queryInsert := `
		INSERT INTO shopping_items (name, default_category, created_at, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
	`
	res, err := r.db.ExecContext(ctx, queryInsert, name, defaultCategory)
	if err != nil {
		// En cas de conflit concurrentiel
		err2 := r.db.QueryRowContext(ctx, querySelect, name).Scan(
			&item.ID, &item.Name, &item.DefaultCategory, &createdAtRaw, &updatedAtRaw,
		)
		if err2 == nil {
			item.CreatedAt = sqlite.ParseTime(createdAtRaw)
			item.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
			return item, nil
		}
		return nil, fmt.Errorf("sqlite insert shopping item: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("sqlite last insert id shopping item: %w", err)
	}
	item.ID = id
	item.Name = name
	item.DefaultCategory = defaultCategory

	return r.getItemByID(ctx, id)
}

func (r *ShoppingRepository) getItemByID(ctx context.Context, id int64) (*domain.ShoppingItem, error) {
	query := `SELECT id, name, default_category, created_at, updated_at FROM shopping_items WHERE id = ?;`
	item := &domain.ShoppingItem{}
	var createdAtRaw, updatedAtRaw any
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID, &item.Name, &item.DefaultCategory, &createdAtRaw, &updatedAtRaw,
	)
	if err != nil {
		return nil, err
	}
	item.CreatedAt = sqlite.ParseTime(createdAtRaw)
	item.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
	return item, nil
}

func (r *ShoppingRepository) ListItems(ctx context.Context) ([]domain.ShoppingItem, error) {
	query := `
		SELECT id, name, default_category, created_at, updated_at
		FROM shopping_items
		ORDER BY LOWER(name) ASC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("sqlite list shopping items: %w", err)
	}
	defer rows.Close()

	var items []domain.ShoppingItem
	for rows.Next() {
		var it domain.ShoppingItem
		var createdAtRaw, updatedAtRaw any
		if err := rows.Scan(&it.ID, &it.Name, &it.DefaultCategory, &createdAtRaw, &updatedAtRaw); err != nil {
			return nil, fmt.Errorf("sqlite scan shopping item: %w", err)
		}
		it.CreatedAt = sqlite.ParseTime(createdAtRaw)
		it.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sqlite rows shopping items: %w", err)
	}
	return items, nil
}

func (r *ShoppingRepository) GetOrCreateActiveRun(ctx context.Context) (*domain.ShoppingRun, error) {
	run := &domain.ShoppingRun{}
	var completedAtRaw, createdAtRaw, updatedAtRaw any

	querySelect := `
		SELECT id, status, completed_at, created_at, updated_at
		FROM shopping_runs
		WHERE status = 'PENDING'
		ORDER BY id DESC
		LIMIT 1;
	`
	err := r.db.QueryRowContext(ctx, querySelect).Scan(
		&run.ID, &run.Status, &completedAtRaw, &createdAtRaw, &updatedAtRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		queryInsert := `
			INSERT INTO shopping_runs (status, created_at, updated_at)
			VALUES ('PENDING', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
		`
		res, err := r.db.ExecContext(ctx, queryInsert)
		if err != nil {
			return nil, fmt.Errorf("sqlite create active shopping run: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return nil, fmt.Errorf("sqlite last insert id active shopping run: %w", err)
		}
		run.ID = id
		run.Status = domain.StatusPending
		return r.GetRunByID(ctx, id)
	} else if err != nil {
		return nil, fmt.Errorf("sqlite get active shopping run: %w", err)
	}

	if completedAtRaw != nil {
		t := sqlite.ParseTime(completedAtRaw)
		run.CompletedAt = &t
	}
	run.CreatedAt = sqlite.ParseTime(createdAtRaw)
	run.UpdatedAt = sqlite.ParseTime(updatedAtRaw)

	items, err := r.getItemsForRun(ctx, run.ID)
	if err != nil {
		return nil, err
	}
	run.Items = items
	return run, nil
}

func (r *ShoppingRepository) getItemsForRun(ctx context.Context, runID int64) ([]domain.ShoppingRunItem, error) {
	query := `
		SELECT id, run_id, item_id, item_name, category, quantity, notes, is_checked, created_at, updated_at
		FROM shopping_run_items
		WHERE run_id = ?
		ORDER BY is_checked ASC, category ASC, id ASC;
	`
	rows, err := r.db.QueryContext(ctx, query, runID)
	if err != nil {
		return nil, fmt.Errorf("sqlite get items for run %d: %w", runID, err)
	}
	defer rows.Close()

	var items []domain.ShoppingRunItem
	for rows.Next() {
		var it domain.ShoppingRunItem
		var isCheckedInt int
		var createdAtRaw, updatedAtRaw any
		if err := rows.Scan(
			&it.ID, &it.RunID, &it.ItemID, &it.ItemName, &it.Category,
			&it.Quantity, &it.Notes, &isCheckedInt, &createdAtRaw, &updatedAtRaw,
		); err != nil {
			return nil, fmt.Errorf("sqlite scan shopping run item: %w", err)
		}
		it.IsChecked = isCheckedInt != 0
		it.CreatedAt = sqlite.ParseTime(createdAtRaw)
		it.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sqlite rows shopping run items: %w", err)
	}
	return items, nil
}

func (r *ShoppingRepository) AddItemToActiveRun(ctx context.Context, item *domain.ShoppingRunItem) (*domain.ShoppingRunItem, error) {
	activeRun, err := r.GetOrCreateActiveRun(ctx)
	if err != nil {
		return nil, err
	}

	var existingID int64
	var existingQty int
	checkQuery := `
		SELECT id, quantity
		FROM shopping_run_items
		WHERE run_id = ? AND item_id = ?
		LIMIT 1;
	`
	err = r.db.QueryRowContext(ctx, checkQuery, activeRun.ID, item.ItemID).Scan(&existingID, &existingQty)
	if err == nil {
		updateQuery := `
			UPDATE shopping_run_items
			SET quantity = quantity + ?, is_checked = 0, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?;
		`
		if _, err := r.db.ExecContext(ctx, updateQuery, item.Quantity, existingID); err != nil {
			return nil, fmt.Errorf("sqlite update existing shopping run item: %w", err)
		}
		return r.getRunItemByID(ctx, existingID)
	}

	insertQuery := `
		INSERT INTO shopping_run_items (run_id, item_id, item_name, category, quantity, notes, is_checked, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
	`
	res, err := r.db.ExecContext(ctx, insertQuery,
		activeRun.ID, item.ItemID, item.ItemName, item.Category, item.Quantity, item.Notes,
	)
	if err != nil {
		return nil, fmt.Errorf("sqlite insert shopping run item: %w", err)
	}
	newID, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("sqlite last insert id shopping run item: %w", err)
	}
	return r.getRunItemByID(ctx, newID)
}

func (r *ShoppingRepository) getRunItemByID(ctx context.Context, id int64) (*domain.ShoppingRunItem, error) {
	query := `
		SELECT id, run_id, item_id, item_name, category, quantity, notes, is_checked, created_at, updated_at
		FROM shopping_run_items
		WHERE id = ?;
	`
	it := &domain.ShoppingRunItem{}
	var isCheckedInt int
	var createdAtRaw, updatedAtRaw any
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&it.ID, &it.RunID, &it.ItemID, &it.ItemName, &it.Category,
		&it.Quantity, &it.Notes, &isCheckedInt, &createdAtRaw, &updatedAtRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrRunItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("sqlite get run item by id: %w", err)
	}
	it.IsChecked = isCheckedInt != 0
	it.CreatedAt = sqlite.ParseTime(createdAtRaw)
	it.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
	return it, nil
}

func (r *ShoppingRepository) ToggleRunItem(ctx context.Context, runItemID int64) (*domain.ShoppingRunItem, error) {
	query := `
		UPDATE shopping_run_items
		SET is_checked = CASE WHEN is_checked = 1 THEN 0 ELSE 1 END,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?;
	`
	res, err := r.db.ExecContext(ctx, query, runItemID)
	if err != nil {
		return nil, fmt.Errorf("sqlite toggle shopping run item: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		return nil, domain.ErrRunItemNotFound
	}
	return r.getRunItemByID(ctx, runItemID)
}

func (r *ShoppingRepository) RemoveRunItem(ctx context.Context, runItemID int64) error {
	query := `DELETE FROM shopping_run_items WHERE id = ?;`
	res, err := r.db.ExecContext(ctx, query, runItemID)
	if err != nil {
		return fmt.Errorf("sqlite delete shopping run item: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrRunItemNotFound
	}
	return nil
}

func (r *ShoppingRepository) CompleteActiveRun(ctx context.Context) (*domain.ShoppingRun, error) {
	activeRun, err := r.GetOrCreateActiveRun(ctx)
	if err != nil {
		return nil, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("sqlite begin tx complete run: %w", err)
	}
	defer tx.Rollback()

	// 1. Clôturer la session active
	completeQuery := `
		UPDATE shopping_runs
		SET status = 'COMPLETED', completed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?;
	`
	if _, err := tx.ExecContext(ctx, completeQuery, activeRun.ID); err != nil {
		return nil, fmt.Errorf("sqlite complete active run: %w", err)
	}

	// 2. Créer une nouvelle session PENDING
	newRunQuery := `
		INSERT INTO shopping_runs (status, created_at, updated_at)
		VALUES ('PENDING', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
	`
	res, err := tx.ExecContext(ctx, newRunQuery)
	if err != nil {
		return nil, fmt.Errorf("sqlite create new pending run: %w", err)
	}
	newRunID, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("sqlite get new run id: %w", err)
	}

	// 3. Transférer (reporter) tous les articles NON cochés vers la nouvelle session
	transferQuery := `
		UPDATE shopping_run_items
		SET run_id = ?, is_checked = 0, updated_at = CURRENT_TIMESTAMP
		WHERE run_id = ? AND (is_checked = 0 OR is_checked IS FALSE);
	`
	if _, err := tx.ExecContext(ctx, transferQuery, newRunID, activeRun.ID); err != nil {
		return nil, fmt.Errorf("sqlite transfer unchecked items to new run: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("sqlite commit complete run tx: %w", err)
	}

	return r.GetRunByID(ctx, activeRun.ID)
}

func (r *ShoppingRepository) ListCompletedRuns(ctx context.Context) ([]domain.ShoppingRun, error) {
	query := `
		SELECT id, status, completed_at, created_at, updated_at
		FROM shopping_runs
		WHERE status = 'COMPLETED'
		ORDER BY completed_at DESC, id DESC;
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("sqlite list completed shopping runs: %w", err)
	}
	defer rows.Close()

	var runs []domain.ShoppingRun
	for rows.Next() {
		var run domain.ShoppingRun
		var completedAtRaw, createdAtRaw, updatedAtRaw any
		if err := rows.Scan(&run.ID, &run.Status, &completedAtRaw, &createdAtRaw, &updatedAtRaw); err != nil {
			return nil, fmt.Errorf("sqlite scan completed shopping run: %w", err)
		}
		if completedAtRaw != nil {
			t := sqlite.ParseTime(completedAtRaw)
			run.CompletedAt = &t
		}
		run.CreatedAt = sqlite.ParseTime(createdAtRaw)
		run.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
		runs = append(runs, run)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sqlite rows completed shopping runs: %w", err)
	}

	for i := range runs {
		items, err := r.getItemsForRun(ctx, runs[i].ID)
		if err != nil {
			return nil, err
		}
		runs[i].Items = items
	}
	return runs, nil
}

func (r *ShoppingRepository) GetRunByID(ctx context.Context, id int64) (*domain.ShoppingRun, error) {
	query := `
		SELECT id, status, completed_at, created_at, updated_at
		FROM shopping_runs
		WHERE id = ?;
	`
	run := &domain.ShoppingRun{}
	var completedAtRaw, createdAtRaw, updatedAtRaw any
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&run.ID, &run.Status, &completedAtRaw, &createdAtRaw, &updatedAtRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrRunNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("sqlite get run by id: %w", err)
	}
	if completedAtRaw != nil {
		t := sqlite.ParseTime(completedAtRaw)
		run.CompletedAt = &t
	}
	run.CreatedAt = sqlite.ParseTime(createdAtRaw)
	run.UpdatedAt = sqlite.ParseTime(updatedAtRaw)

	items, err := r.getItemsForRun(ctx, run.ID)
	if err != nil {
		return nil, err
	}
	run.Items = items
	return run, nil
}
