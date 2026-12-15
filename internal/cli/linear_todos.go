package cli

import (
	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/request"
)

func newLinearTodos(a *app) *cobra.Command {
	return &cobra.Command{
		Use:               "linear_todos [project]",
		Short:             "List the Todo issues of a Linear project",
		Long:              "List the identifier and the URL of each Todo issue in a Linear project. The default project is logbook.",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			project := "logbook"
			if len(args) > 0 {
				project = args[0]
			}
			return a.send(cmd, request.Request{
				Template: "linear_todos",
				Vars:     map[string]string{"project": project},
			})
		},
	}
}
