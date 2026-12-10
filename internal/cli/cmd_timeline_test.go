package cli

import (
	"testing"

	"github.com/divijg19/sage/internal/event"
)

func TestEventHasAnyTag_CaseAndWhitespaceInsensitive(t *testing.T) {
	e := event.Event{Tags: []string{" Auth ", "backend"}}
	if !eventHasAnyTag(e, []string{"auth"}) {
		t.Fatalf("expected auth match")
	}
	if eventHasAnyTag(e, []string{"infra"}) {
		t.Fatalf("did not expect infra match")
	}
	if !eventHasAnyTag(event.Event{}, nil) {
		t.Fatalf("empty filter should match everything")
	}
}
