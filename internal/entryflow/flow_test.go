package entryflow

import (
	"strings"
	"testing"
	"time"

	"github.com/divijg19/sage/internal/event"
)

type stubStore struct {
	events []event.Event
}

func (s *stubStore) Append(e event.Event) (int64, error) {
	e.Seq = int64(len(s.events) + 1)
	s.events = append(s.events, e)
	return e.Seq, nil
}

func (s *stubStore) Latest(filter event.Filter) (*event.Event, error) {
	for i := len(s.events) - 1; i >= 0; i-- {
		if filter.Project == "" || s.events[i].Project == filter.Project {
			e := s.events[i]
			return &e, nil
		}
	}
	return nil, nil
}

func TestFinalize_Saved(t *testing.T) {
	store := &stubStore{}
	now := time.Date(2026, 4, 22, 12, 0, 0, 0, time.UTC)
	initial := PrepareInitialBuffer("Chronicle note", "record", "", "")

	result, err := Finalize(FinalizeRequest{
		Title:        "Chronicle note",
		ExplicitKind: "record",
		SeedKind:     initial.SeedKind,
		InitialBody:  initial.Body,
		Edited:       initial.Body + "\nAdded context.\n",
		Project:      "alpha",
		Tags:         []string{"auth"},
	}, Dependencies{
		Store: store,
		ResolveKind: func(explicit string, suggested string) (event.EntryKind, error) {
			return event.RecordKind, nil
		},
		Now:   func() time.Time { return now },
		NewID: func() string { return "evt-1" },
	})
	if err != nil {
		t.Fatalf("Finalize: %v", err)
	}
	if result.Status != StatusSaved {
		t.Fatalf("expected saved status, got %s", result.Status)
	}
	if result.Event == nil || result.Event.Seq != 1 {
		t.Fatalf("expected saved event with seq 1, got %#v", result.Event)
	}
}

func FuzzExtractMetaAndBody(f *testing.F) {
	f.Add("---\ntitle: hi\nkind: record\n---\nbody")
	f.Add("plain body")
	f.Add("---\ntitle: [broken\n---\nbody")

	f.Fuzz(func(t *testing.T, input string) {
		title, kind, body := ExtractMetaAndBodyFromEditor(input)
		_ = title
		_ = kind
		_ = IsMeaningfulContent(body)
	})
}

func TestPrepareInitialBuffer_SuggestedKindUsesDecisionTemplate(t *testing.T) {
	prepared := PrepareInitialBuffer("Suggested", "", "decision", "")

	if prepared.SeedKind != "decision" {
		t.Fatalf("expected decision seed, got %q", prepared.SeedKind)
	}
	if !strings.Contains(prepared.Body, "# Decision") {
		t.Fatalf("expected the decision template, got:\n%s", prepared.Body)
	}
}

func TestFinalize_EditedKindIsAuthoritative(t *testing.T) {
	store := &stubStore{}
	templateBody := "---\ntitle: \"{{title}}\"\nkind: record\n---\n\nReal notes.\n"
	initial := PrepareInitialBuffer("Suggested", "", "decision", templateBody)

	result, err := Finalize(FinalizeRequest{
		Title:         "Suggested",
		ExplicitKind:  "",
		SuggestedKind: "decision",
		SeedKind:      initial.SeedKind,
		InitialBody:   initial.Body,
		Edited:        initial.Body + "\nMore notes.\n",
		Project:       "alpha",
	}, Dependencies{
		Store: store,
		ResolveKind: func(explicit string, suggested string) (event.EntryKind, error) {
			if explicit != "decision" {
				t.Fatalf("expected edited kind to be authoritative, got %q", explicit)
			}
			return event.DecisionKind, nil
		},
	})
	if err != nil {
		t.Fatalf("Finalize: %v", err)
	}
	if result.Status != StatusSaved {
		t.Fatalf("expected saved, got %s", result.Status)
	}
}

