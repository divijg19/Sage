package cli

import (
	"testing"
	"time"
)

func TestParseTime_Formats(t *testing.T) {
	exact, err := parseTime("2026-01-09T21:30:00+05:30")
	if err != nil {
		t.Fatalf("parseTime RFC3339: %v", err)
	}
	if want := time.Date(2026, 1, 9, 21, 30, 0, 0, time.FixedZone("", 5*3600+1800)); !exact.Equal(want) {
		t.Fatalf("expected %s, got %s", want, exact)
	}

	local, err := parseTime("2026-01-09T21:30")
	if err != nil {
		t.Fatalf("parseTime local datetime: %v", err)
	}
	if want := time.Date(2026, 1, 9, 21, 30, 0, 0, time.Local); !local.Equal(want) {
		t.Fatalf("expected %s, got %s", want, local)
	}

	spaced, err := parseTime("2026-01-09 21:30")
	if err != nil {
		t.Fatalf("parseTime spaced datetime: %v", err)
	}
	if !spaced.Equal(local) {
		t.Fatalf("expected spaced form to match T form, got %s", spaced)
	}
}

func TestParseTime_DateOnlyMeansEndOfDay(t *testing.T) {
	got, err := parseTime("2026-01-09")
	if err != nil {
		t.Fatalf("parseTime: %v", err)
	}

	y, mo, d := got.Date()
	if y != 2026 || mo != time.January || d != 9 {
		t.Fatalf("expected 2026-01-09, got %s", got)
	}
	want := time.Date(2026, 1, 10, 0, 0, 0, 0, time.Local).Add(-time.Nanosecond)
	if !got.Equal(want) {
		t.Fatalf("expected end of day %s, got %s", want, got)
	}
}

func TestParseTime_Invalid(t *testing.T) {
	for _, input := range []string{"", "nope", "2026-13-40"} {
		if _, err := parseTime(input); err == nil {
			t.Fatalf("expected error for %q", input)
		}
	}
}
