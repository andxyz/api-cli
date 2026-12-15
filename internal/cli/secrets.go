package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/vault"
)

func newSecrets(a *app) *cobra.Command {
	secrets := &cobra.Command{
		Use:   "secrets",
		Short: "Manage the encrypted secrets",
		Long:  "Manage the secrets in " + a.vault.Dir() + ". They are age files, and one password unlocks all of them.",
		Args:  cobra.NoArgs,
	}
	secrets.AddCommand(
		&cobra.Command{
			Use:               "init",
			Short:             "Create the store and choose its password",
			Args:              cobra.NoArgs,
			ValidArgsFunction: cobra.NoFileCompletions,
			RunE: func(cmd *cobra.Command, _ []string) error {
				if err := a.vault.Init(); err != nil {
					return err
				}
				fmt.Fprintln(cmd.ErrOrStderr(), "Created", a.vault.Dir())
				return nil
			},
		},
		&cobra.Command{
			Use:               "set NAME [-]",
			Short:             "Store or replace a secret",
			Long:              "Store or replace a secret. It asks for the value, or reads it from stdin if the second argument is a dash.",
			Example:           "  aapi secrets set linear/api-key\n  some-command | aapi secrets set linear/api-key -",
			Args:              cobra.RangeArgs(1, 2),
			ValidArgsFunction: a.completeSecret,
			RunE:              a.setSecret,
		},
		&cobra.Command{
			Use:               "get NAME",
			Short:             "Print a secret",
			Args:              cobra.ExactArgs(1),
			ValidArgsFunction: a.completeSecret,
			RunE: func(cmd *cobra.Command, args []string) error {
				value, err := a.vault.Get(args[0])
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), value)
				return nil
			},
		},
		&cobra.Command{
			Use:               "list",
			Short:             "Print the names of all secrets",
			Args:              cobra.NoArgs,
			ValidArgsFunction: cobra.NoFileCompletions,
			RunE: func(cmd *cobra.Command, _ []string) error {
				names, err := a.vault.List()
				for _, name := range names {
					fmt.Fprintln(cmd.OutOrStdout(), name)
				}
				return err
			},
		},
		&cobra.Command{
			Use:               "lock",
			Short:             "Forget the unlocked key, so that the next use asks for the password",
			Args:              cobra.NoArgs,
			ValidArgsFunction: cobra.NoFileCompletions,
			RunE:              func(*cobra.Command, []string) error { return a.vault.Lock() },
		},
	)
	return secrets
}

func (a *app) setSecret(cmd *cobra.Command, args []string) error {
	name := args[0]
	var value string
	if len(args) == 2 {
		if args[1] != "-" {
			return errors.New("do not pass the value as an argument, because other programs can read it there. Use - to read it from stdin")
		}
		data, err := io.ReadAll(cmd.InOrStdin())
		if err != nil {
			return err
		}
		value = strings.TrimRight(string(data), "\r\n")
	} else {
		var err error
		value, err = a.vault.AskValue("Value for " + name + ": ")
		if errors.Is(err, vault.ErrNoTerminal) {
			return fmt.Errorf("%w. Use - to read the value from stdin", err)
		} else if err != nil {
			return err
		}
	}
	if err := a.vault.Set(name, value); err != nil {
		return err
	}
	fmt.Fprintln(cmd.ErrOrStderr(), "Stored", name)
	return nil
}

// completeSecret reads only file names, so it never asks for the password.
func (a *app) completeSecret(_ *cobra.Command, args []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	names, err := a.vault.List()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}
