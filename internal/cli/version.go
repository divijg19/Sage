package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version is the build version. Releases inject it with
// -X github.com/divijg19/sage/internal/cli.Version=<tag>.
var Version = "dev"

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the Sage version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "sage %s\n", Version)
			return err
		},
	}
}
