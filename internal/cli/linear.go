package cli

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/branches"
	"github.com/andxyz/api-cli/internal/project"
	"github.com/andxyz/api-cli/internal/request"
	"github.com/andxyz/api-cli/internal/vault"
)

type issue struct {
	Identifier string `json:"identifier"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	BranchName string `json:"branchName,omitempty"`
}

// list is the shape of a GraphQL connection.
type list[T any] struct{ Nodes []T }

type named struct{ Name string }

// fetch runs a template and decodes the data of the response into out.
func (a *app) fetch(cmd *cobra.Command, req request.Request, out any) error {
	return request.Runner{
		Lookup:  a.vault.Get,
		HideEnv: []string{vault.PasswordEnv},
		Stderr:  cmd.ErrOrStderr(),
	}.Fetch(cmd.Context(), req, out)
}

// projectName returns the argument, or else the project of the current repo.
func projectName(args []string) (name, source string, err error) {
	if len(args) > 0 {
		return args[0], "the argument", nil
	}
	return project.Lookup(".")
}

// needProject is projectName for a command that has no default project.
func (a *app) needProject(cmd *cobra.Command, args []string) (name, source string, err error) {
	name, source, err = projectName(args)
	if errors.Is(err, project.ErrNotSet) {
		err = a.notSet(cmd)
	}
	return name, source, err
}

// suggest prints a wt command for each issue. It uses stderr, so that stdout stays JSON.
func suggest(cmd *cobra.Command, issues []issue) {
	if len(issues) == 0 {
		return
	}
	all, err := branches.Recent(cmd.Context(), ".")
	if err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), "no wt commands:", err)
		return
	}
	for _, i := range issues {
		fmt.Fprintln(cmd.ErrOrStderr(), switchCommand(i, all))
	}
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
