package storage

import (
	"context"
	"database/sql"
	"time"
)

const statsSchema = `
	CREATE TABLE IF NOT EXISTS daily_stats (
		day TEXT PRIMARY KEY,
		uploads INTEGER NOT NULL DEFAULT 0,
		downloads INTEGER NOT NULL DEFAULT 0,
		edits INTEGER NOT NULL DEFAULT 0,
		upload_errors INTEGER NOT NULL DEFAULT 0,
		session_opens INTEGER NOT NULL DEFAULT 0,
		last_activity INTEGER NOT NULL
	);
	CREATE TABLE IF NOT EXISTS stats_meta (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		started_at INTEGER NOT NULL
	);
	INSERT OR IGNORE INTO stats_meta VALUES (1, unixepoch());
	CREATE TABLE IF NOT EXISTS save_versions (
		version INTEGER PRIMARY KEY,
		uploads INTEGER NOT NULL
	);
`

type Activity string

const (
	Upload      Activity = "upload"
	Download    Activity = "download"
	Edit        Activity = "edit"
	UploadError Activity = "upload_error"
	SessionOpen Activity = "session_open"
)

type Counters struct {
	Uploads      int64 `json:"uploads"`
	Downloads    int64 `json:"downloads"`
	Edits        int64 `json:"edits"`
	UploadErrors int64 `json:"upload_errors"`
	SessionOpens int64 `json:"session_opens"`
}

type DailyStats struct {
	Day string `json:"day"`
	Counters
}

type VersionStats struct {
	Version int64 `json:"version"`
	Uploads int64 `json:"uploads"`
}

type Stats struct {
	Totals         Counters       `json:"totals"`
	ActiveSessions int64          `json:"active_sessions"`
	LastActivity   *int64         `json:"last_activity"`
	TrackingSince  int64          `json:"tracking_since"`
	DatabaseBytes  int64          `json:"database_bytes"`
	Daily          []DailyStats   `json:"daily"`
	Versions       []VersionStats `json:"versions"`
}

type statsExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func recordActivity(ctx context.Context, db statsExecutor, activity Activity, now time.Time) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO daily_stats (day, uploads, downloads, edits, upload_errors, session_opens, last_activity)
		VALUES (?, ? = 'upload', ? = 'download', ? = 'edit', ? = 'upload_error', ? = 'session_open', ?)
		ON CONFLICT(day) DO UPDATE SET
			uploads = uploads + excluded.uploads,
			downloads = downloads + excluded.downloads,
			edits = edits + excluded.edits,
			upload_errors = upload_errors + excluded.upload_errors,
			session_opens = session_opens + excluded.session_opens,
			last_activity = MAX(last_activity, excluded.last_activity)
	`, now.UTC().Format(time.DateOnly), activity, activity, activity, activity, activity, now.Unix())
	return err
}

func (s *Store) RecordActivity(ctx context.Context, activity Activity) error {
	return recordActivity(ctx, s.db, activity, time.Now())
}

func (s *Store) Stats(ctx context.Context) (Stats, error) {
	result := Stats{Daily: []DailyStats{}, Versions: []VersionStats{}}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(uploads), 0), COALESCE(SUM(downloads), 0),
			COALESCE(SUM(edits), 0), COALESCE(SUM(upload_errors), 0),
			COALESCE(SUM(session_opens), 0), MAX(last_activity)
		FROM daily_stats
	`).Scan(&result.Totals.Uploads, &result.Totals.Downloads, &result.Totals.Edits,
		&result.Totals.UploadErrors, &result.Totals.SessionOpens, &result.LastActivity)
	if err != nil {
		return result, err
	}
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM sessions WHERE updated_at > ?", now.Add(-s.ttl).Unix()).Scan(&result.ActiveSessions); err != nil {
		return result, err
	}
	if err := tx.QueryRowContext(ctx, "SELECT started_at FROM stats_meta WHERE id = 1").Scan(&result.TrackingSince); err != nil {
		return result, err
	}
	if err := tx.QueryRowContext(ctx, "SELECT page_count * page_size FROM pragma_page_count(), pragma_page_size()").Scan(&result.DatabaseBytes); err != nil {
		return result, err
	}

	firstDay := now.AddDate(0, 0, -29)
	rows, err := tx.QueryContext(ctx, "SELECT day, uploads, downloads, edits, upload_errors, session_opens FROM daily_stats WHERE day >= ? ORDER BY day", firstDay.Format(time.DateOnly))
	if err != nil {
		return result, err
	}
	defer rows.Close()
	byDay := make(map[string]DailyStats)
	for rows.Next() {
		var day DailyStats
		if err := rows.Scan(&day.Day, &day.Uploads, &day.Downloads, &day.Edits, &day.UploadErrors, &day.SessionOpens); err != nil {
			return result, err
		}
		byDay[day.Day] = day
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	rows.Close()
	for day := firstDay; !day.After(now); day = day.AddDate(0, 0, 1) {
		key := day.Format(time.DateOnly)
		entry := byDay[key]
		entry.Day = key
		result.Daily = append(result.Daily, entry)
	}

	versions, err := tx.QueryContext(ctx, "SELECT version, uploads FROM save_versions ORDER BY uploads DESC, version DESC")
	if err != nil {
		return result, err
	}
	defer versions.Close()
	for versions.Next() {
		var version VersionStats
		if err := versions.Scan(&version.Version, &version.Uploads); err != nil {
			return result, err
		}
		result.Versions = append(result.Versions, version)
	}
	if err := versions.Err(); err != nil {
		return result, err
	}
	versions.Close()
	return result, tx.Commit()
}
