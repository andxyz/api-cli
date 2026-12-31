package cli

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/project"
	"github.com/andxyz/api-cli/internal/request"
)

func newLinearTodos(a *app) *cobra.Command {
	return &cobra.Command{
		Use:               "linear_todos [project]",
		Short:             "List the Todo issues of a Linear project",
		Long:              "List the identifier and the URL of each Todo issue in a Linear project. The default project is LINEAR_PROJECT from the environment or mise.toml, or else logbook.",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			name, _, err := projectName(args)
			if errors.Is(err, project.ErrNotSet) {
				name, err = "logbook", nil
			}
			if err != nil {
				return err
			}
			return a.send(cmd, request.Request{
				Template: "linear_todos",
				Vars:     map[string]string{"project": name},
			})
		},
	}
}
