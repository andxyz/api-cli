package project

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLookup(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "mise.toml"), "[env]\nLINEAR_PROJECT = \"outside\"\n")
	repo := filepath.Join(root, "repo")
	write(t, filepath.Join(repo, ".git"), "gitdir: /elsewhere\n") // a worktree has a file, not a directory
	write(t, filepath.Join(repo, "a", "b", "keep"), "")
	path := filepath.Join(repo, "mise.toml")

	for _, test := range []struct{ name, env, content, want, wantErr string }{
		{"plain", "", "[tools]\ngo = \"1\"\n[env]\nLINEAR_PROJECT = \"my project\"\n", "my project", ""},
		{"list of tables", "", "[[env]]\nA = \"1\"\n[[env]]\nLINEAR_PROJECT = \"logbook\"\n", "logbook", ""},
		{"variable first", "from env", "[env]\nLINEAR_PROJECT = \"logbook\"\n", "from env", ""},
		{"no value", "", "[env]\nOTHER = \"x\"\n", "", ErrNotSet.Error()},
		{"no env table", "", "[tools]\ngo = \"1\"\n", "", ErrNotSet.Error()},
		{"template", "", "[env]\nLINEAR_PROJECT = \"{{ vars.name }}\"\n", "", "not plain text"},
		{"expansion", "", "[env]\nLINEAR_PROJECT = \"$NAME\"\n", "", "not plain text"},
		{"table", "", "[env]\nLINEAR_PROJECT = { required = true }\n", "", "not plain text"},
		{"broken file", "", "[env\n", "", "cannot read"},
	} {
		t.Setenv(Env, test.env)
		write(t, path, test.content)
		for _, dir := range []string{repo, filepath.Join(repo, "a", "b")} {
			got, _, err := Lookup(dir)
			if got != test.want {
				t.Errorf("%s: got %q, want %q", test.name, got, test.want)
			}
			if (err == nil) != (test.wantErr == "") || err != nil && !strings.Contains(err.Error(), test.wantErr) {
				t.Errorf("%s: got error %v, want %q", test.name, err, test.wantErr)
			}
		}
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Lookup(repo); !errors.Is(err, ErrNotSet) {
		t.Errorf("without a file: got %v", err)
	}
	write(t, filepath.Join(repo, "a", "mise.toml"), "[env]\nLINEAR_PROJECT = \"nearest\"\n")
	if got, source, err := Lookup(filepath.Join(repo, "a", "b")); got != "nearest" || source != "mise.toml" || err != nil {
		t.Errorf("nearest file: got %q from %q, %v", got, source, err)
	}
}
