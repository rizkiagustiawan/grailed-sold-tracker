package main

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

// Store wraps SQLite operations.
type Store struct {
	db *sql.DB
}

// NewStore opens/creates the SQLite database.
func NewStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}
	if err := initSchema(db); err != nil {
		return nil, fmt.Errorf("init schema: %w", err)
	}
	return &Store{db: db}, nil
}

func initSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS listings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		grailed_id TEXT UNIQUE NOT NULL,
		title TEXT,
		designers TEXT,
		category TEXT,
		sold_price REAL,
		sold_at DATETIME,
		size TEXT,
		condition TEXT,
		seller TEXT,
		url TEXT,
		fetched_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_sold_at ON listings(sold_at);
	`
	_, err := db.Exec(schema)
	return err
}

// UpsertListings inserts or updates listings in SQLite.
func (s *Store) UpsertListings(listings []Listing) (int, error) {
	stmt, err := s.db.Prepare(`
		INSERT OR REPLACE INTO listings (grailed_id, title, designers, category, sold_price, sold_at, size, condition, seller, url)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return 0, fmt.Errorf("prepare stmt: %w", err)
	}
	defer stmt.Close()

	inserted := 0
	for _, l := range listings {
		designers := strings.Join(l.Designers, ", ")
		_, err := stmt.Exec(
			l.GrailedID,
			l.Title,
			designers,
			l.Category,
			l.SoldPrice,
			l.SoldAt,
			l.Size,
			l.Condition,
			l.Seller,
			l.URL,
		)
		if err != nil {
			return inserted, fmt.Errorf("insert %s: %w", l.GrailedID, err)
		}
		inserted++
	}
	return inserted, nil
}

// Close closes the database connection.
func (s *Store) Close() error {
	return s.db.Close()
}
