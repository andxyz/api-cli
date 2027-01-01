package cli

import (
	"strconv"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/branches"
	"github.com/andxyz/api-cli/internal/request"
)

// guessProject returns the project of the current branch, or else the most
// common project of the last 20 branches with an issue. It can be empty.
func (a *app) guessProject(cmd *cobra.Command) (string, error) {
	all, err := branches.Recent(cmd.Context())
	if err != nil {
		return "", err
	}
	branch, err := branches.Current(cmd.Context())
	if err != nil {
		return "", err
	}
	var ids []string
	for _, b := range append([]branches.Branch{{Name: branch}}, all...) {
		if id := branches.IssueID(b.Name); id != "" && len(ids) < 20 {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return "", nil
	}
	vars := map[string]string{}
	for i, id := range ids {
		vars["id"+strconv.Itoa(i)] = id
	}
	var data struct{ Issues list[issue] }
	err = a.runner(cmd).Fetch(cmd.Context(), request.Request{Template: "linear_guess", Data: map[string][]string{"IDs": ids}, Vars: vars}, &data)
	projects := map[string]string{}
	for _, i := range data.Issues.Nodes {
		projects[i.Identifier] = string(i.Project)
	}
	best, count := projects[branches.IssueID(branch)], map[string]int{}
	if best != "" {
		return best, nil
	}
	for _, id := range ids {
		name := projects[id]
		count[name]++
		if name != "" && (best == "" || count[name] > count[best]) {
			best = name
		}
	}
	return best, err
}
