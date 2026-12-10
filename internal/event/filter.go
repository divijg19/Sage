package event

import "time"

// Filter narrows an event query. Zero values mean "no restriction".
type Filter struct {
	// Project restricts the result to a single project when non-empty.
	Project string

	// Since and Until are inclusive bounds on the event timestamp.
	Since time.Time
	Until time.Time

	// Limit caps the number of returned events. When set, the most recent
	// matches are selected, but results are still returned in ascending order.
	Limit int
}
