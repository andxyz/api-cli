package cli

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/request"
)

type nextIssue struct {
	issue
	Priority string `json:"priority"`
	State    string `json:"state"`
}

type todo struct {
	issue
	Priority          float64
	PriorityLabel     string
	PrioritySortOrder float64
	State             named
}

func newLinearNext(a *app) *cobra.Command {
	return &cobra.Command{
		Use:               "linear_next [project]",
		Short:             "List the top 5 Todo issues of this repo's project",
		Long:              "List the 5 Todo issues with the highest priority, in the manual order of Linear if the priority is equal. Suggest a wt command for each. The default project is LINEAR_PROJECT from the environment or mise.toml.",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			name, source, err := a.needProject(cmd, args)
			if err != nil {
				return err
			}
			var data struct {
				Issues list[todo]
			}
			err = a.fetch(cmd, request.Request{Template: "linear_next", Vars: map[string]string{"project": name}}, &data)
			if err != nil {
				return err
			}
			next := struct {
				Project string      `json:"project"`
				Issues  []nextIssue `json:"issues"`
			}{name, []nextIssue{}}
			var plain []issue
			issues := data.Issues.Nodes
			slices.SortStableFunc(issues, func(x, y todo) int {
				return cmp.Or(cmp.Compare(rank(x.Priority), rank(y.Priority)), cmp.Compare(x.PrioritySortOrder, y.PrioritySortOrder))
			})
			for _, i := range issues[:min(5, len(issues))] {
				next.Issues = append(next.Issues, nextIssue{i.issue, i.PriorityLabel, i.State.Name})
				plain = append(plain, i.issue)
			}
			if err := a.printJSON(cmd.OutOrStdout(), next); err != nil {
				return err
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "project: %s (from %s)\n", name, source)
			suggest(cmd, plain)
			return nil
		},
	}
}

// rank puts issues without a priority last. Linear uses 0 for those, and 1 for urgent.
func rank(priority float64) float64 {
	if priority == 0 {
		return math.Inf(1)
	}
	return priority
}
