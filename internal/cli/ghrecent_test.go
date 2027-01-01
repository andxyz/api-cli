package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andxyz/api-cli/internal/vault"
)

func fakeGh(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestGhRecent(t *testing.T) {
	t.Setenv(vault.PasswordEnv, "test password")
	fakeGh(t, `echo "$* [$`+vault.PasswordEnv+`]" >&2
echo '[{"url":"https://github.com/a/new"},{"url":"https://github.com/a/old"}]'
`)
	out, errOut, err := runBoth(t, "", "ghrecent")
	if err != nil {
		t.Fatalf("%v: %s", err, errOut)
	}
	want := `[
  {
    "url": "https://github.com/a/new",
    "pullRequests": "https://github.com/a/new/pulls"
  },
  {
    "url": "https://github.com/a/old",
    "pullRequests": "https://github.com/a/old/pulls"
  }
]
`
	if out != want {
		t.Errorf("stdout is %s, want %s", out, want)
	}
	if want := "repo list --limit 10 --json url []\n"; errOut != want {
		t.Errorf("gh got %q, want %q", errOut, want)
	}
}

func TestGhRecentFails(t *testing.T) {
	fakeGh(t, "echo 'run gh auth login' >&2; exit 4\n")
	out, errOut, err := runBoth(t, "", "ghrecent")
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 4 {
		t.Errorf("got %v, want exit code 4", err)
	}
	if out != "" || !strings.Contains(errOut, "gh auth login") {
		t.Errorf("stdout is %q, stderr is %q", out, errOut)
	}

	t.Setenv("PATH", t.TempDir())
	if _, err := run(t, "", "ghrecent"); err == nil || !strings.Contains(err.Error(), "Install it") {
		t.Errorf("without gh: got %v", err)
	}
}
