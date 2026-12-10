package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/divijg19/sage/internal/event"
)

type stateOptions struct {
	at      string
	tags    []string
	all     bool
	project string
}

func newStateCmd() *cobra.Command {
	opts := &stateOptions{}
	cmd := &cobra.Command{
		Use:   "state",
		Short: "Reconstruct state at a point in time",
		Long: "Replays the event log up to a given timestamp and prints a concise view\n" +
			"of decisions and contextual records.\n\n" +
			"Use --at with RFC3339, local datetime (YYYY-MM-DDTHH:MM), or date-only (YYYY-MM-DD).\n" +
			"A date-only value means the end of that day.",
		Example: "  sage state --at 2026-01-09\n" +
			"  sage state --at 2026-01-09T21:30\n" +
			"  sage state --at 2026-01-09T23:59:59+05:30",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runState(opts)
		},
	}

	cmd.Flags().StringVar(&opts.at, "at", "", "timestamp (RFC3339 or YYYY-MM-DD)")
	cmd.Flags().StringArrayVar(&opts.tags, "tags", nil, "filter replay by tags (repeatable or comma-separated)")
	cmd.Flags().BoolVar(&opts.all, "all", false, "show entries from all projects")
	cmd.Flags().StringVar(&opts.project, "project", "", "override project scope (ignores active project)")
	_ = cmd.MarkFlagRequired("at")
	return cmd
}

func runState(opts *stateOptions) error {
	t, err := parseTime(opts.at)
	if err != nil {
		return fmt.Errorf("invalid time format, use RFC3339 or YYYY-MM-DD")
	}

	s, err := openGlobalStore()
	if err != nil {
		return err
	}
	defer func() { _ = s.Close() }()

	project, _ := resolveProjectFilter(opts.project, opts.all)
	events, err := s.List(event.Filter{Project: project, Until: t})
	if err != nil {
		return err
	}

	// Optional tag filter.
	want := parseTags(opts.tags)
	if len(want) > 0 {
		filtered := make([]event.Event, 0, len(events))
		for _, e := range events {
			if eventHasAnyTag(e, want) {
				filtered = append(filtered, e)
			}
		}
		events = filtered
	}

	replayState(events, t)
	return nil
}

func replayState(events []event.Event, at time.Time) {
	fmt.Printf("State at %s\n\n", at.Local().Format(time.RFC3339))

	ordered := event.SortChronologically(events)

	decisions := 0
	fmt.Println("Decisions:")
	for _, e := range ordered {
		if e.Kind == event.DecisionKind {
			fmt.Printf("- [%d] %s\n", e.Seq, displayTitle(e.Title))
			decisions++
		}
	}
	if decisions == 0 {
		fmt.Println("(none)")
	}

	context := 0
	fmt.Println("\nContext:")
	for _, e := range ordered {
		if e.Kind == event.RecordKind {
			fmt.Printf("- [%d] %s\n", e.Seq, displayTitle(e.Title))
			context++
		}
	}
	if context == 0 {
		fmt.Println("(none)")
	}
}

// parseTime parses a user timestamp. Date-only input means the end of that day.
func parseTime(input string) (time.Time, error) {
	return parseTimeAt(input, true)
}

// parseTimeAt parses a user timestamp. Date-only input resolves to the end of
// the day when endOfDay is true, otherwise to its start.
func parseTimeAt(input string, endOfDay bool) (time.Time, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return time.Time{}, fmt.Errorf("invalid time format")
	}

	// 1. Full RFC3339.
	if t, err := time.Parse(time.RFC3339, input); err == nil {
		return t, nil
	}

	// 2. Local datetime (T or space separator, optional seconds).
	for _, layout := range []string{
		"2006-01-02T15:04",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04",
		"2006-01-02 15:04:05",
	} {
		if t, err := time.ParseInLocation(layout, input, time.Local); err == nil {
			return t, nil
		}
	}

	// 3. Date only.
	if t, err := time.ParseInLocation("2006-01-02", input, time.Local); err == nil {
		if !endOfDay {
			return t, nil
		}
		y, mo, d := t.Date()
		return time.Date(y, mo, d+1, 0, 0, 0, 0, t.Location()).Add(-time.Nanosecond), nil
	}

	return time.Time{}, fmt.Errorf("invalid time format")
}
