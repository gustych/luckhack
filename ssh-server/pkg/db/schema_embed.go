package db

import (
	"context"
	"database/sql"
	_ "embed"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed schema.sql
var embeddedSchema string

// ReadyURL performs a lightweight connectivity check using the pgx driver.
func ReadyURL(dbURL string) error {
	conn, err := sql.Open("pgx", dbURL)
	if err != nil {
		return err
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return conn.PingContext(ctx)
}

// MigrateURL applies the embedded schema. Idempotent because schema uses IF NOT EXISTS / UNIQUE constraints.
func MigrateURL(dbURL string) error {
	conn, err := sql.Open("pgx", dbURL)
	if err != nil {
		return err
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	_, err = conn.ExecContext(ctx, embeddedSchema)
	return err
}
