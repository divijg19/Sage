package store

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/divijg19/sage/internal/event"
	_ "modernc.org/sqlite"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "sage.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestStore_AppendListLatest(t *testing.T) {
	s := openTestStore(t)
	base := time.Date(2026, 1, 9, 10, 0, 0, 0, time.UTC)

	e1 := event.Event{ID: "1", Timestamp: base.Add(time.Minute), Project: "proj", Kind: event.RecordKind, Title: "t1", Content: "c1", Tags: []string{"a"}}
	e2 := event.Event{ID: "2", Timestamp: base.Add(2 * time.Minute), Project: "proj", Kind: event.DecisionKind, Title: "t2", Content: "c2", Tags: []string{"b"}}

	for _, e := range []event.Event{e1, e2} {
		if _, err := s.Append(e); err != nil {
			t.Fatalf("Append %s: %v", e.ID, err)
		}
	}

	all, err := s.List(event.Filter{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("expected 2 events, got %d", len(all))
	}
	if all[0].Seq != 1 || all[1].Seq != 2 {
		t.Fatalf("expected seq 1,2 got %d,%d", all[0].Seq, all[1].Seq)
	}

	latest, err := s.Latest(event.Filter{})
	if err != nil {
		t.Fatalf("Latest: %v", err)
	}
	if latest == nil || latest.ID != "2" || latest.Title != "t2" {
		t.Fatalf("unexpected latest event: %#v", latest)
	}

	if err := s.UpdateTagsBySeq(1, []string{"x", "y"}); err != nil {
		t.Fatalf("UpdateTagsBySeq: %v", err)
	}
	g, err := s.GetBySeq(1)
	if err != nil {
		t.Fatalf("GetBySeq: %v", err)
	}
	if g == nil || len(g.Tags) != 2 || g.Tags[0] != "x" || g.Tags[1] != "y" {
		t.Fatalf("expected updated tags [x y], got %#v", g)
	}
}

func TestStore_Latest_Empty(t *testing.T) {
	s := openTestStore(t)

	latest, err := s.Latest(event.Filter{})
	if err != nil {
		t.Fatalf("Latest: %v", err)
	}
	if latest != nil {
		t.Fatalf("expected nil latest on empty store")
	}
}

func TestStore_AppendReturnsSeq(t *testing.T) {
	s := openTestStore(t)
	base := time.Date(2026, 1, 9, 10, 0, 0, 0, time.UTC)

	for want := int64(1); want <= 3; want++ {
		seq, err := s.Append(event.Event{ID: string(rune('a' + want)), Timestamp: base, Kind: event.RecordKind, Project: "p"})
		if err != nil {
			t.Fatalf("Append: %v", err)
		}
		if seq != want {
			t.Fatalf("expected seq %d, got %d", want, seq)
		}
	}
}

func TestStore_TimestampsStoredAsFixedWidthUTC(t *testing.T) {
	s := openTestStore(t)
	ist := time.FixedZone("IST", 5*3600+1800)
	ts := time.Date(2026, 1, 1, 10, 0, 0, 0, ist)

	if _, err := s.Append(event.Event{ID: "e1", Timestamp: ts, Kind: event.RecordKind, Project: "p"}); err != nil {
		t.Fatalf("Append: %v", err)
	}

	var raw string
	if err := s.db.QueryRow(`SELECT timestamp FROM events WHERE id = ?;`, "e1").Scan(&raw); err != nil {
		t.Fatalf("query timestamp: %v", err)
	}
	want := "2026-01-01T04:30:00.000000000Z"
	if raw != want {
		t.Fatalf("expected normalized timestamp %q, got %q", want, raw)
	}
}

