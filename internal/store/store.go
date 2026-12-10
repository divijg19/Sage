package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/divijg19/sage/internal/event"
	_ "modernc.org/sqlite"
)

// timestampLayout is a fixed-width UTC layout. Stored timestamps always use
// it, so SQLite's lexicographic comparisons match chronological order even
// when entries were created in different time zones.
const timestampLayout = "2006-01-02T15:04:05.000000000Z"

// CurrentSchemaVersion is tracked in SQLite's user_version pragma.
//
// v0.9+ is intentionally not backwards compatible with older databases: there
// is no migration path, and an incompatible file is rejected with a clear
// error instead of being rewritten.
const CurrentSchemaVersion = 1

const createEventsTable = `
CREATE TABLE IF NOT EXISTS events (
	seq INTEGER PRIMARY KEY AUTOINCREMENT,
	id TEXT NOT NULL UNIQUE,
	timestamp TEXT NOT NULL,
	project TEXT NOT NULL,
	data TEXT NOT NULL
);`

const createIndexes = `
CREATE INDEX IF NOT EXISTS idx_events_time ON events(timestamp);
CREATE UNIQUE INDEX IF NOT EXISTS idx_events_id ON events(id);
CREATE INDEX IF NOT EXISTS idx_events_project ON events(project);
CREATE INDEX IF NOT EXISTS idx_events_project_seq ON events(project, seq);
CREATE INDEX IF NOT EXISTS idx_events_project_time ON events(project, timestamp);`

const insertEvent = `
INSERT INTO events (id, timestamp, project, data)
VALUES (?, ?, ?, ?);`

// ErrDuplicateEvent is returned by Append when the event ID is already stored.
var ErrDuplicateEvent = errors.New("event already exists")

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("store path is required")
	}

	db, err := sql.Open("sqlite", dataSourceName(path))
	if err != nil {
		return nil, fmt.Errorf("open store %s: %w", path, err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open store %s: %w", path, err)
	}
	if err := ensureSchema(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open store %s: %w", path, err)
	}

	return &Store{db: db}, nil
}

// OpenForInspection opens an existing database without validating or changing
// its schema. It is meant for diagnostics.
func OpenForInspection(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("store path is required")
	}
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}

	params := url.Values{}
	params.Add("_pragma", "busy_timeout(5000)")
	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}

	db, err := sql.Open("sqlite", path+separator+params.Encode())
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// Close releases the underlying database handle.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// IntegrityCheck runs SQLite's integrity check and returns its verdict.
func (s *Store) IntegrityCheck() (string, error) {
	var result string
	if err := s.db.QueryRow(`PRAGMA integrity_check;`).Scan(&result); err != nil {
		return "", err
	}
	return result, nil
}

// SchemaVersion returns the pragma user_version stored in the database.
func (s *Store) SchemaVersion() (int, error) {
	return userVersion(s.db)
}

// JournalMode returns the database journal mode (for example "wal").
func (s *Store) JournalMode() (string, error) {
	var mode string
	if err := s.db.QueryRow(`PRAGMA journal_mode;`).Scan(&mode); err != nil {
		return "", err
	}
	return mode, nil
}

// dataSourceName attaches per-connection pragmas to the DSN. Pragmas executed
// with a plain Exec only apply to one pooled connection, so they must be part
// of the DSN to apply to every connection the pool opens.
func dataSourceName(path string) string {
	params := url.Values{}
	params.Add("_pragma", "busy_timeout(5000)")
	params.Add("_pragma", "journal_mode(WAL)")
	params.Add("_txlock", "immediate")

	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}
	return path + separator + params.Encode()
}

// ensureSchema creates the canonical schema or rejects an older database.
// Creating the table, its indexes and its version is one transaction, and a
// database whose table is already canonical has its version repaired, so a
// crash can never leave a permanently unusable file.
func ensureSchema(db *sql.DB) error {
	exists, err := tableExists(db, "events")
	if err != nil {
		return err
	}

	if exists {
		version, err := userVersion(db)
		if err != nil {
			return err
		}
		if version > CurrentSchemaVersion {
			return incompatibleDatabaseError(version)
		}
		canonical, err := hasCanonicalColumns(db)
		if err != nil {
			return err
		}
		if !canonical {
			return incompatibleDatabaseError(version)
		}
		if _, err := db.Exec(createIndexes); err != nil {
			return err
		}
		return setUserVersion(db, CurrentSchemaVersion)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(createEventsTable); err != nil {
		return err
	}
	if _, err := tx.Exec(createIndexes); err != nil {
		return err
	}
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d;", CurrentSchemaVersion)); err != nil {
		return err
	}
	return tx.Commit()
}

func hasCanonicalColumns(db queryer) (bool, error) {
	for _, column := range []string{"seq", "id", "timestamp", "project", "data"} {
		ok, err := hasColumn(db, "events", column)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, nil
		}
	}
	return true, nil
}

func incompatibleDatabaseError(version int) error {
	return fmt.Errorf("incompatible Sage database (schema v%d, expected v%d): v0.9 does not read older databases. Move it aside to start fresh, for example:\n  mv ~/.sage/sage.db ~/.sage/sage.db.bak", version, CurrentSchemaVersion)
}

