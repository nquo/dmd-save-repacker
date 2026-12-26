package storage

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db  *sql.DB
	ttl time.Duration
}

type Session struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
	JSON     string `json:"json"`
}

func Open(path string, ttl time.Duration) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`
		PRAGMA journal_mode = WAL;
		PRAGMA busy_timeout = 5000;
		CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			filename TEXT NOT NULL,
			original_save BLOB NOT NULL,
			edited_json TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		);
		CREATE INDEX IF NOT EXISTS sessions_updated_at ON sessions(updated_at);
	` + statsSchema)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db, ttl: ttl}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Create(ctx context.Context, name string, original, raw []byte) (string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	random[6] = random[6]&0x0f | 0x40
	random[8] = random[8]&0x3f | 0x80
	id := fmt.Sprintf("%x-%x-%x-%x-%x", random[:4], random[4:6], random[6:8], random[8:10], random[10:])
	now := time.Now()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, "INSERT INTO sessions VALUES (?, ?, ?, ?, ?, ?)", id, name, original, string(raw), now.Unix(), now.Unix())
	if err != nil {
		return "", err
	}
	if err := recordActivity(ctx, tx, Upload, now); err != nil {
		return "", err
	}
	var metadata struct {
		Version json.RawMessage
	}
	if json.Unmarshal(raw, &metadata) == nil {
		if version, err := strconv.ParseInt(string(metadata.Version), 10, 64); err == nil && version >= 0 && version <= 2147483647 {
			_, err = tx.ExecContext(ctx, "INSERT INTO save_versions VALUES (?, 1) ON CONFLICT(version) DO UPDATE SET uploads = uploads + 1", version)
			if err != nil {
				return "", err
			}
		}
	}
	return id, tx.Commit()
}

func (s *Store) Get(ctx context.Context, id string) (Session, error) {
	var session Session
	err := s.db.QueryRowContext(ctx, "SELECT id, filename, edited_json FROM sessions WHERE id = ? AND updated_at > ?", id, time.Now().Add(-s.ttl).Unix()).Scan(&session.ID, &session.Filename, &session.JSON)
	return session, err
}

func (s *Store) Update(ctx context.Context, id string, raw []byte) error {
	now := time.Now()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "UPDATE sessions SET edited_json = ?, updated_at = ? WHERE id = ? AND updated_at > ?", string(raw), now.Unix(), id, now.Add(-s.ttl).Unix())
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return sql.ErrNoRows
	}
	if err := recordActivity(ctx, tx, Edit, now); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) GetForDownload(ctx context.Context, id string) (Session, []byte, error) {
	var session Session
	var original []byte
	err := s.db.QueryRowContext(ctx, "SELECT id, filename, edited_json, original_save FROM sessions WHERE id = ? AND updated_at > ?", id, time.Now().Add(-s.ttl).Unix()).Scan(&session.ID, &session.Filename, &session.JSON, &original)
	return session, original, err
}

func (s *Store) Cleanup(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE updated_at <= ?", time.Now().Add(-s.ttl).Unix())
	return err
}
