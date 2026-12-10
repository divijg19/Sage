package event

import (
	"cmp"
	"slices"
)

// CompareChronologically orders by timestamp with seq as the tie-breaker.
func CompareChronologically(a, b Event) int {
	if c := a.Timestamp.Compare(b.Timestamp); c != 0 {
		return c
	}
	return cmp.Compare(a.Seq, b.Seq)
}

// SortChronologically returns a copy ordered by timestamp with seq as the
// tie-breaker. Entries are stored in insertion order, but hook events can carry
// older commit timestamps, so display order must not assume seq order.
func SortChronologically(events []Event) []Event {
	ordered := append([]Event(nil), events...)
	slices.SortStableFunc(ordered, CompareChronologically)
	return ordered
}
