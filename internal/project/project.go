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

const file = "mise.toml"

// ErrNotSet means that no source has a name.
var ErrNotSet = errors.New("no Linear project is set for this repo")

// Lookup returns the name and where it comes from. It reads the environment,
// then each mise.toml from dir up to the root of the worktree.
func Lookup(dir string) (name, source string, err error) {
	if name := os.Getenv(Env); name != "" {
		return name, "the variable " + Env, nil
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return "", "", err
	}
	for {
		name, err := read(filepath.Join(dir, file))
		if name != "" || err != nil {
			return name, file, err
		}
		parent := filepath.Dir(dir)
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil || parent == dir {
			return "", "", ErrNotSet
		}
		dir = parent
	}
}

func read(path string) (string, error) {
	var config struct{ Env any }
	_, err := toml.DecodeFile(path, &config)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("cannot read %s: %w", path, err)
	}
	var tables []map[string]any
	switch env := config.Env.(type) {
	case map[string]any:
		tables = append(tables, env)
	case []map[string]any: // [[env]]
		tables = env
	}
	var name string
	for _, table := range tables {
		value, found := table[Env]
		if !found {
			continue
		}
		text, ok := value.(string)
		if !ok || strings.ContainsAny(text, "${") {
			return "", fmt.Errorf("%s in %s is not plain text. Only mise can read it: use a shell where mise is active, or name the project", Env, path)
		}
		name = text
	}
	return name, nil
}
