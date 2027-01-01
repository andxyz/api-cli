package cli

import (
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func newLinearDone(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "linear_done [project]",
		Short: "List the last 10 completed issues of each Linear project",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projects, err := a.projects(cmd, "linear_done", strings.Join(args, ""), 10, func(i issue) time.Time { return i.CompletedAt })
			if err != nil {
				return err
			}
			return a.printJSON(cmd.OutOrStdout(), projects)
		},
	}
}
