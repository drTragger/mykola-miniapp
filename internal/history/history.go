// Package history keeps down-sampled time series in SQLite.
package history

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

const (
	sampleInterval = 5 * time.Minute
	retention      = 30 * 24 * time.Hour
	// DefaultLimit covers one day.
	DefaultLimit = 288
	MaxLimit     = 2000
)

// Stamp is the time of a point. Embed it in the point type.
type Stamp struct {
	Timestamp int64  `json:"timestamp"`
	Time      string `json:"time"`
}

// Column maps a table column to a field of the point type P.
type Column[P any] struct {
	Name  string
	Type  string
	Field func(*P) any // pointer to the field
}

type Store[P any] struct {
	db         *sql.DB
	table      string
	columns    []Column[P]
	stamp      func(*P) *Stamp
	lastBucket int64
}

// Open creates the table when needed. table and columns come from code, never from user input.
func Open[P any](path, table string, stamp func(*P) *Stamp, columns []Column[P]) (*Store[P], error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create history dir: %w", err)
	}

	db, err := sql.Open("sqlite3", path+"?_busy_timeout=5000&_journal_mode=WAL&_synchronous=NORMAL")
	if err != nil {
		return nil, fmt.Errorf("open history: %w", err)
	}
	db.SetMaxOpenConns(1)

	definitions := make([]string, len(columns))
	for i, c := range columns {
		definitions[i] = c.Name + " " + c.Type + " NOT NULL DEFAULT 0"
	}
	schema := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %[1]s (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			sample_bucket INTEGER NOT NULL UNIQUE,
			collected_at INTEGER NOT NULL,
			%[2]s
		);
		CREATE INDEX IF NOT EXISTS idx_%[1]s_collected_at ON %[1]s (collected_at);`,
		table, strings.Join(definitions, ", "))
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("create %s: %w", table, err)
	}

	return &Store[P]{db: db, table: table, columns: columns, stamp: stamp}, nil
}

func (s *Store[P]) Close() error { return s.db.Close() }

// Add stores the first point of every sample interval and drops the rest.
// It must not be called concurrently.
func (s *Store[P]) Add(at time.Time, point P) error {
	bucket := at.Truncate(sampleInterval).Unix()
	if bucket == s.lastBucket {
		return nil
	}

	args := []any{bucket, at.Unix()}
	for _, c := range s.columns {
		args = append(args, c.Field(&point))
	}
	query := fmt.Sprintf(`INSERT OR IGNORE INTO %s (sample_bucket, collected_at, %s) VALUES (?, ?%s)`,
		s.table, s.columnList(), strings.Repeat(", ?", len(s.columns)))
	if _, err := s.db.Exec(query, args...); err != nil {
		return fmt.Errorf("insert into %s: %w", s.table, err)
	}
	s.lastBucket = bucket

	if _, err := s.db.Exec(`DELETE FROM `+s.table+` WHERE collected_at < ?`, at.Add(-retention).Unix()); err != nil {
		return fmt.Errorf("clean up %s: %w", s.table, err)
	}
	return nil
}

// Recent returns up to limit latest points, oldest first. A limit outside 1..MaxLimit is corrected.
func (s *Store[P]) Recent(limit int) ([]P, error) {
	if limit <= 0 {
		limit = DefaultLimit
	}
	limit = min(limit, MaxLimit)

	rows, err := s.db.Query(fmt.Sprintf(`SELECT collected_at, %s FROM %s ORDER BY collected_at DESC LIMIT ?`,
		s.columnList(), s.table), limit)
	if err != nil {
		return nil, fmt.Errorf("query %s: %w", s.table, err)
	}
	defer rows.Close()

	points := []P{}
	for rows.Next() {
		var p P
		stamp := s.stamp(&p)
		dest := []any{&stamp.Timestamp}
		for _, c := range s.columns {
			dest = append(dest, c.Field(&p))
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, fmt.Errorf("scan %s: %w", s.table, err)
		}
		stamp.Time = time.Unix(stamp.Timestamp, 0).Format("15:04")
		points = append(points, p)
	}
	slices.Reverse(points)
	return points, rows.Err()
}

func (s *Store[P]) columnList() string {
	names := make([]string, len(s.columns))
	for i, c := range s.columns {
		names[i] = c.Name
	}
	return strings.Join(names, ", ")
}
