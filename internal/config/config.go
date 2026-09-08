package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config regroupe tous les paramètres de l'application.
// Les valeurs sont lues depuis les variables d'environnement, elles-mêmes
// alimentées par un fichier .env en développement (via godotenv.Load).
// En production les vraies variables d'environnement ont toujours la priorité :
// godotenv.Load n'écrase jamais une variable déjà définie dans le processus.
type Config struct {
	Addr string

	// Choix du driver : "sqlite" (défaut) ou "postgres"
	DBDriver string

	// Paramètre SQLite
	DBPath string

	// Paramètres PostgreSQL
	DatabaseURL string
	PGHost      string
	PGPort      string
	PGUser      string
	PGPassword  string
	PGDatabase  string
	PGSSLMode   string

	// Paramètres de Synchronisation (Hub & Spoke)
	SyncHubURL          string // URL du serveur Hub distant (ex: "https://sync.domain.fr" ou "http://192.168.1.50:8080")
	SyncAPIKey          string // Clé d'authentification pour sécuriser les échanges de synchronisation
	SyncMode            string // "hub", "client", "disabled" (défaut: "disabled" ou "client" si SyncHubURL présent)
	SyncIntervalMinutes int    // Intervalle en minutes pour la synchronisation automatique en arrière-plan (0 = désactivé/manuel)

	// Paramètres d'Authentification et terminaux autorisés (Device Whitelisting)
	AdminUsername    string
	AdminPassword    string
	InitialDeviceKey string
	DeviceName       string
}

// Load charge le fichier .env s'il existe, puis construit la Config.
// Les variables d'environnement déjà présentes dans le processus ne sont
// jamais écrasées, ce qui garantit un comportement production correct.
func Load() (Config, error) {
	// godotenv.Overload écraserait les vars existantes — on utilise Load
	// qui les respecte. L'erreur est ignorée si le fichier est absent.
	_ = godotenv.Load()

	driver := strings.ToLower(strings.TrimSpace(getenv("DB_DRIVER", "")))
	if driver == "" {
		if os.Getenv("DATABASE_URL") != "" || os.Getenv("POSTGRES_PORT") != "" || os.Getenv("POSTGRES_HOST") != "" {
			driver = "postgres"
		} else {
			driver = "sqlite"
		}
	} else if driver != "postgres" && driver != "sqlite" {
		driver = "sqlite"
	}

	cfg := Config{
		Addr: getenv("ADYTUM_ADDR", ":8080"),

		DBDriver: driver,
		DBPath:   getenv("DB_PATH", "./data/adytum.db"),

		PGHost:     getenv("POSTGRES_HOST", "localhost"),
		PGPort:     getenv("POSTGRES_PORT", "5432"),
		PGUser:     getenv("POSTGRES_USER", "adytum"),
		PGPassword: getenv("POSTGRES_PASSWORD", "adytum"),
		PGDatabase: getenv("POSTGRES_DB", "adytum"),
		PGSSLMode:  getenv("POSTGRES_SSLMODE", "disable"),

		SyncHubURL: getenv("SYNC_HUB_URL", ""),
		SyncAPIKey: getenv("SYNC_API_KEY", ""),
		SyncMode:   strings.ToLower(strings.TrimSpace(getenv("SYNC_MODE", ""))),

		AdminUsername:    getenv("ADMIN_USERNAME", "admin"),
		AdminPassword:    getenv("ADMIN_PASSWORD", ""),
		InitialDeviceKey: getenv("INITIAL_DEVICE_KEY", ""),
		DeviceName:       getenv("DEVICE_NAME", "Machine Principale"),
	}

	if cfg.SyncMode == "" {
		if cfg.SyncHubURL != "" {
			cfg.SyncMode = "client"
		} else {
			cfg.SyncMode = "disabled"
		}
	}

	var interval int
	if val := os.Getenv("SYNC_INTERVAL_MINUTES"); val != "" {
		if n, err := strconv.Atoi(val); err == nil && n >= 0 {
			interval = n
		}
	}
	cfg.SyncIntervalMinutes = interval

	// DATABASE_URL est prioritaire sur les variables individuelles pour Postgres.
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		cfg.DatabaseURL = dsn
	} else {
		cfg.DatabaseURL = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=%s",
			cfg.PGUser, cfg.PGPassword,
			cfg.PGHost, cfg.PGPort,
			cfg.PGDatabase, cfg.PGSSLMode,
		)
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
