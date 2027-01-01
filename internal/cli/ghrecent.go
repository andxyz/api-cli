package cli

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/vault"
)

type repo struct {
	URL          string `json:"url"`
	PullRequests string `json:"pullRequests"`
}

func newGhRecent(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "ghrecent",
		Short: "List your 10 GitHub repos with the latest push",
		Long:  "List the URL and the pull requests URL of the 10 GitHub repos that you own with the latest push. It uses the login of gh.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := exec.LookPath("gh")
			if err != nil {
				return errors.New("gh is not on the PATH. Install it: https://cli.github.com")
			}
			gh := exec.CommandContext(cmd.Context(), path, "repo", "list", "--limit", "10", "--json", "url")
			gh.Stderr = cmd.ErrOrStderr()
			gh.Env = slices.DeleteFunc(os.Environ(), func(entry string) bool {
				return strings.HasPrefix(entry, vault.PasswordEnv+"=")
			})
			out, err := gh.Output()
			if err != nil {
				return err
			}
			repos := []repo{}
			if err := json.Unmarshal(out, &repos); err != nil {
				return err
			}
			for i := range repos {
				repos[i].PullRequests = repos[i].URL + "/pulls"
			}
			return a.printJSON(cmd.OutOrStdout(), repos)
		},
	}
}
