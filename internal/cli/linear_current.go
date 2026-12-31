package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newLinearCurrent(a *app) *cobra.Command {
	return &cobra.Command{
		Use:               "linear_current [project]",
		Short:             "List the top 5 issues in progress of this repo's project",
		Long:              "List the 5 issues in progress with the latest status change, and suggest a wt command for each. The default project is LINEAR_PROJECT from the environment or mise.toml.",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			name, source, err := a.needProject(cmd, args)
			if err != nil {
				return err
			}
			projects, err := a.active(cmd, name, 5)
			if err != nil {
				return err
			}
			current := activeProject{Project: name, Issues: []activeIssue{}}
			if len(projects) > 0 {
				current = projects[0]
			}
			if err := a.printJSON(cmd.OutOrStdout(), current); err != nil {
				return err
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "project: %s (from %s)\n", name, source)
			suggest(cmd, current.plain())
			return nil
		},
	}
}