func TestStore_ListUntil_RespectsOffsets(t *testing.T) {
	s := openTestStore(t)
	ist := time.FixedZone("IST", 5*3600+1800)

	early := event.Event{ID: "early", Timestamp: time.Date(2026, 1, 1, 10, 0, 0, 0, ist), Kind: event.RecordKind, Project: "p", Title: "early"}
	late := event.Event{ID: "late", Timestamp: time.Date(2026, 1, 1, 5, 0, 0, 0, time.UTC), Kind: event.RecordKind, Project: "p", Title: "late"}
	for _, e := range []event.Event{early, late} {
		if _, err := s.Append(e); err != nil {
			t.Fatalf("Append %s: %v", e.ID, err)
		}
	}

	// 04:45Z is after the IST event (04:30Z) but before the UTC event (05:00Z).
	got, err := s.List(event.Filter{Until: time.Date(2026, 1, 1, 4, 45, 0, 0, time.UTC)})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 1 || got[0].ID != "early" {
		t.Fatalf("expected only the early event, got %#v", got)
	}

	got, err = s.List(event.Filter{Until: time.Date(2026, 1, 1, 5, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected both events at 05:00Z, got %d", len(got))
	}
}

func TestStore_ListFilter(t *testing.T) {
	s := openTestStore(t)
	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	entries := []event.Event{
		{ID: "a", Timestamp: base.Add(-2 * time.Hour), Project: "alpha"},
		{ID: "b", Timestamp: base, Project: "alpha"},
		{ID: "c", Timestamp: base.Add(2 * time.Hour), Project: "beta"},
		{ID: "d", Timestamp: base.Add(4 * time.Hour), Project: "alpha"},
	}
	for _, e := range entries {
		e.Kind = event.RecordKind
		if _, err := s.Append(e); err != nil {
			t.Fatalf("Append %s: %v", e.ID, err)
		}
	}

	cases := []struct {
		name   string
		filter event.Filter
		want   []string
	}{
		{"project", event.Filter{Project: "alpha"}, []string{"a", "b", "d"}},
		{"range", event.Filter{Project: "alpha", Since: base, Until: base.Add(3 * time.Hour)}, []string{"b"}},
		{"until", event.Filter{Until: base}, []string{"a", "b"}},
		{"limit keeps most recent", event.Filter{Project: "alpha", Limit: 2}, []string{"b", "d"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := s.List(c.filter)
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			ids := make([]string, len(got))
			for i, e := range got {
				ids[i] = e.ID
			}
			if strings.Join(ids, ",") != strings.Join(c.want, ",") {
				t.Fatalf("expected %v, got %v", c.want, ids)
			}
		})
	}
}

func TestStore_QueryVariants(t *testing.T) {
	s := openTestStore(t)
	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	for _, e := range []event.Event{
		{ID: "a1", Timestamp: base.Add(time.Minute), Project: "alpha", Kind: event.RecordKind},
		{ID: "a2", Timestamp: base.Add(2 * time.Minute), Project: "alpha", Kind: event.DecisionKind},
		{ID: "b1", Timestamp: base.Add(3 * time.Minute), Project: "beta", Kind: event.RecordKind},
	} {
		if _, err := s.Append(e); err != nil {
			t.Fatalf("Append %s: %v", e.ID, err)
		}
	}

	projects, err := s.ListProjects()
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}
	if len(projects) != 2 || projects[0] != "alpha" || projects[1] != "beta" {
		t.Fatalf("unexpected projects: %#v", projects)
	}

	latest, err := s.Latest(event.Filter{Project: "alpha"})
	if err != nil {
		t.Fatalf("Latest: %v", err)
	}
	if latest == nil || latest.ID != "a2" {
		t.Fatalf("unexpected latest alpha: %#v", latest)
	}

	missing, err := s.GetBySeq(99)
	if err != nil {
		t.Fatalf("GetBySeq missing: %v", err)
	}
	if missing != nil {
		t.Fatalf("expected nil for missing seq, got %#v", missing)
	}
	if err := s.UpdateTagsBySeq(99, []string{"x"}); err == nil {
		t.Fatalf("expected error updating a missing entry")
	}
}

func TestStore_OpenForInspection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sage.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := s.Append(event.Event{ID: "i1", Timestamp: time.Now(), Kind: event.RecordKind, Project: "p"}); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	inspected, err := OpenForInspection(path)
	if err != nil {
		t.Fatalf("OpenForInspection: %v", err)
	}
	defer func() { _ = inspected.Close() }()

	if integrity, err := inspected.IntegrityCheck(); err != nil || integrity != "ok" {
		t.Fatalf("integrity check: %q, %v", integrity, err)
	}
	if version, err := inspected.SchemaVersion(); err != nil || version != CurrentSchemaVersion {
		t.Fatalf("schema version: %d, %v", version, err)
	}
	if mode, err := inspected.JournalMode(); err != nil || mode != "wal" {
		t.Fatalf("journal mode: %q, %v", mode, err)
	}
	if count, err := inspected.Count(); err != nil || count != 1 {
		t.Fatalf("count: %d, %v", count, err)
	}

	if _, err := OpenForInspection(filepath.Join(dir, "missing.db")); err == nil {
		t.Fatalf("expected error inspecting a missing database")
	}
}

