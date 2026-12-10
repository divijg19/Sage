package cli

import (
	"encoding/json"
	"os"
	"strings"
	"time"

	"github.com/divijg19/sage/internal/event"
)

// eventJSON is the scriptable representation of an entry. event.Event hides
// Seq from JSON because it is assigned by the store, so expose it explicitly.
type eventJSON struct {
	Seq       int64             `json:"seq"`
	ID        string            `json:"id"`
	Timestamp time.Time         `json:"timestamp"`
	Project   string            `json:"project"`
	Kind      string            `json:"kind"`
	Title     string            `json:"title"`
	Content   string            `json:"content,omitempty"`
	Tags      []string          `json:"tags,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

func eventSummaryJSON(e event.Event) eventJSON {
	kind := string(e.Kind)
	if kind == "" {
		kind = string(event.RecordKind)
	}
	return eventJSON{
		Seq:       e.Seq,
		ID:        e.ID,
		Timestamp: e.Timestamp,
		Project:   e.Project,
		Kind:      kind,
		Title:     strings.TrimSpace(e.Title),
		Tags:      e.Tags,
	}
}

func eventDetailJSON(e event.Event) eventJSON {
	out := eventSummaryJSON(e)
	out.Title = e.Title
	out.Content = e.Content
	out.Metadata = e.Metadata
	return out
}

func writeJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
