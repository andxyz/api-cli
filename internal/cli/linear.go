package cli

import "github.com/andxyz/api-cli/internal/project"

// projectName returns the argument, or else the project of the current repo.
func projectName(args []string) (name, source string, err error) {
	if len(args) > 0 {
		return args[0], "the argument", nil
	}
	return project.Lookup(".")
}