func TestStore_IncompatibleDatabase(t *testing.T) {
	t.Run("legacy table", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "old.db")
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatalf("sql.Open: %v", err)
		}
		if _, err := db.Exec(`
		CREATE TABLE events (
			id TEXT NOT NULL UNIQUE,
			timestamp TEXT NOT NULL,
			type TEXT NOT NULL,
			project TEXT NOT NULL,
			data TEXT NOT NULL
		);`); err != nil {
			t.Fatalf("create legacy table: %v", err)
		}
		if err := db.Close(); err != nil {
			t.Fatalf("close: %v", err)
		}

		_, err = Open(path)
		if err == nil {
			t.Fatalf("expected an incompatible database error")
		}
		if !strings.Contains(err.Error(), "incompatible") {
			t.Fatalf("expected an actionable incompatibility message, got: %v", err)
		}
	})

	t.Run("future schema version", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "future.db")
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatalf("sql.Open: %v", err)
		}
		if _, err := db.Exec(createEventsTable); err != nil {
			t.Fatalf("create table: %v", err)
		}
		if _, err := db.Exec(`PRAGMA user_version = 99;`); err != nil {
			t.Fatalf("set user_version: %v", err)
		}
		if err := db.Close(); err != nil {
			t.Fatalf("close: %v", err)
		}

		_, err = Open(path)
		if err == nil || !strings.Contains(err.Error(), "incompatible") {
			t.Fatalf("expected an incompatible schema error, got: %v", err)
		}
	})
}

func TestStore_ReopenCanonicalSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sage.db")

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := s.Append(event.Event{ID: "keep", Timestamp: time.Now(), Kind: event.RecordKind, Project: "p"}); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Reopening goes through the column verification path.
	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("Open (reopen): %v", err)
	}
	defer func() { _ = reopened.Close() }()

	events, err := reopened.List(event.Filter{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(events) != 1 || events[0].ID != "keep" {
		t.Fatalf("unexpected events after reopen: %#v", events)
	}
}

func TestStore_RepairsMissingSchemaVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sage.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	if _, err := db.Exec(createEventsTable); err != nil {
		t.Fatalf("create table: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open should repair a canonical table with version 0: %v", err)
	}
	defer func() { _ = s.Close() }()

	version, err := s.SchemaVersion()
	if err != nil || version != CurrentSchemaVersion {
		t.Fatalf("expected repaired version %d, got %d (%v)", CurrentSchemaVersion, version, err)
	}
}

func TestStore_AppendDuplicate(t *testing.T) {
	s := openTestStore(t)
	e := event.Event{ID: "same", Timestamp: time.Now(), Kind: event.RecordKind, Project: "p"}
	if _, err := s.Append(e); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if _, err := s.Append(e); !errors.Is(err, ErrDuplicateEvent) {
		t.Fatalf("expected ErrDuplicateEvent, got %v", err)
	}
}

func TestStore_AppendValidation(t *testing.T) {
	s := openTestStore(t)
	now := time.Now()

	for name, e := range map[string]event.Event{
		"missing id":        {Timestamp: now},
		"missing timestamp": {ID: "x"},
		"unknown kind":      {ID: "x", Timestamp: now, Kind: "bogus"},
	} {
		if _, err := s.Append(e); err == nil {
			t.Fatalf("%s: expected validation error", name)
		}
	}

	seq, err := s.Append(event.Event{ID: "ok", Timestamp: now})
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	saved, err := s.GetBySeq(seq)
	if err != nil {
		t.Fatalf("GetBySeq: %v", err)
	}
	if saved == nil || saved.Kind != event.RecordKind {
		t.Fatalf("expected empty kind to default to record, got %#v", saved)
	}
}

func TestStore_OpenErrorsAndNilClose(t *testing.T) {
	if _, err := Open("  "); err == nil {
		t.Fatalf("expected an error for an empty path")
	}

	var nilStore *Store
	if err := nilStore.Close(); err != nil {
		t.Fatalf("expected nil Close to be a no-op, got %v", err)
	}
}

func TestStore_ConcurrentAppends(t *testing.T) {
	s := openTestStore(t)

	const workers = 8
	const perWorker = 5
	var wg sync.WaitGroup
	errs := make(chan error, workers*perWorker)

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				e := event.Event{
					ID:        fmt.Sprintf("w%d-%d", w, i),
					Timestamp: time.Now(),
					Kind:      event.RecordKind,
					Project:   "p",
				}
				if _, err := s.Append(e); err != nil {
					errs <- err
				}
			}
		}(w)
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Fatalf("concurrent append: %v", err)
	}

	count, err := s.Count()
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	if count != workers*perWorker {
		t.Fatalf("expected %d events, got %d", workers*perWorker, count)
	}
}
