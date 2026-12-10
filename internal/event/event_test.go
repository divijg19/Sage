package event

import (
	"testing"
	"time"
)

func TestSortChronologically_BackdatedSeq(t *testing.T) {
	events := []Event{
		{Seq: 1, Timestamp: time.Date(2026, 4, 20, 10, 0, 0, 0, time.UTC)},
		{Seq: 3, Timestamp: time.Date(2026, 4, 19, 9, 0, 0, 0, time.UTC)},
		{Seq: 2, Timestamp: time.Date(2026, 4, 20, 10, 0, 0, 0, time.UTC)},
	}

	ordered := SortChronologically(events)

	if ordered[0].Seq != 3 {
		t.Fatalf("expected backdated event first, got seq %d", ordered[0].Seq)
	}
	if ordered[1].Seq != 1 || ordered[2].Seq != 2 {
		t.Fatalf("expected seq tie-break order, got %d,%d", ordered[1].Seq, ordered[2].Seq)
	}
	if events[0].Seq != 1 || events[1].Seq != 3 {
		t.Fatalf("expected input to stay untouched, got %#v", events)
	}
}
