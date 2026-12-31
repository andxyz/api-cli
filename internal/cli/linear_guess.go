package cli

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/branches"
	"github.com/andxyz/api-cli/internal/project"
	"github.com/andxyz/api-cli/internal/request"
)

// notSet explains how to set the project, with a guess for the name.
func (a *app) notSet(cmd *cobra.Command) error {
	name, err := a.guessProject(cmd)
	if err != nil {
		return err
	}
	if name == "" {
		name = "name of the project"
	}
	return fmt.Errorf("%w. Run this command, then commit mise.toml:\nmise set %s=%s", project.ErrNotSet, project.Env, quote(name))
}

// guessProject returns the project of the current branch, or else the most
// common project of the last 20 branches with an issue. It can be empty.
func (a *app) guessProject(cmd *cobra.Command) (string, error) {
	all, err := branches.Recent(cmd.Context(), ".")
	if err != nil {
		return "", nil // not a git repo
	}
	var recent []string
	for _, b := range all {
		if id := branches.IssueID(b.Name); id != "" && len(recent) < 20 {
			recent = append(recent, id)
		}
	}
	branch, err := branches.Current(cmd.Context(), ".")
	if err != nil {
		return "", err
	}
	current := branches.IssueID(branch)
	ids := slices.Clone(recent)
	if current != "" {
		ids = append(ids, current)
	}
	if len(ids) == 0 {
		return "", nil
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	vars := map[string]string{}
	for i, id := range ids {
		vars["id"+strconv.Itoa(i)] = id
	}
	var data struct {
		Issues list[struct {
			Identifier string
			Project    named
		}]
	}
	err = a.fetch(cmd, request.Request{Template: "linear_guess", Data: map[string][]string{"IDs": ids}, Vars: vars}, &data)
	if err != nil {
		return "", err
	}
	projects := map[string]string{}
	for _, i := range data.Issues.Nodes {
		projects[i.Identifier] = i.Project.Name
	}
	if name := projects[current]; name != "" {
		return name, nil
	}
	best, count := "", map[string]int{}
	for _, id := range recent {
		name := projects[id]
		if name == "" {
			continue
		}
		count[name]++
		if count[name] > count[best] {
			best = name
		}
	}
	return best, nil
}
