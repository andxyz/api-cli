package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/branches"
	"github.com/andxyz/api-cli/internal/request"
)

func newLinearStart(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "linear_start ISSUE",
		Short: "Show a Linear issue and the wt command that starts Claude on it",
		Long:  "Show a Linear issue, such as LB-25. Suggest a wt command that opens its worktree and starts Claude with the issue as the prompt.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			found, err := a.issue(cmd, args[0])
			if err != nil {
				return err
			}
			if err := a.printJSON(cmd.OutOrStdout(), found); err != nil {
				return err
			}
			all, err := branches.Recent(cmd.Context())
			if err != nil {
				return err
			}
			title := strings.NewReplacer("{", "", "}", "").Replace(found.Title) // wt expands braces
			fmt.Fprintf(cmd.ErrOrStderr(), "%s -x claude -- %s\n", switchCommand(found, all), quote(found.Identifier+": "+title))
			return nil
		},
	}
}

func (a *app) issue(cmd *cobra.Command, id string) (issue, error) {
	var data struct{ Issue issue }
	err := a.runner(cmd).Fetch(cmd.Context(), request.Request{Template: "linear_start", Vars: map[string]string{"issue": id}}, &data)
	return data.Issue, err
}
