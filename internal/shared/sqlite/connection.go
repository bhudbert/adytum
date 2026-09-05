package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Open initialise la connexion SQLite avec les pragmas recommandés (WAL, foreign keys, busy timeout).
func Open(ctx context.Context, dbPath string) (*sql.DB, error) {
	if dbPath != ":memory:" && !filepath.IsAbs(dbPath) {
		// Nettoyer et résoudre le chemin
		cleaned := filepath.Clean(dbPath)
		dir := filepath.Dir(cleaned)
		if dir != "." && dir != "/" {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil, fmt.Errorf("create sqlite dir: %w", err)
			}
		}
		dbPath = cleaned
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// Configuration du pool de connexions pour SQLite
	if dbPath == ":memory:" {
		db.SetMaxOpenConns(1)
	} else {
		db.SetMaxOpenConns(1) // Sécurise les écritures concurrentes et évite SQLITE_BUSY
	}
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	// Appliquer les pragmas SQLite indispensables
	pragmas := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA synchronous = NORMAL;",
	}

	for _, p := range pragmas {
		if _, err := db.ExecContext(ctx, p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("apply sqlite pragma %q: %w", p, err)
		}
	}

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	return db, nil
}

// ParseTime convertit une valeur retournée par SQLite (string ou time.Time) en time.Time local.
func ParseTime(v any) time.Time {
	switch val := v.(type) {
	case time.Time:
		return val
	case string:
		formats := []string{
			"2006-01-02T15:04:05",
			"2006-01-02 15:04:05",
			time.RFC3339,
			"2006-01-02T15:04:05Z",
			"2006-01-02 15:04:05.999999999-07:00",
			"2006-01-02 15:04:05-07:00",
			"2006-01-02T15:04:05.999999999Z07:00",
		}
		for _, f := range formats {
			if t, err := time.ParseInLocation(f, val, time.Local); err == nil {
				return t
			}
		}
	}
	return time.Now()
}

// ParseDate convertit une chaîne au format YYYY-MM-DD en time.Time local.
func ParseDate(s string) time.Time {
	formats := []string{"2006-01-02", "2006-01-02T15:04:05", "2006-01-02 15:04:05", time.RFC3339}
	for _, f := range formats {
		if t, err := time.ParseInLocation(f, s, time.Local); err == nil {
			return t
		}
	}
	return time.Time{}
}
