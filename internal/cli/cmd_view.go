package cli

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/divijg19/sage/internal/event"
)

type viewOptions struct {
	json bool
}

func newViewCmd() *cobra.Command {
	opts := &viewOptions{}
	cmd := &cobra.Command{
		Use:   "view <id>",
		Short: "View a past entry by numeric ID",
		Long: "View the full contents of a past entry using its numeric ID (shown in `sage timeline`).\n\n" +
			"Entries live in a single global log; IDs are global and numeric.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(strings.TrimSpace(args[0]), 10, 64)
			if err != nil || id <= 0 {
				return fmt.Errorf("invalid entry id: %s", args[0])
			}

			s, err := openGlobalStore()
			if err != nil {
				return err
			}
			defer func() { _ = s.Close() }()

			e, err := s.GetBySeq(id)
			if err != nil {
				return err
			}
			if e == nil {
				return fmt.Errorf("no entry with id %d", id)
			}

			if opts.json {
				return writeJSON(eventDetailJSON(*e))
			}
			printFullEntry(*e)
			return nil
		},
	}
	cmd.Flags().BoolVar(&opts.json, "json", false, "print machine-readable JSON")
	return cmd
}

func printFullEntry(e event.Event) {
	fmt.Printf("ID: %d\n", e.Seq)
	fmt.Printf("When: %s\n", e.Timestamp.Local().Format("2006-01-02 15:04:05 MST"))

	proj := strings.TrimSpace(e.Project)
	if proj != "" && proj != defaultProjectName {
		fmt.Printf("Project: %s\n", proj)
	}

	kind := string(e.Kind)
	if kind == "" {
		kind = "record"
	}
	fmt.Printf("Kind: %s\n", kind)
	fmt.Printf("Title: %s\n", displayTitle(e.Title))

	if len(e.Tags) == 0 {
		fmt.Println("Tags: (none)")
	} else {
		copyTags := append([]string(nil), e.Tags...)
		sort.Strings(copyTags)
		for i, t := range copyTags {
			copyTags[i] = "#" + t
		}
		fmt.Printf("Tags: %s\n", strings.Join(copyTags, " "))
	}

	fmt.Println()
	fmt.Println(strings.TrimRight(e.Content, "\n"))
}
