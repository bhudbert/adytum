package sqlite

import (
	"context"
	"database/sql"
	"fmt"
)

// EnsureShoppingSchema initialise le schéma des courses pour SQLite.
func EnsureShoppingSchema(ctx context.Context, db *sql.DB) error {
	const query = `
	CREATE TABLE IF NOT EXISTS shopping_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		default_category TEXT NOT NULL DEFAULT 'Divers',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE UNIQUE INDEX IF NOT EXISTS idx_shopping_items_name_lower ON shopping_items (LOWER(TRIM(name)));

	CREATE TABLE IF NOT EXISTS shopping_runs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		status TEXT NOT NULL DEFAULT 'PENDING',
		completed_at DATETIME,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_shopping_runs_status ON shopping_runs (status);

	CREATE TABLE IF NOT EXISTS shopping_run_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		run_id INTEGER NOT NULL REFERENCES shopping_runs(id) ON DELETE CASCADE,
		item_id INTEGER NOT NULL REFERENCES shopping_items(id) ON DELETE CASCADE,
		item_name TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'Divers',
		quantity INTEGER NOT NULL DEFAULT 1,
		notes TEXT NOT NULL DEFAULT '',
		is_checked INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_shopping_run_items_run_id ON shopping_run_items (run_id);
	CREATE INDEX IF NOT EXISTS idx_shopping_run_items_item_id ON shopping_run_items (item_id);
	`
	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("ensure shopping schema sqlite: %w", err)
	}
	return nil
}
