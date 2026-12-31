package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/branches"
)

type followup struct {
	issue
	State    string   `json:"state"`
	Project  string   `json:"project,omitempty"`
	Branches []string `json:"branches"`
}

func newLinearFollowup(a *app) *cobra.Command {
	return &cobra.Command{
		Use:               "linear_followup [ISSUE]",
		Short:             "Suggest the next branch for a Linear issue that already has one",
		Long:              "Show a Linear issue with its branches, and suggest a wt command with the name for the next attempt: impl-1 gives impl-2. The default issue comes from the current branch.",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			all, err := branches.Recent(cmd.Context(), ".")
			if err != nil {
				return err
			}
			current, err := branches.Current(cmd.Context(), ".")
			if err != nil {
				return err
			}
			id := branches.IssueID(current)
			if len(args) > 0 {
				id = args[0]
			}
			if id == "" {
				return errors.New("the current branch has no issue. Name one, for example: aapi linear_followup LB-25")
			}
			found, err := a.issue(cmd, id)
			if err != nil {
				return err
			}
			own := branches.ForIssue(all, found.Identifier)
			names := []string{}
			for _, b := range own {
				names = append(names, b.Name)
			}
			if err := a.printJSON(cmd.OutOrStdout(), followup{found.issue, found.State, found.Project, names}); err != nil {
				return err
			}
			next := found.BranchName
			switch {
			case branches.IssueID(current) == found.Identifier:
				next = branches.Next(current, found.BranchName, all)
			case len(own) > 0:
				next = branches.Next(own[0].Name, found.BranchName, all)
			}
			fmt.Fprintln(cmd.ErrOrStderr(), "wt switch -c "+quote(next))
			return nil
		},
	}
}
