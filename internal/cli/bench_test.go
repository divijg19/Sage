package cli

import (
	"fmt"
	"testing"
	"time"

	"github.com/divijg19/sage/internal/event"
)

func benchmarkEvents(n int) []event.Event {
	base := time.Date(2026, 4, 20, 9, 0, 0, 0, time.Local)
	events := make([]event.Event, n)
	for i := range events {
		project := "alpha"
		if i%3 == 0 {
			project = "beta"
		}
		events[i] = event.Event{
			Seq:       int64(i + 1),
			ID:        fmt.Sprintf("evt-%d", i),
			Timestamp: base.Add(time.Duration(i) * time.Minute),
			Project:   project,
			Kind:      event.RecordKind,
			Title:     fmt.Sprintf("Entry %d", i),
			Content:   "Some context about the change\nand a second line",
			Tags:      []string{"auth", "backend"},
		}
	}
	return events
}

func BenchmarkFilterChronicleEvents(b *testing.B) {
	events := benchmarkEvents(2000)
	filters := chronicleFilters{
		Query:   "context",
		Project: "alpha",
		EnabledKinds: map[event.EntryKind]bool{
			event.RecordKind: true,
		},
		EnabledTags: map[string]bool{"auth": true},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = filterChronicleEvents(events, filters)
	}
}

func BenchmarkBuildChronicleRows(b *testing.B) {
	events := benchmarkEvents(2000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = buildChronicleRows(events, nil, nil)
	}
}
