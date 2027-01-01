// Package cli defines the commands of aapi. Each API command has its own file.
// Linear commands also have a template in internal/request/templates.
package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/andxyz/api-cli/internal/request"
	"github.com/andxyz/api-cli/internal/vault"
)

type app struct {
	vault *vault.Vault
	color string
}

// Execute runs the command line and returns the exit code.
func Execute() int {
	v, err := vault.New()
	if err == nil {
		err = newRoot(v).Execute()
	}
	if err == nil {
		return 0
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() > 0 {
		return exit.ExitCode() // hurl or gh has already printed the problem
	}
	fmt.Fprintln(os.Stderr, "error:", err)
	return 1
}

func newRoot(v *vault.Vault) *cobra.Command {
	a := &app{vault: v}
	root := &cobra.Command{
		Use:           "aapi",
		Short:         "Call the APIs that I use",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(*cobra.Command, []string) error {
			switch request.Color(a.color) {
			case request.ColorAuto, request.ColorAlways, request.ColorNever:
				return nil
			}
			return fmt.Errorf("invalid value %q for --color: use auto, always or never", a.color)
		},
	}
	root.PersistentFlags().StringVar(&a.color, "color", string(request.ColorAuto), "color the output: auto, always or never")
	err := root.RegisterFlagCompletionFunc("color", cobra.FixedCompletions([]cobra.Completion{
		cobra.CompletionWithDesc(string(request.ColorAuto), "only in a terminal"),
		string(request.ColorAlways),
		string(request.ColorNever),
	}, cobra.ShellCompDirectiveNoFileComp))
	if err != nil {
		panic(err) // the flag name is wrong
	}
	root.CompletionOptions.SetDefaultShellCompDirective(cobra.ShellCompDirectiveNoFileComp)
	root.AddCommand(
		newLinearTodos(a), newLinearActive(a), newLinearDone(a), newLinearCurrent(a), newLinearNext(a),
		newLinearStart(a), newLinearFollowup(a),
		newGhRecent(a),
		newSecrets(a),
	)
	return root
}

// send runs a template and prints the response.
func (a *app) send(cmd *cobra.Command, req request.Request) error {
	req.Color = request.Color(a.color)
	return a.runner(cmd).Run(cmd.Context(), req)
}

func (a *app) runner(cmd *cobra.Command) request.Runner {
	return request.Runner{
		Lookup:  a.vault.Get,
		HideEnv: []string{vault.PasswordEnv},
		Stdout:  cmd.OutOrStdout(),
		Stderr:  cmd.ErrOrStderr(),
	}
}
