package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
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

// check runs a command and compares both outputs. An empty want is not compared.
func (l linear) check(wantOut, wantErr string, args ...string) {
	l.t.Helper()
	out, errOut, err := runBoth(l.t, "", args...)
	if err != nil {
		l.t.Fatalf("%v: %v: %s", args, err, errOut)
	}
	if wantOut != "" && strings.Join(strings.Fields(out), " ") != strings.Join(strings.Fields(wantOut), " ") {
		l.t.Errorf("%v: stdout is %s, want %s", args, out, wantOut)
	}
	if errOut != wantErr {
		l.t.Errorf("%v: stderr is %s, want %s", args, errOut, wantErr)
	}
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

const notSetText = "no Linear project is set for this repo. Run this command, then commit mise.toml:\nmise set LINEAR_PROJECT="

const activeReply = `{"data":{"projects":{"nodes":[
	{"name":"Side","issues":{"nodes":[]}},
	{"name":"roomplan","issues":{"nodes":[
		{"identifier":"LB-25","title":"Rooms","url":"u25","branchName":"andxyz/lb-25-rooms","state":{"name":"In Review"},"stateHistory":{"nodes":[{"startedAt":"2026-12-01T00:00:00.000Z"}]}}]}},
	{"name":"logbook","issues":{"nodes":[
		{"identifier":"LB-1","title":"Oldest","url":"u1","branchName":"andxyz/lb-1-oldest","state":{"name":"In Progress"},"stateHistory":{"nodes":[{"startedAt":"2026-12-02T00:00:00.000Z"}]}},
		{"identifier":"LB-4","title":"API","url":"u4","branchName":"andxyz/lb-4-api","state":{"name":"In Progress"},"stateHistory":{"nodes":[{"startedAt":"2026-12-05T00:00:00.000Z"}]}},
		{"identifier":"LB-6","title":"Login","url":"u6","branchName":"andxyz/lb-6-login","state":{"name":"In Progress"},"stateHistory":{"nodes":[{"startedAt":"2026-12-04T00:00:00.000Z"}]}},
		{"identifier":"LB-7","title":"New","url":"u7","branchName":"andxyz/lb-7-new","state":{"name":"In Progress"},"stateHistory":{"nodes":[{"startedAt":"2026-12-03T00:00:00.000Z"}]}}]}}]}}}`

// addBranches gives LB-4 a branch, and LB-6 a branch that is merged and deleted.
func (l linear) addBranches() {
	l.t.Helper()
	l.git("branch", "andxyz/lb-4-api-impl-1")
	l.git("checkout", "-q", "-b", "work")
	l.git("commit", "-q", "--allow-empty", "-m", "work")
	l.git("checkout", "-q", "main")
	l.git("merge", "-q", "--no-ff", "-m", "Merge pull request #1 from andxyz/andxyz/lb-6-login-round2", "work")
}

func TestLinearActive(t *testing.T) {
	l := newLinear(t, map[string]string{"ActiveIssues": activeReply, "ProjectsOfIssues": `{"data":{"issues":{"nodes":[{"identifier":"LB-4","project":{"name":"logbook"}}]}}}`})
	l.addBranches()
	const want = `[
		{"project": "logbook", "issues": [
			{"identifier": "LB-4", "title": "API", "url": "u4", "branchName": "andxyz/lb-4-api", "state": "In Progress", "statusChangedAt": "2026-12-05T00:00:00Z"},
			{"identifier": "LB-6", "title": "Login", "url": "u6", "branchName": "andxyz/lb-6-login", "state": "In Progress", "statusChangedAt": "2026-12-04T00:00:00Z"},
			{"identifier": "LB-7", "title": "New", "url": "u7", "branchName": "andxyz/lb-7-new", "state": "In Progress", "statusChangedAt": "2026-12-03T00:00:00Z"}]},
		{"project": "roomplan", "issues": [
			{"identifier": "LB-25", "title": "Rooms", "url": "u25", "branchName": "andxyz/lb-25-rooms", "state": "In Review", "statusChangedAt": "2026-12-01T00:00:00Z"}]}]`
	var layout bytes.Buffer
	if err := json.Indent(&layout, []byte(want), "", "  "); err != nil {
		t.Fatal(err)
	}
	l.check(layout.String(), "no wt commands: "+notSetText+"logbook\n", "linear_active")
	t.Setenv(project.Env, "logbook")
	l.check(layout.String(), "wt switch andxyz/lb-4-api-impl-1\nwt switch -c andxyz/lb-6-login-round3\nwt switch -c andxyz/lb-7-new\n", "linear_active")
	t.Setenv(project.Env, "other")
	l.check("", "", "linear_active", "logbook")
	if got := l.variables(); got != "project=\"logbook\"\n" {
		t.Errorf("variables are %s", got)
	}
}

func TestLinearDone(t *testing.T) {
	var nodes []string
	for day := 1; day <= 12; day++ {
		nodes = append(nodes, fmt.Sprintf(`{"identifier":"LB-%d","title":"t","url":"u","completedAt":"2026-12-%02dT00:00:00.000Z"}`, day, day))
	}
	newLinear(t, map[string]string{"DoneIssues": `{"data":{"projects":{"nodes":[{"name":"empty","issues":{"nodes":[]}},
		{"name":"old","issues":{"nodes":[{"identifier":"LB-99","title":"t","url":"u","completedAt":"2026-11-01T00:00:00.000Z"}]}},
		{"name":"logbook","issues":{"nodes":[` + strings.Join(nodes, ",") + `]}}]}}}`})
	out, errOut, err := runBoth(t, "", "linear_done")
	if err != nil || errOut != "" {
		t.Fatalf("%v: %s", err, errOut)
	}
	var got []doneProject
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Project != "logbook" || got[1].Project != "old" {
		t.Fatalf("got %s", out)
	}
	if issues := got[0].Issues; len(issues) != 10 || issues[0].Identifier != "LB-12" || issues[9].Identifier != "LB-3" {
		t.Errorf("got %v", issues)
	}
}

func TestLinearCurrent(t *testing.T) {
	l := newLinear(t, map[string]string{"ActiveIssues": `{"data":{"projects":{"nodes":[{"name":"roomplan","issues":{"nodes":[
		{"identifier":"LB-25","title":"Rooms","url":"u25","branchName":"andxyz/lb-25-rooms","state":{"name":"In Review"},"stateHistory":{"nodes":[{"startedAt":"2026-12-01T00:00:00.000Z"}]}}]}}]}}}`})
	const want = `{ "project": "roomplan", "issues": [ {
		"identifier": "LB-25", "title": "Rooms", "url": "u25", "branchName": "andxyz/lb-25-rooms", "state": "In Review", "statusChangedAt": "2026-12-01T00:00:00Z" } ] }`
	if _, err := run(t, "", "linear_current"); !errors.Is(err, project.ErrNotSet) {
		t.Errorf("without a project: got %v", err)
	}
	l.write("mise.toml", "[env]\nLINEAR_PROJECT = \"roomplan\"\n")
	l.check(want, "project: roomplan (from mise.toml)\nwt switch -c andxyz/lb-25-rooms\n", "linear_current")
	l.write(filepath.Join(l.fake, "ActiveIssues.json"), `{"data":{"projects":{"nodes":[]}}}`)
	l.check(`{ "project": "x", "issues": [] }`, "project: x (from the argument)\n", "linear_current", "x")
}

func TestLinearNext(t *testing.T) {
	var nodes []string
	for _, i := range []struct {
		id, priority int
		label        string
		sortOrder    float64
	}{{1, 0, "No priority", -9}, {2, 4, "Low", 1}, {3, 1, "Urgent", 1}, {4, 2, "High", 1.5}, {5, 2, "High", -1.5}, {6, 0, "No priority", -10}} {
		nodes = append(nodes, fmt.Sprintf(`{"identifier":"LB-%d","title":"t","url":"u","branchName":"andxyz/lb-%d-t","priority":%d,"priorityLabel":%q,"prioritySortOrder":%g,"state":{"name":"Todo"}}`,
			i.id, i.id, i.priority, i.label, i.sortOrder))
	}
	l := newLinear(t, map[string]string{"NextIssues": `{"data":{"issues":{"nodes":[` + strings.Join(nodes, ",") + `]}}}`})
	l.addBranches()
	l.check("", `project: logbook (from the argument)
wt switch -c andxyz/lb-3-t
wt switch -c andxyz/lb-5-t
wt switch andxyz/lb-4-api-impl-1
wt switch -c andxyz/lb-2-t
wt switch -c andxyz/lb-6-login-round3
`, "linear_next", "logbook")
	l.write(filepath.Join(l.fake, "NextIssues.json"), `{"data":{"issues":{"nodes":[`+nodes[2]+`]}}}`)
	l.check(`{ "project": "logbook", "issues": [ { "identifier": "LB-3", "title": "t", "url": "u", "branchName": "andxyz/lb-3-t", "priority": "Urgent", "state": "Todo" } ] }`,
		"project: logbook (from the argument)\nwt switch -c andxyz/lb-3-t\n", "linear_next", "logbook")
}

func TestNotSet(t *testing.T) {
	l := newLinear(t, map[string]string{"ProjectsOfIssues": `{"data":{"issues":{"nodes":[
		{"identifier":"LB-4","project":{"name":"logbook"}},
		{"identifier":"LB-6","project":{"name":"logbook"}},
		{"identifier":"LB-9","project":null},
		{"identifier":"LB-25","project":{"name":"room plan"}}]}}}`})
	check := func(want string) {
		t.Helper()
		for _, command := range []string{"linear_current", "linear_next"} {
			if _, err := run(t, "", command); err == nil || err.Error() != notSetText+want {
				t.Errorf("%s: got %v, want %s", command, err, want)
			}
		}
	}
	check("'name of the project'")
	l.git("branch", "andxyz/lb-25-rooms")
	l.addBranches()
	check("logbook")
	if got := l.variables(); got != "id0=\"LB-25\"\nid1=\"LB-4\"\nid2=\"LB-6\"\n" {
		t.Errorf("variables are %s", got)
	}
	l.git("checkout", "-q", "andxyz/lb-25-rooms")
	check("'room plan'")
	l.git("checkout", "-q", "-b", "andxyz/lb-9-no-project")
	check("logbook")
}

func TestLinearStart(t *testing.T) {
	l := newLinear(t, map[string]string{"Issue": `{"data":{"issue":{"identifier":"LB-7","title":"It's {{ branch }} $(id) \\","url":"u7","branchName":"andxyz/lb-7-new","description":"one\ntwo","state":{"name":"Todo"},"project":null}}}`})
	l.check(`{ "identifier": "LB-7", "title": "It's {{ branch }} $(id) \\", "url": "u7", "branchName": "andxyz/lb-7-new", "state": "Todo", "description": "one\ntwo" }`,
		`wt switch -c andxyz/lb-7-new -x claude -- 'LB-7: It'\''s  branch  $(id) '`+"\n", "linear_start", "lb-7")
	if got := l.variables(); got != "issue=\"LB-7\"\n" {
		t.Errorf("variables are %s", got)
	}
	l.git("branch", "andxyz/lb-7-impl-1")
	l.check("", `wt switch andxyz/lb-7-impl-1 -x claude -- 'LB-7: It'\''s  branch  $(id) '`+"\n", "linear_start", "LB-7")
	for _, arg := range []string{"7", "lb-7-new", ""} {
		if _, err := run(t, "", "linear_start", arg); err == nil || !strings.Contains(err.Error(), "LB-25") {
			t.Errorf("%q gives %v", arg, err)
		}
	}
}

func TestLinearFollowup(t *testing.T) {
	l := newLinear(t, map[string]string{"Issue": `{"data":{"issue":{"identifier":"LB-6","title":"Login","url":"u6","branchName":"andxyz/lb-6-login","description":"long","state":{"name":"Done"},"project":{"name":"logbook"}}}}`})
	if _, err := run(t, "", "linear_followup"); err == nil || !strings.Contains(err.Error(), "no issue") {
		t.Errorf("on main: got %v", err)
	}
	l.check("", "wt switch -c andxyz/lb-6-login\n", "linear_followup", "LB-6")
	l.addBranches()
	const want = `{ "identifier": "LB-6", "title": "Login", "url": "u6", "branchName": "andxyz/lb-6-login", "state": "Done", "project": "logbook", "branches": [ %s ] }`
	l.check(fmt.Sprintf(want, `"andxyz/lb-6-login-round2"`), "wt switch -c andxyz/lb-6-login-round3\n", "linear_followup", "lb-6")
	l.git("checkout", "-q", "-b", "andxyz/lb-6-tests-1")
	l.check("", "wt switch -c andxyz/lb-6-tests-2\n", "linear_followup")
}