func userVersion(db *sql.DB) (int, error) {
	var version int
	if err := db.QueryRow(`PRAGMA user_version;`).Scan(&version); err != nil {
		return 0, err
	}
	return version, nil
}

func setUserVersion(db *sql.DB, version int) error {
	_, err := db.Exec(fmt.Sprintf("PRAGMA user_version = %d;", version))
	return err
}

// queryer is satisfied by both *sql.DB and *sql.Tx.
type queryer interface {
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
	Exec(query string, args ...any) (sql.Result, error)
}

func tableExists(db queryer, table string) (bool, error) {
	row := db.QueryRow(`SELECT 1 FROM sqlite_master WHERE type='table' AND name = ? LIMIT 1;`, table)
	var one int
	if err := row.Scan(&one); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func hasColumn(db queryer, table string, column string) (bool, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%q);", table))
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var cid int
		var name string
		var typ string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

// formatTimestamp renders an instant in the canonical stored layout.
func formatTimestamp(t time.Time) string {
	return t.UTC().Format(timestampLayout)
}

// Append stores an event and returns its assigned seq.
func (s *Store) Append(e event.Event) (int64, error) {
	if err := e.Validate(); err != nil {
		return 0, err
	}
	if e.Kind == "" {
		e.Kind = event.RecordKind
	}

	data, err := json.Marshal(e)
	if err != nil {
		return 0, err
	}

	res, err := s.db.Exec(insertEvent, e.ID, formatTimestamp(e.Timestamp), e.Project, string(data))
	if err != nil {
		if isUniqueConstraintErr(err) {
			return 0, fmt.Errorf("%w: %s", ErrDuplicateEvent, e.ID)
		}
		return 0, err
	}
	seq, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return seq, nil
}

// List returns matching events in insertion (seq) order. With filter.Limit
// set, the most recent matches are returned, still in ascending order.
func (s *Store) List(filter event.Filter) ([]event.Event, error) {
	where, args := eventWhere(filter)
	if filter.Limit > 0 {
		query := "SELECT seq, data FROM (" +
			"SELECT seq, data FROM events" + where + " ORDER BY seq DESC LIMIT ?" +
			") ORDER BY seq ASC"
		return s.queryEvents(query, append(args, filter.Limit)...)
	}
	return s.queryEvents("SELECT seq, data FROM events"+where+" ORDER BY seq ASC", args...)
}

// Latest returns the most recent matching event, or nil when none match.
func (s *Store) Latest(filter event.Filter) (*event.Event, error) {
	where, args := eventWhere(filter)
	return s.getEvent("SELECT seq, data FROM events"+where+" ORDER BY seq DESC LIMIT 1", args...)
}

func eventWhere(filter event.Filter) (string, []any) {
	var conditions []string
	var args []any

	if filter.Project != "" {
		conditions = append(conditions, "project = ?")
		args = append(args, filter.Project)
	}
	if !filter.Since.IsZero() {
		conditions = append(conditions, "timestamp >= ?")
		args = append(args, formatTimestamp(filter.Since))
	}
	if !filter.Until.IsZero() {
		conditions = append(conditions, "timestamp <= ?")
		args = append(args, formatTimestamp(filter.Until))
	}

	if len(conditions) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}

func (s *Store) ListProjects() ([]string, error) {
	rows, err := s.db.Query(`SELECT DISTINCT project FROM events WHERE project IS NOT NULL AND project != '' ORDER BY project ASC;`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) Count() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM events;`).Scan(&n)
	return n, err
}

func (s *Store) GetBySeq(seq int64) (*event.Event, error) {
	return s.getEvent(`
	SELECT seq, data
	FROM events
	WHERE seq = ?
	LIMIT 1
	`, seq)
}

// UpdateTagsBySeq replaces an entry's tags atomically.
func (s *Store) UpdateTagsBySeq(seq int64, tags []string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var raw string
	err = tx.QueryRow(`SELECT data FROM events WHERE seq = ? LIMIT 1;`, seq).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("no entry with id %d", seq)
	}
	if err != nil {
		return err
	}

	var e event.Event
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		return fmt.Errorf("decode entry %d: %w", seq, err)
	}
	e.Tags = tags
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}

	if _, err := tx.Exec(`UPDATE events SET data = ? WHERE seq = ?;`, string(b), seq); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) queryEvents(query string, args ...any) ([]event.Event, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	events := make([]event.Event, 0, 16)
	for rows.Next() {
		var seq int64
		var raw string
		if err := rows.Scan(&seq, &raw); err != nil {
			return nil, err
		}
		e, err := decodeEvent(seq, raw)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return events, nil
}

func (s *Store) getEvent(query string, args ...any) (*event.Event, error) {
	var seq int64
	var raw string
	err := s.db.QueryRow(query, args...).Scan(&seq, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	e, err := decodeEvent(seq, raw)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func decodeEvent(seq int64, raw string) (event.Event, error) {
	var e event.Event
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		return event.Event{}, fmt.Errorf("decode entry %d: %w", seq, err)
	}
	e.Seq = seq
	return e, nil
}

func isUniqueConstraintErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") || strings.Contains(msg, "constraint failed")
}
