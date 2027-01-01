package cli

import (
	"cmp"
	"math"
	"slices"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/request"
)

func newLinearNext(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "linear_next [project]",
		Short: "List the top 5 Todo issues of this repo's project",
		Long:  "List the 5 Todo issues with the highest priority, in the manual order of Linear if the priority is equal. Suggest a wt command for each. The default project is LINEAR_PROJECT from the environment or mise.toml.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, source, err := a.needProject(cmd, args)
			if err != nil {
				return err
			}
			type todo struct {
				issue
				Rank, PrioritySortOrder float64
			}
			var data struct{ Issues list[todo] }
			err = a.runner(cmd).Fetch(cmd.Context(), request.Request{Template: "linear_next", Vars: map[string]string{"project": name}}, &data)
			if err != nil {
				return err
			}
			todos := data.Issues.Nodes
			slices.SortStableFunc(todos, func(x, y todo) int {
				return cmp.Or(cmp.Compare(rank(x.Rank), rank(y.Rank)), cmp.Compare(x.PrioritySortOrder, y.PrioritySortOrder))
			})
			next := projectIssues{name, []issue{}}
			for _, t := range todos[:min(5, len(todos))] {
				next.Issues = append(next.Issues, t.issue)
			}
			return a.show(cmd, next, source)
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
