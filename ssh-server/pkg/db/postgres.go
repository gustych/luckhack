package db

import (
	"database/sql"
	"fmt"
	"time"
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

// Connect returns a sql.DB or an error. This is a stub; callers must migrate JSON to SQL.
func Connect(cfg Config) (*sql.DB, error) {
	if cfg.Host == "" || cfg.Database == "" {
		return nil, fmt.Errorf("postgres config incomplete")
	}
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database, defaultSSL(cfg.SSLMode))
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetMaxIdleConns(5)
	db.SetMaxOpenConns(10)
	return db, nil
}

func defaultSSL(mode string) string {
	if mode == "" {
		return "disable"
	}
	return mode
}
