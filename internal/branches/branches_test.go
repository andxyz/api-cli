package branches

import (
	"context"
	"os"
	"os/exec"
	"testing"
)

func TestIssueID(t *testing.T) {
	for branch, want := range map[string]string{
		"andxyz/lb-4-2dot3-initial-api-impl-1dot2-Txs":        "LB-4",
		"LB-13/21-setup-openapi":                              "LB-13",
		"andxyz/lb-23":                                        "LB-23",
		"feature/xyz-001-confirm-vault-integration":           "",
		"averylongword-3-x":                                   "",
		"move-to-age":                                         "",
		"andxyz-ktor-demo1":                                   "",
		"dependabot/npm_and_yarn/frontend/minimatch-11.0.31":  "",
		"andxyz/second-impl-pass-bundlesize-and-ram-optimize": "",
		"": "",
	} {
		if got := IssueID(branch); got != want {
			t.Errorf("%q: got %q, want %q", branch, got, want)
		}
	}
}

func TestNext(t *testing.T) {
	const java = "andxyz/lb-30-upgrade-to-java-21"
	used := []Branch{{Name: "andxyz/lb-25-roomplanner-impl-2"}, {Name: "andxyz/lb-27-andy-improvements-2"}}
	for _, test := range []struct{ branch, suggested, want string }{
		{"andxyz/lb-25-roomplanner-impl-1", "", "andxyz/lb-25-roomplanner-impl-3"},
		{"andxyz/lb-25-roomplanner-tests-1", "", "andxyz/lb-25-roomplanner-tests-2"},
		{"andxyz/lb-6-5-setup-login-ui-round2", "", "andxyz/lb-6-5-setup-login-ui-round3"},
		{"andxyz/lb-4-2dot3-initial-api-impl-1dot1", "", "andxyz/lb-4-2dot3-initial-api-impl-1dot2"},
		{"andxyz/lb-4-2dot3-api-impl-1dot2b-txs", "", "andxyz/lb-4-2dot3-api-impl-1dot2b-txs-2"},
		{"andxyz/lb-27-andy-improvements", "", "andxyz/lb-27-andy-improvements-3"},
		{"andxyz/lb-23", "", "andxyz/lb-23-2"},
		{java, java, java + "-2"},
		{java + "-2", java, java + "-3"},
	} {
		if got := Next(test.branch, test.suggested, used); got != test.want {
			t.Errorf("%q: got %q, want %q", test.branch, got, test.want)
		}
	}
}

func TestRecent(t *testing.T) {
	dir := t.TempDir()
	run := func(date string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_COMMITTER_DATE="+date+" +0000",
			"GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@example.com", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	ctx := context.Background()
	if _, err := Recent(ctx, dir); err == nil {
		t.Error("a directory without git must fail")
	}
	run("1700000000", "init", "-q", "-b", "main")
	if got, err := Recent(ctx, dir); err != nil || len(got) != 0 {
		t.Errorf("a repo without commits gives %v, %v", got, err)
	}
	run("1700000000", "commit", "-q", "--allow-empty", "-m", "first")
	merge := func(date, branch string) {
		t.Helper()
		run(date, "checkout", "-q", "-b", branch)
		run(date, "commit", "-q", "--allow-empty", "-m", "work")
		run(date, "checkout", "-q", "main")
		run(date, "merge", "-q", "--no-ff", "-m", "Merge pull request #1 from andxyz/"+branch, branch)
	}
	merge("1700000100", "andxyz/lb-6-login")
	run("1700000100", "branch", "-q", "-D", "andxyz/lb-6-login")
	merge("1700000200", "andxyz/lb-25-impl-1")
	run("1700000300", "commit", "-q", "--allow-empty", "-m", "last")
	run("1700000300", "update-ref", "refs/remotes/origin/andxyz/lb-7-remote", "main")
	run("1700000300", "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/andxyz/lb-7-remote")

	got, err := Recent(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		name   string
		exists bool
	}{{"main", true}, {"andxyz/lb-7-remote", true}, {"andxyz/lb-25-impl-1", true}, {"andxyz/lb-6-login", false}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i, w := range want {
		if got[i].Name != w.name || got[i].Exists != w.exists {
			t.Errorf("%d: got %v, want %v", i, got[i], w)
		}
	}
	if got := ForIssue(got, "LB-6"); len(got) != 1 || got[0].Name != "andxyz/lb-6-login" {
		t.Errorf("LB-6 gives %v", got)
	}
	if got, err := Current(ctx, dir); err != nil || got != "main" {
		t.Errorf("current = %q, %v", got, err)
	}
}
