package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/divijg19/sage/internal/event"
)

func TestEventJSON_SummaryAndDetail(t *testing.T) {
	e := event.Event{
		Seq:       3,
		ID:        "evt-3",
		Timestamp: time.Date(2026, 4, 20, 9, 0, 0, 0, time.UTC),
		Project:   "alpha",
		Kind:      event.DecisionKind,
		Title:     "  Choose WAL  ",
		Content:   "Durability first",
		Tags:      []string{"storage"},
		Metadata:  map[string]string{"k": "v"},
	}

	summary := eventSummaryJSON(e)
	if summary.Seq != 3 || summary.Kind != "decision" {
		t.Fatalf("unexpected summary identity: %+v", summary)
	}
	if summary.Title != "Choose WAL" {
		t.Fatalf("expected display title, got %q", summary.Title)
	}
	if summary.Content != "" || summary.Metadata != nil {
		t.Fatalf("summary should omit content and metadata: %+v", summary)
	}

	detail := eventDetailJSON(e)
	if detail.Title != e.Title || detail.Content != e.Content || detail.Metadata["k"] != "v" {
		t.Fatalf("unexpected detail: %+v", detail)
	}
}

func TestWriteJSON_IndentedOutput(t *testing.T) {
	out := captureStdout(t, func() {
		if err := writeJSON(map[string]int{"n": 1}); err != nil {
			t.Fatalf("writeJSON: %v", err)
		}
	})

	if !strings.Contains(out, `"n": 1`) {
		t.Fatalf("expected indented JSON, got %q", out)
	}
}
