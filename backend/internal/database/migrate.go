package database

import (
	"database/sql"
	"fmt"
)

const migrationSQL = `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	email TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	role TEXT NOT NULL CHECK(role IN ('cs', 'operation'))
);

CREATE TABLE IF NOT EXISTS payments (
	id TEXT PRIMARY KEY,
	merchant_name TEXT NOT NULL,
	date TEXT NOT NULL,
	amount INTEGER NOT NULL,
	status TEXT NOT NULL CHECK(status IN ('completed', 'processing', 'failed'))
);

CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
`

func Migrate(db *sql.DB) error {
	if _, err := db.Exec(migrationSQL); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}
	return nil
}
