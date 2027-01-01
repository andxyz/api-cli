package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/branches"
)

func newLinearFollowup(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "linear_followup [ISSUE]",
		Short: "Suggest the next branch for a Linear issue that already has one",
		Long:  "Show a Linear issue with its branches, and suggest a wt command with the name for the next attempt: impl-1 gives impl-2. The default issue comes from the current branch.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			all, err := branches.Recent(cmd.Context())
			if err != nil {
				return err
			}
			current, err := branches.Current(cmd.Context())
			if err != nil {
				return err
			}
			id := strings.Join(args, "")
			if id == "" {
				id = branches.IssueID(current)
			}
			if id == "" {
				return errors.New("the current branch has no issue. Name one, for example: aapi linear_followup LB-25")
			}
			found, err := a.issue(cmd, id)
			if err != nil {
				return err
			}
			found.Description, found.Branches = "", []string{}
			for _, b := range branches.ForIssue(all, found.Identifier) {
				found.Branches = append(found.Branches, b.Name)
			}
			if err := a.printJSON(cmd.OutOrStdout(), found); err != nil {
				return err
			}
			next := found.BranchName
			if branches.IssueID(current) == found.Identifier {
				next = branches.Next(current, next, all)
			} else if len(found.Branches) > 0 {
				next = branches.Next(found.Branches[0], next, all)
			}
			fmt.Fprintln(cmd.ErrOrStderr(), "wt switch -c "+quote(next))
			return nil
		},
	}
}
