package cli

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/divijg19/sage/internal/event"
)

func doctorCheckNamed(checks []doctorCheck, name string) doctorCheck {
	for _, check := range checks {
		if check.Name == name {
			return check
		}
	}
	return doctorCheck{}
}

func TestRunDoctorChecks_FreshHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("EDITOR", "")
	t.Setenv("SAGE_EDITOR", "")

	checks := runDoctorChecks("")
	for _, check := range checks {
		if check.Status == doctorFail {
			t.Fatalf("fresh home should not fail: %+v", check)
		}
	}
	if got := doctorCheckNamed(checks, "database").Detail; !strings.Contains(got, "not initialized") {
		t.Fatalf("unexpected database detail: %q", got)
	}
}

func TestRunDoctorChecks_InitializedStore(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	s, err := openGlobalStore()
	if err != nil {
		t.Fatalf("openGlobalStore: %v", err)
	}
	if _, err := s.Append(event.Event{
		ID:        "evt-1",
		Timestamp: time.Now(),
		Kind:      event.RecordKind,
		Project:   "p",
		Title:     "t",
	}); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	db := doctorCheckNamed(runDoctorChecks(""), "database")
	if db.Status != doctorOK {
		t.Fatalf("expected database check to pass, got %+v", db)
	}
	for _, want := range []string{"1 entries", "schema v1", "wal"} {
		if !strings.Contains(db.Detail, want) {
			t.Fatalf("expected %q in database detail %q", want, db.Detail)
		}
	}
}

func TestRunDoctorChecks_IncompatibleSchemaBeatsJournalWarning(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir := filepath.Join(home, ".sage")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "sage.db"))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE events (seq INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL UNIQUE, timestamp TEXT NOT NULL, project TEXT NOT NULL, data TEXT NOT NULL);`); err != nil {
		t.Fatalf("create table: %v", err)
	}
	if _, err := db.Exec(`PRAGMA user_version = 99;`); err != nil {
		t.Fatalf("set version: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	dbCheck := doctorCheckNamed(runDoctorChecks(""), "database")
	if dbCheck.Status != doctorFail {
		t.Fatalf("expected incompatible schema to stay a failure, got %+v", dbCheck)
	}
}

func TestRunDoctorChecks_InvalidConfigFails(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir := filepath.Join(home, ".sage")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{not json"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg := doctorCheckNamed(runDoctorChecks(""), "config")
	if cfg.Status != doctorFail {
		t.Fatalf("expected invalid config to fail, got %+v", cfg)
	}
}
