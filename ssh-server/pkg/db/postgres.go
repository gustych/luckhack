package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Config holds Postgres connection settings.
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	SSLMode  string
}

// Connect returns a sql.DB or an error using structured config.
func Connect(cfg Config) (*sql.DB, error) {
	if cfg.Host == "" || cfg.Database == "" {
		return nil, fmt.Errorf("postgres config incomplete")
	}
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database, defaultSSL(cfg.SSLMode))
	return ConnectURL(dsn)
}

// ConnectURL returns a sql.DB using a connection URL (DATABASE_URL or DB_URL).
func ConnectURL(dbURL string) (*sql.DB, error) {
	if dbURL == "" {
		return nil, fmt.Errorf("database URL is empty")
	}

	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetMaxIdleConns(5)
	db.SetMaxOpenConns(10)

	return db, nil
}

// ConnectFromEnv connects using DB_URL or DATABASE_URL environment variable.
func ConnectFromEnv() (*sql.DB, error) {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = os.Getenv("DATABASE_URL")
	}
	if dbURL == "" {
		return nil, fmt.Errorf("DB_URL or DATABASE_URL environment variable not set")
	}
	return ConnectURL(dbURL)
}

// IsReady checks if the database connection is working.
func IsReady(db *sql.DB) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return false
	}
	return true
}

// MustConnect connects or panics. Useful for startup.
func MustConnect() *sql.DB {
	db, err := ConnectFromEnv()
	if err != nil {
		panic(fmt.Sprintf("database connection failed: %v", err))
	}
	if !IsReady(db) {
		panic("database is not ready")
	}
	return db
}

func defaultSSL(mode string) string {
	if mode == "" {
		return "disable"
	}
	return mode
}
