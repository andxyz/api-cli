package cli

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/project"
	"github.com/andxyz/api-cli/internal/request"
)

type activeIssue struct {
	issue
	State           string    `json:"state"`
	StatusChangedAt time.Time `json:"statusChangedAt"`
}

type activeProject struct {
	Project string        `json:"project"`
	Issues  []activeIssue `json:"issues"`
}

func newLinearActive(a *app) *cobra.Command {
	return &cobra.Command{
		Use:               "linear_active [project]",
		Short:             "List the top 3 issues in progress of each Linear project",
		Long:              "List the 3 issues in progress of each Linear project with the latest status change. Suggest a wt command for each issue in the project of this repo.",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			filter := ""
			if len(args) > 0 {
				filter = args[0]
			}
			projects, err := a.active(cmd, filter, 3)
			if err != nil {
				return err
			}
			if err := a.printJSON(cmd.OutOrStdout(), projects); err != nil {
				return err
			}
			name, _, err := a.needProject(cmd, nil)
			if errors.Is(err, project.ErrNotSet) {
				fmt.Fprintln(cmd.ErrOrStderr(), "no wt commands:", err)
				return nil
			}
			if err != nil {
				return err
			}
			for _, p := range projects {
				if p.Project == name {
					suggest(cmd, p.plain())
				}
			}
			return nil
		},
	}
}

// active returns the issues in progress of one project, or of all projects if
// the name is empty. The issue with the latest status change is first.
func (a *app) active(cmd *cobra.Command, name string, limit int) ([]activeProject, error) {
	var data struct {
		Projects list[struct {
			Name   string
			Issues list[struct {
				issue
				State        named
				StateHistory list[struct{ StartedAt time.Time }]
			}]
		}]
	}
	err := a.fetch(cmd, request.Request{
		Template: "linear_active",
		Data:     map[string]string{"Project": name},
		Vars:     map[string]string{"project": name},
	}, &data)
	if err != nil {
		return nil, err
	}
	projects := []activeProject{}
	for _, p := range data.Projects.Nodes {
		if len(p.Issues.Nodes) == 0 { // Linear also returns projects whose only match is hidden
			continue
		}
		issues := []activeIssue{}
		for _, i := range p.Issues.Nodes {
			found := activeIssue{issue: i.issue, State: i.State.Name}
			if len(i.StateHistory.Nodes) > 0 {
				found.StatusChangedAt = i.StateHistory.Nodes[0].StartedAt
			}
			issues = append(issues, found)
		}
		slices.SortStableFunc(issues, func(x, y activeIssue) int { return y.StatusChangedAt.Compare(x.StatusChangedAt) })
		projects = append(projects, activeProject{p.Name, issues[:min(limit, len(issues))]})
	}
	slices.SortStableFunc(projects, func(x, y activeProject) int {
		return y.Issues[0].StatusChangedAt.Compare(x.Issues[0].StatusChangedAt)
	})
	return projects, nil
}

func (p activeProject) plain() []issue {
	var issues []issue
	for _, i := range p.Issues {
		issues = append(issues, i.issue)
	}
	return issues
}
