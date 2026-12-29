package state

import (
	"database/sql"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	if directory := filepath.Dir(path); directory != "." {
		if err := os.MkdirAll(directory, 0750); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	store := &Store{db: db}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS rebase_requests (
		repository TEXT NOT NULL,
		pull_request INTEGER NOT NULL,
		head_sha TEXT NOT NULL,
		requested_at DATETIME NOT NULL,
		PRIMARY KEY (repository, pull_request)
	)`); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) LastRequest(repository string, pullRequest int) (time.Time, error) {
	var value time.Time
	err := s.db.QueryRow(`SELECT requested_at FROM rebase_requests WHERE repository = ? AND pull_request = ?`, repository, pullRequest).Scan(&value)
	if err == sql.ErrNoRows {
		return time.Time{}, nil
	}
	return value, err
}

func (s *Store) RecordRequest(repository string, pullRequest int, headSHA string, requestedAt time.Time) error {
	_, err := s.db.Exec(`INSERT INTO rebase_requests (repository, pull_request, head_sha, requested_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(repository, pull_request) DO UPDATE SET head_sha = excluded.head_sha, requested_at = excluded.requested_at`, repository, pullRequest, headSHA, requestedAt)
	return err
}
