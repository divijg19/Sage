package cli

import (
	"github.com/spf13/cobra"
)

// Execute runs the Sage command tree.
func Execute() error {
	return newRootCmd().Execute()
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "sage",
		Short:         "Local-first developer cognition engine",
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Long: "Sage is a local-first, append-only log for capturing developer reasoning over time.\n\n" +
			"Storage: ~/.sage/sage.db (global, local-only).\n" +
			"Editor precedence: ~/.sage/config.json (sage editor) > $SAGE_EDITOR > $EDITOR.",
	}

	root.AddCommand(
		newAddCmd(),
		newDoctorCmd(),
		newEditorCmd(),
		newHookCmd(),
		newHooksCmd(),
		newProjectsCmd(),
		newStateCmd(),
		newTagCmd(),
		newTimelineCmd(),
		newTUICmd(),
		newVersionCmd(),
		newViewCmd(),
	)
	return root
}
