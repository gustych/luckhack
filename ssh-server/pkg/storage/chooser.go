package storage

import (
	"os"

	"github.com/charmbracelet/log"
)

// StorageType indicates which storage backend is active.
type StorageType string

const (
	StorageJSON     StorageType = "json"
	StoragePostgres StorageType = "postgres"
)

// Config holds storage configuration.
type Config struct {
	// Postgres connection URL (DB_URL or DATABASE_URL)
	DatabaseURL string

	// JSON file paths (used when DatabaseURL is empty)
	TeamsFile    string
	WalletsFile  string
	SessionsFile string
	LedgerFile   string
}

// DefaultConfig returns config with default JSON file paths.
func DefaultConfig() Config {
	return Config{
		DatabaseURL:  os.Getenv("DB_URL"),
		TeamsFile:    "data/teams.json",
		WalletsFile:  "data/wallets.json",
		SessionsFile: "data/sessions.json",
		LedgerFile:   "data/ledger.json",
	}
}

// NewStore creates a storage backend based on configuration.
// If DB_URL is set, uses PostgreSQL; otherwise falls back to JSON files.
func NewStore(cfg Config) (Store, StorageType, error) {
	// Check for DATABASE_URL as fallback
	dbURL := cfg.DatabaseURL
	if dbURL == "" {
		dbURL = os.Getenv("DATABASE_URL")
	}

	// Use Postgres if URL is available
	if dbURL != "" {
		log.Info("Using PostgreSQL storage", "url_set", true)
		store, err := NewPgStore(dbURL)
		if err != nil {
			log.Warn("Failed to connect to PostgreSQL, check DB_URL", "error", err)
			return nil, "", err
		}
		return store, StoragePostgres, nil
	}

	// Fall back to JSON storage
	log.Info("Using JSON file storage (DB_URL not set)")
	return nil, StorageJSON, nil
}

// MustNewStore creates a store or panics.
func MustNewStore(cfg Config) (Store, StorageType) {
	store, storageType, err := NewStore(cfg)
	if err != nil {
		panic(err)
	}
	return store, storageType
}

// IsPostgresConfigured returns true if a database URL is set.
func IsPostgresConfigured() bool {
	return os.Getenv("DB_URL") != "" || os.Getenv("DATABASE_URL") != ""
}
