package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/branches"
	"github.com/andxyz/api-cli/internal/request"
)

type fullIssue struct {
	issue
	State       string `json:"state"`
	Project     string `json:"project,omitempty"`
	Description string `json:"description,omitempty"`
}

func newLinearStart(a *app) *cobra.Command {
	return &cobra.Command{
		Use:               "linear_start ISSUE",
		Short:             "Show a Linear issue and the wt command that starts Claude on it",
		Long:              "Show a Linear issue, such as LB-25. Suggest a wt command that opens its worktree and starts Claude with the issue as the prompt.",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			found, err := a.issue(cmd, args[0])
			if err != nil {
				return err
			}
			if err := a.printJSON(cmd.OutOrStdout(), found); err != nil {
				return err
			}
			all, err := branches.Recent(cmd.Context(), ".")
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "no wt commands:", err)
				return nil
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "%s -x claude -- %s\n", switchCommand(found.issue, all), prompt(found.issue))
			return nil
		},
	}
}

// issue returns one issue by its identifier.
func (a *app) issue(cmd *cobra.Command, id string) (fullIssue, error) {
	if id == "" || branches.IssueID(id) != strings.ToUpper(id) {
		return fullIssue{}, fmt.Errorf("%q is not an issue. Use an identifier such as LB-25", id)
	}
	var data struct {
		Issue struct {
			issue
			Description    string
			State, Project named
		}
	}
	err := a.fetch(cmd, request.Request{Template: "linear_start", Vars: map[string]string{"issue": strings.ToUpper(id)}}, &data)
	if err != nil {
		return fullIssue{}, err
	}
	i := data.Issue
	return fullIssue{i.issue, i.State.Name, i.Project.Name, i.Description}, nil
}

// prompt is one quoted argument. wt expands braces in it, so it has none.
func prompt(i issue) string {
	return quote(strings.NewReplacer("{", "", "}", "").Replace(i.Identifier + ": " + i.Title))
}
