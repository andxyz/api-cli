package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/branches"
	"github.com/andxyz/api-cli/internal/project"
	"github.com/andxyz/api-cli/internal/request"
)

// issue is both what the templates return and what the commands print.
type issue struct {
	Identifier      string     `json:"identifier"`
	Title           string     `json:"title"`
	URL             string     `json:"url"`
	BranchName      string     `json:"branchName,omitempty"`
	Priority        string     `json:"priority,omitempty"`
	State           name       `json:"state,omitempty"`
	Project         name       `json:"project,omitempty"`
	StatusChangedAt statusDate `json:"statusChangedAt,omitzero"`
	CompletedAt     time.Time  `json:"completedAt,omitzero"`
	Description     string     `json:"description,omitempty"`
	Branches        []string   `json:"branches,omitzero"`
}

type projectIssues struct {
	Project string  `json:"project"`
	Issues  []issue `json:"issues"`
}

// list is the shape of a GraphQL connection.
type list[T any] struct{ Nodes []T }

// name is the name of a GraphQL object.
type name string

func (n *name) UnmarshalJSON(data []byte) error {
	var object struct{ Name string }
	err := json.Unmarshal(data, &object)
	*n = name(object.Name)
	return err
}

// statusDate is the start of the last entry of a stateHistory.
type statusDate struct{ time.Time }

func (d *statusDate) UnmarshalJSON(data []byte) error {
	var history list[struct{ StartedAt time.Time }]
	err := json.Unmarshal(data, &history)
	if len(history.Nodes) > 0 {
		d.Time = history.Nodes[0].StartedAt
	}
	return err
}

// projects returns the issues with the latest dates, for one project or for all
// projects if the name is empty.
func (a *app) projects(cmd *cobra.Command, template, name string, limit int, date func(issue) time.Time) ([]projectIssues, error) {
	var data struct {
		Projects list[struct {
			Project string
			Issues  list[issue]
		}]
	}
	err := a.runner(cmd).Fetch(cmd.Context(), request.Request{
		Template: template,
		Data:     map[string]string{"Project": name},
		Vars:     map[string]string{"project": name},
	}, &data)
	projects := []projectIssues{}
	for _, p := range data.Projects.Nodes {
		issues := p.Issues.Nodes
		if len(issues) == 0 { // Linear also returns projects whose only match is hidden
			continue
		}
		slices.SortStableFunc(issues, func(x, y issue) int { return date(y).Compare(date(x)) })
		projects = append(projects, projectIssues{p.Project, issues[:min(limit, len(issues))]})
	}
	slices.SortStableFunc(projects, func(x, y projectIssues) int { return date(y.Issues[0]).Compare(date(x.Issues[0])) })
	return projects, err
}

// projectName returns the argument, or else the project of the current repo.
func projectName(args []string) (name, source string, err error) {
	if len(args) > 0 {
		return args[0], "the argument", nil
	}
	return project.Lookup()
}

// needProject is projectName for a command that has no default project. The
// error explains how to set the project, with a guess for the name.
func (a *app) needProject(cmd *cobra.Command, args []string) (name, source string, err error) {
	name, source, err = projectName(args)
	if !errors.Is(err, project.ErrNotSet) {
		return name, source, err
	}
	guess, guessErr := a.guessProject(cmd)
	if guessErr != nil {
		return "", "", guessErr
	}
	if guess == "" {
		guess = "name of the project"
	}
	return "", "", fmt.Errorf("%w. Run this command, then commit mise.toml:\nmise set %s=%s", err, project.Env, quote(guess))
}

// show prints the issues of one project and a wt command for each issue.
func (a *app) show(cmd *cobra.Command, p projectIssues, source string) error {
	if err := a.printJSON(cmd.OutOrStdout(), p); err != nil {
		return err
	}
	fmt.Fprintf(cmd.ErrOrStderr(), "project: %s (from %s)\n", p.Project, source)
	return suggest(cmd, p.Issues)
}

// suggest prints a wt command for each issue. It uses stderr, so that stdout stays JSON.
func suggest(cmd *cobra.Command, issues []issue) error {
	all, err := branches.Recent(cmd.Context())
	if err != nil {
		return err
	}
	for _, i := range issues {
		fmt.Fprintln(cmd.ErrOrStderr(), switchCommand(i, all))
	}
	return nil
}

func switchCommand(i issue, all []branches.Branch) string {
	own := branches.ForIssue(all, i.Identifier)
	if at := slices.IndexFunc(own, func(b branches.Branch) bool { return b.Exists }); at >= 0 {
		return "wt switch " + quote(own[at].Name)
	}
	if len(own) > 0 {
		return "wt switch -c " + quote(branches.Next(own[0].Name, i.BranchName, all))
	}
	return "wt switch -c " + quote(i.BranchName)
}

var plainWord = regexp.MustCompile(`^[A-Za-z0-9_./@%+=:,-]+$`)

// quote makes one argument for fish and for POSIX shells. It removes backslashes,
// because fish and POSIX shells read them differently between single quotes.
func quote(text string) string {
	text = strings.Map(func(r rune) rune {
		if r == '\\' || unicode.IsControl(r) {
			return -1
		}
		return r
	}, text)
	if plainWord.MatchString(text) {
		return text
	}
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}
