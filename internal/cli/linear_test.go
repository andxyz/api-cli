package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andxyz/api-cli/internal/project"
)

// linear is a new git repo with a fake hurl, which answers with the reply for
// the name of the query and keeps the request.
type linear struct {
	t    *testing.T
	fake string
}

func newLinear(t *testing.T, replies map[string]string) linear {
	t.Helper()
	newStore(t)
	l := linear{t, t.TempDir()}
	for query, reply := range replies {
		l.write(filepath.Join(l.fake, query+".json"), reply)
	}
	l.write(filepath.Join(l.fake, "hurl"), `#!/bin/sh
cat > "$FAKE/request"
cat <&4 > "$FAKE/variables"
query=$(sed -nE 's/^query ([A-Za-z]+).*/\1/p' "$FAKE/request")
cat "$FAKE/$query.json"
`)
	if err := os.Chmod(filepath.Join(l.fake, "hurl"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE", l.fake)
	t.Setenv("PATH", l.fake+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv(project.Env, "")
	t.Chdir(t.TempDir())
	l.git("init", "-q", "-b", "main")
	l.git("commit", "-q", "--allow-empty", "-m", "first")
	return l
}

func (l linear) write(path, content string) {
	l.t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		l.t.Fatal(err)
	}
}

func (l linear) git(args ...string) {
	l.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@example.com",
		"GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		l.t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// variables returns the variables of the last request.
func (l linear) variables() string {
	l.t.Helper()
	data, err := os.ReadFile(filepath.Join(l.fake, "variables"))
	if err != nil {
		l.t.Fatal(err)
	}
	return string(data)
}

func TestLinearTodosProject(t *testing.T) {
	l := newLinear(t, map[string]string{"ProjectTodoIssues": "{}"})
	check := func(want string, args ...string) {
		t.Helper()
		if _, err := run(t, "", append([]string{"linear_todos"}, args...)...); err != nil {
			t.Fatal(err)
		}
		if got := l.variables(); got != "project=\""+want+"\"\n" {
			t.Errorf("got %s, want %s", got, want)
		}
	}
	check("logbook")
	l.write("mise.toml", "[env]\nLINEAR_PROJECT = \"roomplan\"\n")
	check("roomplan")
	t.Setenv(project.Env, "from env")
	check("from env")
	check("argument", "argument")

	t.Setenv(project.Env, "")
	l.write("mise.toml", "[env]\nLINEAR_PROJECT = \"{{ vars.name }}\"\n")
	if _, err := run(t, "", "linear_todos"); err == nil || !strings.Contains(err.Error(), "not plain text") {
		t.Errorf("a template gives %v", err)
	}
}
