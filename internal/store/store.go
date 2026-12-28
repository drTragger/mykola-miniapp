// Package store keeps passkeys, sessions and push subscriptions in SQLite.
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

const DefaultPath = "storage/auth.db"

const schema = `
CREATE TABLE IF NOT EXISTS kv (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS setup_code (
	id INTEGER PRIMARY KEY CHECK (id = 1), code_hash TEXT NOT NULL, expires_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS credentials (id TEXT PRIMARY KEY, data TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS sessions (
	token_hash TEXT PRIMARY KEY, verified_at INTEGER NOT NULL, expires_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS push_subscriptions (endpoint TEXT PRIMARY KEY, data TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS notifications (
	id INTEGER PRIMARY KEY AUTOINCREMENT, created_at INTEGER NOT NULL,
	title TEXT NOT NULL, body TEXT NOT NULL, url TEXT NOT NULL,
	source TEXT NOT NULL DEFAULT '', level TEXT NOT NULL DEFAULT '', image TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS seen_downloads (
	hash TEXT NOT NULL, completed_on INTEGER NOT NULL, PRIMARY KEY (hash, completed_on)
);`

func Open(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	// Holds private key material, so create it owner-only; SQLite copies the mode to -wal/-shm.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	_ = f.Close()

	db, err := sql.Open("sqlite3", path+"?_busy_timeout=5000&_journal_mode=WAL")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("create auth schema: %w", err)
	}
	// Databases created before these columns existed.
	for _, column := range []string{"source", "level", "image"} {
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('notifications') WHERE name = ?`, column).Scan(&n); err != nil {
			_ = db.Close()
			return nil, err
		}
		if n == 0 {
			if _, err := db.Exec(`ALTER TABLE notifications ADD COLUMN ` + column + ` TEXT NOT NULL DEFAULT ''`); err != nil {
				_ = db.Close()
				return nil, fmt.Errorf("add column %s: %w", column, err)
			}
		}
	}
	return db, nil
}

// GetKV returns "" when the key is absent.
func GetKV(db *sql.DB, key string) (string, error) {
	var v string
	err := db.QueryRow(`SELECT value FROM kv WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return v, err
}

func SetKV(db *sql.DB, key, value string) error {
	_, err := db.Exec(`INSERT INTO kv (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}
