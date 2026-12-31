package cli

import (
	"slices"
	"time"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/request"
)

type doneIssue struct {
	issue
	CompletedAt time.Time `json:"completedAt"`
}

type doneProject struct {
	Project string      `json:"project"`
	Issues  []doneIssue `json:"issues"`
}

func newLinearDone(a *app) *cobra.Command {
	return &cobra.Command{
		Use:               "linear_done [project]",
		Short:             "List the last 10 completed issues of each Linear project",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := ""
			if len(args) > 0 {
				name = args[0]
			}
			var data struct {
				Projects list[struct {
					Name   string
					Issues list[doneIssue]
				}]
			}
			err := a.fetch(cmd, request.Request{
				Template: "linear_done",
				Data:     map[string]string{"Project": name},
				Vars:     map[string]string{"project": name},
			}, &data)
			if err != nil {
				return err
			}
			projects := []doneProject{}
			for _, p := range data.Projects.Nodes {
				issues := p.Issues.Nodes
				if len(issues) == 0 {
					continue
				}
				slices.SortStableFunc(issues, func(x, y doneIssue) int { return y.CompletedAt.Compare(x.CompletedAt) })
				projects = append(projects, doneProject{p.Name, issues[:min(10, len(issues))]})
			}
			slices.SortStableFunc(projects, func(x, y doneProject) int {
				return y.Issues[0].CompletedAt.Compare(x.Issues[0].CompletedAt)
			})
			return a.printJSON(cmd.OutOrStdout(), projects)
		},
	}
}