func TestFinalize_TitleOnlyEditIsSaved(t *testing.T) {
	store := &stubStore{}
	templateBody := "---\ntitle: \"{{title}}\"\nkind: record\n---\n\nReal notes with context.\n"
	initial := PrepareInitialBuffer("Original title", "record", "", templateBody)
	edited := strings.Replace(initial.Body, "title: Original title", "title: Renamed title", 1)

	result, err := Finalize(FinalizeRequest{
		Title:        "Original title",
		ExplicitKind: "record",
		SeedKind:     initial.SeedKind,
		InitialBody:  initial.Body,
		Edited:       edited,
		Project:      "alpha",
	}, Dependencies{
		Store: store,
		ResolveKind: func(explicit string, suggested string) (event.EntryKind, error) {
			return event.RecordKind, nil
		},
	})
	if err != nil {
		t.Fatalf("Finalize: %v", err)
	}
	if result.Status != StatusSaved {
		t.Fatalf("expected a title-only edit to be saved, got %s", result.Status)
	}
	if result.Event == nil || result.Event.Title != "Renamed title" {
		t.Fatalf("expected renamed title, got %#v", result.Event)
	}
}

func TestFinalize_KindOnlyEditIsSavedAsDecision(t *testing.T) {
	store := &stubStore{}
	templateBody := "---\ntitle: \"{{title}}\"\nkind: record\n---\n\nReal notes with context.\n"
	initial := PrepareInitialBuffer("Kind edit", "record", "", templateBody)
	edited := strings.Replace(initial.Body, "kind: record", "kind: decision", 1)

	result, err := Finalize(FinalizeRequest{
		Title:        "Kind edit",
		ExplicitKind: "record",
		SeedKind:     initial.SeedKind,
		InitialBody:  initial.Body,
		Edited:       edited,
		Project:      "alpha",
	}, Dependencies{
		Store: store,
		ResolveKind: func(explicit string, suggested string) (event.EntryKind, error) {
			if explicit != "decision" {
				t.Fatalf("expected edited kind to be passed as explicit, got %q", explicit)
			}
			return event.DecisionKind, nil
		},
	})
	if err != nil {
		t.Fatalf("Finalize: %v", err)
	}
	if result.Status != StatusSaved {
		t.Fatalf("expected a kind-only edit to be saved, got %s", result.Status)
	}
	if result.Event == nil || result.Event.Kind != event.DecisionKind {
		t.Fatalf("expected decision kind, got %#v", result.Event)
	}
}

func TestFinalize_UnchangedAndDuplicate(t *testing.T) {
	initial := PrepareInitialBuffer("Chronicle note", "record", "", "")
	edited := initial.Body + "\nAdded context.\n"
	_, _, storedBody := ExtractMetaAndBodyFromEditor(edited)

	store := &stubStore{
		events: []event.Event{
			{
				Seq:       1,
				ID:        "evt-1",
				Timestamp: time.Date(2026, 4, 22, 12, 0, 0, 0, time.UTC),
				Project:   "alpha",
				Kind:      event.RecordKind,
				Title:     "Chronicle note",
				Content:   storedBody,
				Tags:      []string{"auth"},
			},
		},
	}

	unchanged, err := Finalize(FinalizeRequest{
		Title:        "Chronicle note",
		ExplicitKind: "record",
		SeedKind:     initial.SeedKind,
		InitialBody:  initial.Body,
		Edited:       initial.Body,
		Project:      "alpha",
		Tags:         []string{"auth"},
	}, Dependencies{
		Store: store,
		ResolveKind: func(explicit string, suggested string) (event.EntryKind, error) {
			return event.RecordKind, nil
		},
	})
	if err != nil {
		t.Fatalf("Finalize unchanged: %v", err)
	}
	if unchanged.Status != StatusUnchanged {
		t.Fatalf("expected unchanged status, got %s", unchanged.Status)
	}

	duplicate, err := Finalize(FinalizeRequest{
		Title:        "Chronicle note",
		ExplicitKind: "record",
		SeedKind:     initial.SeedKind,
		InitialBody:  initial.Body,
		Edited:       edited,
		Project:      "alpha",
		Tags:         []string{"auth"},
	}, Dependencies{
		Store: store,
		ResolveKind: func(explicit string, suggested string) (event.EntryKind, error) {
			return event.RecordKind, nil
		},
	})
	if err != nil {
		t.Fatalf("Finalize duplicate: %v", err)
	}
	if duplicate.Status != StatusDuplicate {
		t.Fatalf("expected duplicate status, got %s", duplicate.Status)
	}
}
