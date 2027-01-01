// Package project finds the name of the Linear project that belongs to a repo.
package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Env is the variable with the name, in the environment or under [env] in mise.toml.
const Env = "LINEAR_PROJECT"

// ErrNotSet means that no source has a name.
var ErrNotSet = errors.New("no Linear project is set for this repo")

// Lookup returns the name and where it comes from. It reads the environment, then
// each mise.toml from the current directory up to the root of the worktree.
func Lookup() (name, source string, err error) {
	if name := os.Getenv(Env); name != "" {
		return name, "the variable " + Env, nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", "", err
	}
	for {
		var config struct {
			Env struct {
				Project string `toml:"LINEAR_PROJECT"`
			}
		}
		path := filepath.Join(dir, "mise.toml")
		if _, err := toml.DecodeFile(path, &config); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", "", fmt.Errorf("cannot read %s: %w", path, err)
		}
		name := config.Env.Project
		if strings.ContainsAny(name, "${") {
			return "", "", fmt.Errorf("only mise can read the template for %s in %s: use a shell where mise is active, or name the project", Env, path)
		}
		if name != "" {
			return name, "mise.toml", nil
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil || dir == filepath.Dir(dir) {
			return "", "", ErrNotSet
		}
		dir = filepath.Dir(dir)
	}
}
