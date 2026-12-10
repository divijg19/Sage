package cli

import (
	"testing"

	"github.com/divijg19/sage/internal/entryflow"
)

func TestAddStatusMessage(t *testing.T) {
	cases := map[entryflow.Status]string{
		entryflow.StatusSaved:     "entry recorded",
		entryflow.StatusCanceled:  "canceled; nothing saved",
		entryflow.StatusUnchanged: "no changes; nothing saved",
		entryflow.StatusEmpty:     "nothing meaningful to save",
		entryflow.StatusDuplicate: "duplicate of the latest entry; skipped",
	}
	for status, want := range cases {
		if got := addStatusMessage(status); got != want {
			t.Fatalf("addStatusMessage(%q) = %q, want %q", status, got, want)
		}
	}
}
