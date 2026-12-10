package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/divijg19/sage/internal/event"
)

type timelineOptions struct {
	tags    []string
	all     bool
	project string
	since   string
	until   string
	limit   int
	json    bool
}

func newTimelineCmd() *cobra.Command {
	opts := &timelineOptions{}
	cmd := &cobra.Command{
		Use:   "timeline",
		Short: "Show chronological history of entries",
		Long: "Print a clean chronological view of entries from your global Sage log.\n" +
			"Output is intentionally summary-only (timestamp, kind, title) to avoid noisy content.",
		Example: "  sage timeline\n" +
			"  sage timeline --tags auth\n" +
			"  sage timeline --tags auth,backend\n" +
			"  sage timeline --since 2026-01-01 --limit 20",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTimeline(opts)
		},
	}

	cmd.Flags().StringArrayVar(&opts.tags, "tags", nil, "filter by tags (repeatable or comma-separated)")
	cmd.Flags().BoolVar(&opts.all, "all", false, "show entries from all projects")
	cmd.Flags().StringVar(&opts.project, "project", "", "override project scope (ignores active project)")
	cmd.Flags().StringVar(&opts.since, "since", "", "only entries at or after this time (RFC3339 or YYYY-MM-DD)")
	cmd.Flags().StringVar(&opts.until, "until", "", "only entries at or before this time (RFC3339 or YYYY-MM-DD)")
	cmd.Flags().IntVar(&opts.limit, "limit", 0, "show at most N most recent entries (0 = all)")
	cmd.Flags().BoolVar(&opts.json, "json", false, "print machine-readable JSON")
	return cmd
}

func runTimeline(opts *timelineOptions) error {
	if opts.limit < 0 {
		return fmt.Errorf("--limit must be >= 0")
	}

	project, _ := resolveProjectFilter(opts.project, opts.all)
	filter := event.Filter{Project: project, Limit: opts.limit}

	if strings.TrimSpace(opts.since) != "" {
		t, err := parseTimeAt(opts.since, false)
		if err != nil {
			return fmt.Errorf("invalid --since: %w", err)
		}
		filter.Since = t
	}
	if strings.TrimSpace(opts.until) != "" {
		t, err := parseTimeAt(opts.until, true)
		if err != nil {
			return fmt.Errorf("invalid --until: %w", err)
		}
		filter.Until = t
	}
	if !filter.Since.IsZero() && !filter.Until.IsZero() && filter.Since.After(filter.Until) {
		return fmt.Errorf("--since must be before --until")
	}

	s, err := openGlobalStore()
	if err != nil {
		return err
	}
	defer func() { _ = s.Close() }()

	events, err := s.List(filter)
	if err != nil {
		return err
	}

	want := parseTags(opts.tags)
	matched := make([]event.Event, 0, len(events))
	for _, e := range event.SortChronologically(events) {
		if len(want) > 0 && !eventHasAnyTag(e, want) {
			continue
		}
		matched = append(matched, e)
	}

	if opts.json {
		out := make([]eventJSON, len(matched))
		for i, e := range matched {
			out[i] = eventSummaryJSON(e)
		}
		return writeJSON(out)
	}

	for _, e := range matched {
		printEvent(e)
	}
	return nil
}

func printEvent(e event.Event) {
	ts := e.Timestamp.Local().Format("2006-01-02 15:04")
	kind := string(e.Kind)
	if kind == "" {
		kind = "record"
	}
	title := displayTitle(e.Title)

	tagSuffix := ""
	if len(e.Tags) > 0 {
		copyTags := append([]string(nil), e.Tags...)
		sort.Strings(copyTags)
		for i, t := range copyTags {
			copyTags[i] = "#" + t
		}
		tagSuffix = " " + strings.Join(copyTags, " ")
	}

	fmt.Printf("[%d] [%s] %-8s %s%s\n", e.Seq, ts, kind, title, tagSuffix)
}

func eventHasAnyTag(e event.Event, want []string) bool {
	if len(want) == 0 {
		return true
	}
	if len(e.Tags) == 0 {
		return false
	}

	set := make(map[string]struct{}, len(e.Tags))
	for _, t := range e.Tags {
		set[strings.ToLower(strings.TrimSpace(t))] = struct{}{}
	}

	for _, w := range want {
		if _, ok := set[w]; ok {
			return true
		}
	}
	return false
}
