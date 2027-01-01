package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func newLinearActive(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "linear_active [project]",
		Short: "List the top 3 issues in progress of each Linear project",
		Long:  "List the 3 issues in progress of each Linear project with the latest status change. Suggest a wt command for each issue in the project of this repo.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projects, err := a.active(cmd, strings.Join(args, ""), 3)
			if err != nil {
				return err
			}
			if err := a.printJSON(cmd.OutOrStdout(), projects); err != nil {
				return err
			}
			name, _, err := a.needProject(cmd, nil)
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "no wt commands:", err)
				return nil
			}
			for _, p := range projects {
				if p.Project == name {
					return suggest(cmd, p.Issues)
				}
			}
			return nil
		},
	}
}

func (a *app) active(cmd *cobra.Command, name string, limit int) ([]projectIssues, error) {
	return a.projects(cmd, "linear_active", name, limit, func(i issue) time.Time { return i.StatusChangedAt.Time })
}
