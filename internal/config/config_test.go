package config

import (
	"strings"
	"testing"
)

func TestGetenv(t *testing.T) {
	t.Setenv("ADYTUM_TEST_KEY", "value")
	if got := getenv("ADYTUM_TEST_KEY", "fallback"); got != "value" {
		t.Fatalf("expected env value, got %q", got)
	}

	t.Setenv("ADYTUM_TEST_EMPTY", "")
	if got := getenv("ADYTUM_TEST_EMPTY", "fallback"); got != "fallback" {
		t.Fatalf("expected fallback, got %q", got)
	}
}

func TestLoadDatabaseURLPriority(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://override:override@db:5432/override?sslmode=require")
	t.Setenv("POSTGRES_HOST", "ignored-host")
	t.Setenv("POSTGRES_PORT", "6543")
	t.Setenv("POSTGRES_USER", "ignored-user")
	t.Setenv("POSTGRES_PASSWORD", "ignored-pass")
	t.Setenv("POSTGRES_DB", "ignored-db")
	t.Setenv("POSTGRES_SSLMODE", "disable")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	print(cfg.DatabaseURL)

	if cfg.DatabaseURL != "postgres://override:override@db:5432/override?sslmode=require" {
		t.Fatalf("unexpected DatabaseURL: %q", cfg.DatabaseURL)
	}
}

func TestLoadBuildsDatabaseURLFromComponents(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("POSTGRES_HOST", "db.internal")
	t.Setenv("POSTGRES_PORT", "5544")
	t.Setenv("POSTGRES_USER", "adytum_user")
	t.Setenv("POSTGRES_PASSWORD", "super-secret")
	t.Setenv("POSTGRES_DB", "adytum_prod")
	t.Setenv("POSTGRES_SSLMODE", "require")
	t.Setenv("ADYTUM_ADDR", ":9000")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	expectedDSN := "postgres://adytum_user:super-secret@db.internal:5544/adytum_prod?sslmode=require"
	if cfg.DatabaseURL != expectedDSN {
		t.Fatalf("expected %q, got %q", expectedDSN, cfg.DatabaseURL)
	}
	if cfg.Addr != ":9000" {
		t.Fatalf("expected addr :9000, got %q", cfg.Addr)
	}
}

func TestLoadDefaultsWhenUnset(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("ADYTUM_ADDR", "")
	t.Setenv("POSTGRES_HOST", "")
	t.Setenv("POSTGRES_PORT", "")
	t.Setenv("POSTGRES_USER", "")
	t.Setenv("POSTGRES_PASSWORD", "")
	t.Setenv("POSTGRES_DB", "")
	t.Setenv("POSTGRES_SSLMODE", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.Addr != ":8080" {
		t.Fatalf("expected default addr :8080, got %q", cfg.Addr)
	}
	if cfg.PGHost != "localhost" || cfg.PGPort != "5432" || cfg.PGUser != "adytum" || cfg.PGDatabase != "adytum" || cfg.PGSSLMode != "disable" {
		t.Fatalf("unexpected defaults in config: %#v", cfg)
	}
	if !strings.HasPrefix(cfg.DatabaseURL, "postgres://adytum:adytum@localhost:5432/adytum") {
		t.Fatalf("unexpected default DatabaseURL: %q", cfg.DatabaseURL)
	}
}
