package postgres

import (
	"context"
	"database/sql"
	"fmt"
)

// EnsureShoppingSchema initialise le schéma des courses pour PostgreSQL.
func EnsureShoppingSchema(ctx context.Context, db *sql.DB) error {
	const query = `
	CREATE TABLE IF NOT EXISTS shopping_items (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		default_category VARCHAR(100) NOT NULL DEFAULT 'Divers',
		created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE UNIQUE INDEX IF NOT EXISTS idx_shopping_items_name_lower ON shopping_items (LOWER(TRIM(name)));

	CREATE TABLE IF NOT EXISTS shopping_runs (
		id SERIAL PRIMARY KEY,
		status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
		completed_at TIMESTAMPTZ,
		created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_shopping_runs_status ON shopping_runs (status);

	CREATE TABLE IF NOT EXISTS shopping_run_items (
		id SERIAL PRIMARY KEY,
		run_id INTEGER NOT NULL REFERENCES shopping_runs(id) ON DELETE CASCADE,
		item_id INTEGER NOT NULL REFERENCES shopping_items(id) ON DELETE CASCADE,
		item_name VARCHAR(255) NOT NULL,
		category VARCHAR(100) NOT NULL DEFAULT 'Divers',
		quantity INTEGER NOT NULL DEFAULT 1,
		notes TEXT NOT NULL DEFAULT '',
		is_checked BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_shopping_run_items_run_id ON shopping_run_items (run_id);
	CREATE INDEX IF NOT EXISTS idx_shopping_run_items_item_id ON shopping_run_items (item_id);
	`
	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("ensure shopping schema postgres: %w", err)
	}
	return nil
}
