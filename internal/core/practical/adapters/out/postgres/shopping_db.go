package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"adytum/internal/core/practical/domain"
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
	querySelect := `
		SELECT id, name, default_category, created_at, updated_at
		FROM shopping_items
		WHERE LOWER(TRIM(name)) = LOWER(TRIM($1))
		LIMIT 1
	`
	err := r.db.QueryRowContext(ctx, querySelect, name).Scan(
		&item.ID, &item.Name, &item.DefaultCategory, &item.CreatedAt, &item.UpdatedAt,
	)
	if err == nil {
		return item, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("postgres get shopping item: %w", err)
	}

	queryInsert := `
		INSERT INTO shopping_items (name, default_category, created_at, updated_at)
		VALUES ($1, $2, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (LOWER(TRIM(name))) DO UPDATE SET updated_at = CURRENT_TIMESTAMP
		RETURNING id, name, default_category, created_at, updated_at
	`
	err = r.db.QueryRowContext(ctx, queryInsert, name, defaultCategory).Scan(
		&item.ID, &item.Name, &item.DefaultCategory, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("postgres insert shopping item: %w", err)
	}
	return item, nil
}

func (r *ShoppingRepository) ListItems(ctx context.Context) ([]domain.ShoppingItem, error) {
	query := `
		SELECT id, name, default_category, created_at, updated_at
		FROM shopping_items
		ORDER BY LOWER(name) ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("postgres list shopping items: %w", err)
	}
	defer rows.Close()

	var items []domain.ShoppingItem
	for rows.Next() {
		var it domain.ShoppingItem
		if err := rows.Scan(&it.ID, &it.Name, &it.DefaultCategory, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("postgres scan shopping item: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres rows shopping items: %w", err)
	}
	return items, nil
}

func (r *ShoppingRepository) GetOrCreateActiveRun(ctx context.Context) (*domain.ShoppingRun, error) {
	run := &domain.ShoppingRun{}
	querySelect := `
		SELECT id, status, completed_at, created_at, updated_at
		FROM shopping_runs
		WHERE status = 'PENDING'
		ORDER BY id DESC
		LIMIT 1
	`
	err := r.db.QueryRowContext(ctx, querySelect).Scan(
		&run.ID, &run.Status, &run.CompletedAt, &run.CreatedAt, &run.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		queryInsert := `
			INSERT INTO shopping_runs (status, created_at, updated_at)
			VALUES ('PENDING', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			RETURNING id, status, completed_at, created_at, updated_at
		`
		err = r.db.QueryRowContext(ctx, queryInsert).Scan(
			&run.ID, &run.Status, &run.CompletedAt, &run.CreatedAt, &run.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres create active shopping run: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("postgres get active shopping run: %w", err)
	}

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
		WHERE run_id = $1
		ORDER BY is_checked ASC, category ASC, id ASC
	`
	rows, err := r.db.QueryContext(ctx, query, runID)
	if err != nil {
		return nil, fmt.Errorf("postgres get items for run %d: %w", runID, err)
	}
	defer rows.Close()

	var items []domain.ShoppingRunItem
	for rows.Next() {
		var it domain.ShoppingRunItem
		if err := rows.Scan(
			&it.ID, &it.RunID, &it.ItemID, &it.ItemName, &it.Category,
			&it.Quantity, &it.Notes, &it.IsChecked, &it.CreatedAt, &it.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres scan shopping run item: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres rows shopping run items: %w", err)
	}
	return items, nil
}

func (r *ShoppingRepository) AddItemToActiveRun(ctx context.Context, item *domain.ShoppingRunItem) (*domain.ShoppingRunItem, error) {
	activeRun, err := r.GetOrCreateActiveRun(ctx)
	if err != nil {
		return nil, err
	}

	// Vérifier si cet article est déjà dans la session active
	var existingID int64
	var existingQty int
	checkQuery := `
		SELECT id, quantity
		FROM shopping_run_items
		WHERE run_id = $1 AND item_id = $2
		LIMIT 1
	`
	err = r.db.QueryRowContext(ctx, checkQuery, activeRun.ID, item.ItemID).Scan(&existingID, &existingQty)
	if err == nil {
		// Déjà présent : incrémenter et décocher si nécessaire
		updateQuery := `
			UPDATE shopping_run_items
			SET quantity = quantity + $1, is_checked = FALSE, updated_at = CURRENT_TIMESTAMP
			WHERE id = $2
			RETURNING id, run_id, item_id, item_name, category, quantity, notes, is_checked, created_at, updated_at
		`
		res := &domain.ShoppingRunItem{}
		err = r.db.QueryRowContext(ctx, updateQuery, item.Quantity, existingID).Scan(
			&res.ID, &res.RunID, &res.ItemID, &res.ItemName, &res.Category,
			&res.Quantity, &res.Notes, &res.IsChecked, &res.CreatedAt, &res.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("postgres update existing shopping run item: %w", err)
		}
		return res, nil
	}

	// Nouvel article dans la liste
	insertQuery := `
		INSERT INTO shopping_run_items (run_id, item_id, item_name, category, quantity, notes, is_checked, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id, run_id, item_id, item_name, category, quantity, notes, is_checked, created_at, updated_at
	`
	res := &domain.ShoppingRunItem{}
	err = r.db.QueryRowContext(ctx, insertQuery,
		activeRun.ID, item.ItemID, item.ItemName, item.Category, item.Quantity, item.Notes, false,
	).Scan(
		&res.ID, &res.RunID, &res.ItemID, &res.ItemName, &res.Category,
		&res.Quantity, &res.Notes, &res.IsChecked, &res.CreatedAt, &res.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("postgres insert shopping run item: %w", err)
	}
	return res, nil
}

func (r *ShoppingRepository) ToggleRunItem(ctx context.Context, runItemID int64) (*domain.ShoppingRunItem, error) {
	query := `
		UPDATE shopping_run_items
		SET is_checked = NOT is_checked, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING id, run_id, item_id, item_name, category, quantity, notes, is_checked, created_at, updated_at
	`
	it := &domain.ShoppingRunItem{}
	err := r.db.QueryRowContext(ctx, query, runItemID).Scan(
		&it.ID, &it.RunID, &it.ItemID, &it.ItemName, &it.Category,
		&it.Quantity, &it.Notes, &it.IsChecked, &it.CreatedAt, &it.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrRunItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres toggle shopping run item: %w", err)
	}
	return it, nil
}

func (r *ShoppingRepository) RemoveRunItem(ctx context.Context, runItemID int64) error {
	query := `DELETE FROM shopping_run_items WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, runItemID)
	if err != nil {
		return fmt.Errorf("postgres delete shopping run item: %w", err)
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
		return nil, fmt.Errorf("postgres begin tx complete run: %w", err)
	}
	defer tx.Rollback()

	// 1. Clôturer la session active
	completeQuery := `
		UPDATE shopping_runs
		SET status = 'COMPLETED', completed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING id, status, completed_at, created_at, updated_at
	`
	completedRun := &domain.ShoppingRun{}
	err = tx.QueryRowContext(ctx, completeQuery, activeRun.ID).Scan(
		&completedRun.ID, &completedRun.Status, &completedRun.CompletedAt, &completedRun.CreatedAt, &completedRun.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("postgres complete active run: %w", err)
	}

	// 2. Créer une nouvelle session PENDING
	newRunQuery := `
		INSERT INTO shopping_runs (status, created_at, updated_at)
		VALUES ('PENDING', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id
	`
	var newRunID int64
	if err := tx.QueryRowContext(ctx, newRunQuery).Scan(&newRunID); err != nil {
		return nil, fmt.Errorf("postgres create new pending run: %w", err)
	}

	// 3. Transférer (reporter) tous les articles NON cochés vers la nouvelle session
	transferQuery := `
		UPDATE shopping_run_items
		SET run_id = $1, is_checked = FALSE, updated_at = CURRENT_TIMESTAMP
		WHERE run_id = $2 AND is_checked = FALSE
	`
	if _, err := tx.ExecContext(ctx, transferQuery, newRunID, activeRun.ID); err != nil {
		return nil, fmt.Errorf("postgres transfer unchecked items to new run: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("postgres commit complete run tx: %w", err)
	}

	items, err := r.getItemsForRun(ctx, completedRun.ID)
	if err != nil {
		return nil, err
	}
	completedRun.Items = items
	return completedRun, nil
}

func (r *ShoppingRepository) ListCompletedRuns(ctx context.Context) ([]domain.ShoppingRun, error) {
	query := `
		SELECT id, status, completed_at, created_at, updated_at
		FROM shopping_runs
		WHERE status = 'COMPLETED'
		ORDER BY completed_at DESC, id DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("postgres list completed shopping runs: %w", err)
	}
	defer rows.Close()

	var runs []domain.ShoppingRun
	for rows.Next() {
		var run domain.ShoppingRun
		if err := rows.Scan(&run.ID, &run.Status, &run.CompletedAt, &run.CreatedAt, &run.UpdatedAt); err != nil {
			return nil, fmt.Errorf("postgres scan completed shopping run: %w", err)
		}
		runs = append(runs, run)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres rows completed shopping runs: %w", err)
	}

	// Charger les articles pour chaque session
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
		WHERE id = $1
	`
	run := &domain.ShoppingRun{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&run.ID, &run.Status, &run.CompletedAt, &run.CreatedAt, &run.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrRunNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres get run by id: %w", err)
	}

	items, err := r.getItemsForRun(ctx, run.ID)
	if err != nil {
		return nil, err
	}
	run.Items = items
	return run, nil
}
