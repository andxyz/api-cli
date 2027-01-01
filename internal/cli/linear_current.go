package cli

import "github.com/spf13/cobra"

func newLinearCurrent(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "linear_current [project]",
		Short: "List the top 5 issues in progress of this repo's project",
		Long:  "List the 5 issues in progress with the latest status change, and suggest a wt command for each. The default project is LINEAR_PROJECT from the environment or mise.toml.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, source, err := a.needProject(cmd, args)
			if err != nil {
				return err
			}
			projects, err := a.active(cmd, name, 5)
			if err != nil {
				return err
			}
			projects = append(projects, projectIssues{name, []issue{}}) // for a project with nothing in progress
			return a.show(cmd, projects[0], source)
		},
	}
}
